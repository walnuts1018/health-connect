package oauth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/walnuts1018/health-connect/graph"
	"golang.org/x/oauth2"
)

const (
	oidcStateCookieName   = "__Host-health-connect-oidc"
	sessionCookieName     = "__Host-health-connect-session"
	zitadelRolesScope     = "urn:zitadel:iam:org:projects:roles"
	zitadelRolesClaimName = "urn:zitadel:iam:org:project:roles"
	defaultOwnerRole      = "health-connect-owner"
	sessionTTL            = time.Hour
	oidcStateTTL          = 10 * time.Minute
)

type Zitadel struct {
	config    oauth2.Config
	verifier  *oidc.IDTokenVerifier
	cipher    cipher.AEAD
	owner     string
	role      string
	clientID  string
	projectID string
}

type oidcStatePayload struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
	Exp      int64  `json:"exp"`
}

type sessionPayload struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
}

func NewZitadel(ctx context.Context) (*Zitadel, error) {
	issuer := os.Getenv("OIDC_ISSUER")
	clientID := os.Getenv("OIDC_AUDIENCE")
	clientSecret := os.Getenv("OIDC_CLIENT_SECRET")
	redirectURL := os.Getenv("OIDC_REDIRECT_URL")
	owner := os.Getenv("EXPECTED_OWNER_SUBJECT")
	role := os.Getenv("EXPECTED_OWNER_ROLE")
	if role == "" {
		role = defaultOwnerRole
	}
	if !strings.HasPrefix(issuer, "https://") || clientID == "" || owner == "" {
		return nil, errors.New("missing owner authentication configuration")
	}
	if clientSecret == "" || redirectURL == "" {
		return nil, errors.New("missing OIDC browser login configuration")
	}
	redirect, err := url.Parse(redirectURL)
	if err != nil || redirect.Scheme != "https" || redirect.Host == "" || redirect.Path != "/oauth2/callback" || redirect.RawQuery != "" || redirect.Fragment != "" || redirect.User != nil {
		return nil, errors.New("invalid OIDC redirect URL")
	}
	rawKey, err := base64.StdEncoding.DecodeString(os.Getenv("GOOGLE_TOKEN_KEY"))
	if err != nil || len(rawKey) != 32 {
		return nil, errors.New("invalid session encryption key")
	}
	derived := sha256.Sum256(append([]byte("health-connect-session:"), rawKey...))
	block, err := aes.NewCipher(derived[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}
	verifier := provider.Verifier(&oidc.Config{SkipClientIDCheck: true})
	return &Zitadel{
		config: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, "profile", zitadelRolesScope},
		},
		verifier:  verifier,
		cipher:    aead,
		owner:     owner,
		role:      role,
		clientID:  clientID,
		projectID: os.Getenv("OIDC_PROJECT_ID"),
	}, nil
}

func (z *Zitadel) verifyClaims(ctx context.Context, rawToken string) (string, map[string]any, error) {
	idToken, err := z.verifier.Verify(ctx, rawToken)
	if err != nil {
		return "", nil, err
	}
	audOK := slices.Contains(idToken.Audience, z.clientID) || (z.projectID != "" && slices.Contains(idToken.Audience, z.projectID))
	if !audOK {
		return "", nil, errors.New("unexpected audience")
	}
	var rawClaims map[string]json.RawMessage
	if err := idToken.Claims(&rawClaims); err != nil {
		return idToken.Subject, nil, nil
	}
	roles := map[string]any{}
	keys := []string{zitadelRolesClaimName}
	if z.projectID != "" {
		keys = append(keys, "urn:zitadel:iam:org:project:"+z.projectID+":roles")
	}
	for _, key := range keys {
		if raw, ok := rawClaims[key]; ok {
			var parsed map[string]any
			if json.Unmarshal(raw, &parsed) == nil {
				for role := range parsed {
					roles[role] = parsed[role]
				}
			}
		}
	}
	return idToken.Subject, roles, nil
}

func (z *Zitadel) verifyToken(ctx context.Context, rawToken string) (string, bool, error) {
	sub, roles, err := z.verifyClaims(ctx, rawToken)
	if err != nil {
		return "", false, err
	}
	if sub != z.owner {
		return sub, false, nil
	}
	_, ok := roles[z.role]
	return sub, ok, nil
}

func (z *Zitadel) RequireGraphQL(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && token != "" {
			sub, roles, err := z.verifyClaims(ctx, token)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			roleSet := make(map[string]struct{}, len(roles))
			hasReadRole := false
			for name := range roles {
				roleSet[name] = struct{}{}
				if strings.HasPrefix(name, "read:") {
					hasReadRole = true
				}
			}
			if sub == z.owner {
				if _, isOwner := roleSet[z.role]; isOwner {
					next.ServeHTTP(w, r.WithContext(graph.WithCallerRoles(ctx, true, roleSet)))
					return
				}
			}
			if hasReadRole {
				next.ServeHTTP(w, r.WithContext(graph.WithCallerRoles(ctx, false, roleSet)))
				return
			}
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if z.hasValidSession(r) {
			next.ServeHTTP(w, r.WithContext(graph.WithCallerRoles(ctx, true, nil)))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	})
}

func (z *Zitadel) sealCookie(name string, payload any, maxAge int, aad []byte) (*http.Cookie, error) {
	plain, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	sealed := z.cipher.Seal(nil, nil, plain, aad)
	return &http.Cookie{
		Name:     name,
		Value:    base64.RawURLEncoding.EncodeToString(sealed),
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	}, nil
}

func (z *Zitadel) openCookie(r *http.Request, name string, target any, aad []byte) error {
	cookie, err := r.Cookie(name)
	if err != nil {
		return err
	}
	sealed, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return err
	}
	plain, err := z.cipher.Open(nil, nil, sealed, aad)
	if err != nil {
		return err
	}
	return json.Unmarshal(plain, target)
}

func clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (z *Zitadel) hasValidSession(r *http.Request) bool {
	var payload sessionPayload
	if err := z.openCookie(r, sessionCookieName, &payload, []byte("session")); err != nil {
		return false
	}
	return payload.Sub == z.owner && payload.Exp > time.Now().Unix()
}

func (z *Zitadel) authorize(ctx context.Context, r *http.Request) (authenticated bool, allowed bool) {
	if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && token != "" {
		_, permitted, err := z.verifyToken(ctx, token)
		if err != nil {
			return false, false
		}
		return true, permitted
	}
	if z.hasValidSession(r) {
		return true, true
	}
	return false, false
}

func (z *Zitadel) RequireOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		authenticated, allowed := z.authorize(ctx, r)
		if !authenticated {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if !allowed {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (z *Zitadel) RequireBrowserOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		authenticated, allowed := z.authorize(ctx, r)
		if !authenticated {
			http.Redirect(w, r, "/oauth2/login", http.StatusFound)
			return
		}
		if !allowed {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (z *Zitadel) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	state := rand.Text()
	verifier := oauth2.GenerateVerifier()
	cookie, err := z.sealCookie(oidcStateCookieName, oidcStatePayload{
		State:    state,
		Verifier: verifier,
		Exp:      time.Now().Add(oidcStateTTL).Unix(),
	}, int(oidcStateTTL.Seconds()), []byte("oidc-state"))
	if err != nil {
		http.Error(w, "Could not start login", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, cookie)
	authURL := z.config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (z *Zitadel) Callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	var saved oidcStatePayload
	err := z.openCookie(r, oidcStateCookieName, &saved, []byte("oidc-state"))
	clearCookie(w, oidcStateCookieName)
	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if err != nil || saved.Exp <= time.Now().Unix() || state == "" || state != saved.State || code == "" {
		http.Error(w, "Invalid or expired login state", http.StatusBadRequest)
		return
	}
	token, err := z.config.Exchange(ctx, code, oauth2.VerifierOption(saved.Verifier))
	if err != nil {
		http.Error(w, "Login exchange failed", http.StatusBadGateway)
		return
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		http.Error(w, "Missing ID token", http.StatusBadGateway)
		return
	}
	sub, allowed, err := z.verifyToken(ctx, rawIDToken)
	if err != nil {
		http.Error(w, "Invalid ID token", http.StatusUnauthorized)
		return
	}
	if !allowed {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	sessionCookie, err := z.sealCookie(sessionCookieName, sessionPayload{
		Sub: sub,
		Exp: time.Now().Add(sessionTTL).Unix(),
	}, int(sessionTTL.Seconds()), []byte("session"))
	if err != nil {
		http.Error(w, "Could not create session", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, sessionCookie)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (z *Zitadel) Logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	clearCookie(w, sessionCookieName)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
