package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/im"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/store/models"
	"golang.org/x/oauth2"
)

const cookieName = "__Host-health-connect-google"

func (g *Google) Start(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	state, browser, verifier := rand.Text(), rand.Text(), oauth2.GenerateVerifier()
	stateHash, browserHash := sha256.Sum256([]byte(state)), sha256.Sum256([]byte(browser))
	crypt := g.cipher.Seal(nil, nil, []byte(verifier), stateHash[:])
	err := g.db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		if _, err := models.OpsGoogleOauthStates.Delete().Exec(ctx, tx); err != nil {
			return err
		}
		_, err := models.OpsGoogleOauthStates.Insert(&models.OpsGoogleOauthStateSetter{
			StateHash:   omit.From(stateHash[:]),
			BrowserHash: omit.From(browserHash[:]),
			Verifier:    omit.From(crypt),
			ExpiresAt:   omit.From(time.Now().Add(10 * time.Minute)),
		}).One(ctx, tx)
		return err
	})
	if err != nil {
		http.Error(w, "Could not start Google authorization", http.StatusServiceUnavailable)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: browser, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"authorizationUrl": g.config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce, oauth2.S256ChallengeOption(verifier))})
}

func (g *Google) Callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	browser, err := r.Cookie(cookieName)
	state, code := r.URL.Query().Get("state"), r.URL.Query().Get("code")
	if err != nil || state == "" || code == "" {
		http.Error(w, "Invalid Google authorization", http.StatusBadRequest)
		return
	}
	stateHash, browserHash := sha256.Sum256([]byte(state)), sha256.Sum256([]byte(browser.Value))
	var encrypted []byte
	err = g.db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		state, err := models.OpsGoogleOauthStates.Query(
			sm.Where(models.OpsGoogleOauthStates.Columns.StateHash.EQ(psql.Arg(stateHash[:]))),
			sm.Where(models.OpsGoogleOauthStates.Columns.BrowserHash.EQ(psql.Arg(browserHash[:]))),
			sm.Where(models.OpsGoogleOauthStates.Columns.ExpiresAt.GT(psql.F("now"))),
			sm.ForUpdate(),
		).One(ctx, tx)
		if err != nil {
			return err
		}
		encrypted = state.Verifier
		return state.Delete(ctx, tx)
	})
	if err != nil {
		http.Error(w, "Expired or invalid Google authorization", http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	verifier, err := g.cipher.Open(nil, nil, encrypted, stateHash[:])
	if err != nil {
		http.Error(w, "Invalid Google authorization", http.StatusBadRequest)
		return
	}
	token, err := g.config.Exchange(g.context(ctx), code, oauth2.VerifierOption(string(verifier)))
	if err != nil || token.RefreshToken == "" {
		http.Error(w, "Google consent did not grant offline access", http.StatusBadRequest)
		return
	}
	actual, err := g.identity(ctx, g.reader(ctx, oauth2.StaticTokenSource(token)))
	if err != nil {
		http.Error(w, "Could not verify Google Health account", http.StatusBadGateway)
		return
	}
	if expected := os.Getenv("EXPECTED_GOOGLE_HEALTH_USER_ID"); expected != "" && actual != expected {
		http.Error(w, "Google Health account differs from the configured owner", http.StatusForbidden)
		return
	}
	scopes, _ := token.Extra("scope").(string)
	err = g.save(ctx, actual, token.RefreshToken, scopes)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Select the Google Health account originally linked to this system", http.StatusForbidden)
		return
	}
	if err != nil {
		http.Error(w, "Could not store Google Health authorization", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("Google Health の連携が完了しました。この画面を閉じてください。\n"))
}

func (g *Google) save(ctx context.Context, subject, refresh, scopes string) error {
	return g.db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		account, err := models.HealthProviderAccounts.Insert(
			&models.HealthProviderAccountSetter{
				Provider:        omit.From("google_health"),
				ExternalSubject: omit.From(subject),
			},
			im.OnConflict(models.HealthProviderAccounts.Columns.Provider).DoUpdate(
				im.SetExpr(models.HealthProviderAccounts.Columns.Provider).To(im.Excluded("provider")),
				im.Where(models.HealthProviderAccounts.Columns.ExternalSubject.EQ(im.Excluded("external_subject"))),
			),
		).One(ctx, tx)
		if err != nil {
			return err
		}
		var grantedScopes *string
		if scopes != "" {
			grantedScopes = &scopes
		}
		_, err = models.OpsGoogleCredentials.Insert(
			&models.OpsGoogleCredentialSetter{
				AccountID:     omit.From(account.ID),
				RefreshToken:  omit.From(g.cipher.Seal(nil, nil, []byte(refresh), []byte(subject))),
				GrantedScopes: omitnull.FromPtr(grantedScopes),
			},
			im.OnConflict(models.OpsGoogleCredentials.Columns.AccountID).DoUpdate(
				im.SetExpr(models.OpsGoogleCredentials.Columns.RefreshToken).To(im.Excluded("refresh_token")),
				im.SetExpr(models.OpsGoogleCredentials.Columns.GrantedScopes).To(im.Excluded("granted_scopes")),
				im.SetExpr(models.OpsGoogleCredentials.Columns.Status).To(psql.S("authorized")),
				im.SetExpr(models.OpsGoogleCredentials.Columns.UpdatedAt).To(psql.F("now")),
			),
		).One(ctx, tx)
		return err
	})
}

func (g *Google) Status(w http.ResponseWriter, r *http.Request) {
	var status string
	account, err := models.HealthProviderAccounts.Query(
		sm.Where(models.HealthProviderAccounts.Columns.Provider.EQ(psql.S("google_health"))),
	).One(r.Context(), g.db)
	if err == nil {
		credential, credentialErr := models.FindOpsGoogleCredential(r.Context(), g.db, account.ID)
		err = credentialErr
		if err == nil {
			status = credential.Status
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		status = "awaiting_consent"
	} else if err != nil {
		http.Error(w, "Could not read Google Health authorization status", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": status})
}
