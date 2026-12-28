package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"os"
	"strings"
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
	authURL := g.config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce, oauth2.S256ChallengeOption(verifier))
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		http.Redirect(w, r, authURL, http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"authorizationUrl": authURL})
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
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (g *Google) save(ctx context.Context, subject, refresh, scopes string) error {
	return g.db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		account, err := models.HealthProviderAccounts.Insert(
			&models.HealthProviderAccountSetter{
				Provider:        omit.From("google_health"),
				ExternalSubject: omit.From(subject),
			},
			im.OnConflict(psql.Quote("provider")).DoUpdate(
				im.SetCol("provider").To(im.Excluded("provider")),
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
			im.OnConflict(psql.Quote("account_id")).DoUpdate(
				im.SetCol("refresh_token").To(im.Excluded("refresh_token")),
				im.SetCol("granted_scopes").To(im.Excluded("granted_scopes")),
				im.SetCol("status").To(psql.S("authorized")),
				im.SetCol("updated_at").To(psql.F("now")),
			),
		).One(ctx, tx)
		return err
	})
}

func (g *Google) readStatus(ctx context.Context) (string, error) {
	account, err := models.HealthProviderAccounts.Query(
		sm.Where(models.HealthProviderAccounts.Columns.Provider.EQ(psql.S("google_health"))),
	).One(ctx, g.db)
	if err == nil {
		credential, credentialErr := models.FindOpsGoogleCredential(ctx, g.db, account.ID)
		if credentialErr == nil {
			return credential.Status, nil
		}
		err = credentialErr
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "awaiting_consent", nil
	}
	return "", err
}

func (g *Google) Status(w http.ResponseWriter, r *http.Request) {
	status, err := g.readStatus(r.Context())
	if err != nil {
		http.Error(w, "Could not read Google Health authorization status", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}

var indexPage = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="ja">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Health Data Connector - Admin</title>
<style>
:root{color-scheme:light dark;--bg:#f8fafc;--surface:#ffffff;--surface-subtle:#f1f5f9;--fg:#0f172a;--fg-secondary:#475569;--fg-muted:#64748b;--border:#e2e8f0;--border-strong:#cbd5e1;--accent:#0f766e;--accent-hover:#115e59;--accent-soft:#f0fdfa;--accent-border:#99f6e4;--accent-fg:#ffffff;--shadow:0 1px 2px rgba(15,23,42,.04),0 8px 24px -12px rgba(15,23,42,.08);--radius:14px}
@media(prefers-color-scheme:dark){:root{--bg:#0b1120;--surface:#111827;--surface-subtle:#1e293b;--fg:#f8fafc;--fg-secondary:#cbd5e1;--fg-muted:#94a3b8;--border:#1e293b;--border-strong:#334155;--accent:#2dd4bf;--accent-hover:#5eead4;--accent-soft:rgba(45,212,191,.09);--accent-border:rgba(45,212,191,.28);--accent-fg:#042f2e;--shadow:0 1px 2px rgba(0,0,0,.3),0 12px 32px -12px rgba(0,0,0,.45)}}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Hiragino Kaku Gothic ProN","Hiragino Sans","Noto Sans JP",sans-serif;line-height:1.65;background:radial-gradient(ellipse 80% 50% at 50% -20%,var(--accent-soft),transparent 70%),var(--bg);color:var(--fg);min-height:100svh;display:flex;align-items:center;justify-content:center;padding:1.5rem}
.card{width:100%;max-width:480px;background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);padding:2rem;box-shadow:var(--shadow)}
.brand{display:flex;align-items:center;gap:.6rem;margin-bottom:1.25rem;font-weight:700;font-size:1.1rem;letter-spacing:-.01em}
.brand-mark{width:28px;height:28px;border-radius:8px;background:var(--accent-soft);border:1px solid var(--accent-border);color:var(--accent);display:grid;place-items:center;flex-shrink:0}
h1{margin:0 0 .35rem;font-size:1.35rem;letter-spacing:-.02em}
.status-box{margin:1.25rem 0;padding:.9rem 1rem;border-radius:10px;border:1px solid var(--border);background:var(--surface-subtle);display:flex;align-items:center;justify-content:space-between;gap:.75rem;font-size:.92rem}
.status-label{color:var(--fg-secondary)}
code{font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:.86rem;font-weight:600;padding:.18rem .55rem;border-radius:999px;background:var(--accent-soft);color:var(--accent);border:1px solid var(--accent-border)}
.actions{display:grid;gap:.65rem;margin-top:1.25rem}
button{width:100%;padding:.7rem 1rem;border-radius:10px;font:inherit;font-size:.94rem;font-weight:600;cursor:pointer;border:1px solid var(--border-strong);background:var(--surface);color:var(--fg);transition:border-color .15s ease,background-color .15s ease}
button:hover{border-color:var(--fg-muted)}
button.primary{background:var(--accent);border-color:var(--accent);color:var(--accent-fg)}
button.primary:hover{background:var(--accent-hover);border-color:var(--accent-hover)}
.links{margin-top:1.5rem;padding-top:1rem;border-top:1px solid var(--border);display:flex;gap:1.1rem;font-size:.88rem}
a{color:var(--fg-secondary);text-decoration:none}
a:hover{color:var(--accent)}
</style>
</head>
<body>
<main class="card">
  <div class="brand">
    <span class="brand-mark" aria-hidden="true">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 12h-4l-3 7L9 5l-3 7H2"/></svg>
    </span>
    <span>Health Data Connector</span>
  </div>
  <h1>管理画面</h1>
  <div class="status-box">
    <span class="status-label">Google Health連携状態</span>
    <code>{{.Status}}</code>
  </div>
  <div class="actions">
    <form method="POST" action="/oauth/google/start">
      <button class="primary" type="submit">Google Healthを連携 / 再認可</button>
    </form>
    <form method="POST" action="/oauth2/logout">
      <button type="submit">ログアウト</button>
    </form>
  </div>
  <nav class="links" aria-label="Links">
    <a href="/">トップページ</a>
    <a href="/privacy">プライバシーポリシー</a>
  </nav>
</main>
</body>
</html>
`))

func (g *Google) Index(w http.ResponseWriter, r *http.Request) {
	status, err := g.readStatus(r.Context())
	if err != nil {
		http.Error(w, "Could not read Google Health authorization status", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = indexPage.Execute(w, struct{ Status string }{Status: status})
}
