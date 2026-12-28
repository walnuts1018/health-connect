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
:root{--bg:#ffffff;--fg:#1f2328;--fg-muted:#57606a;--border:#d8dee4;--surface:#f6f8fa;--accent:#0969da;--btn-bg:#1f2328;--btn-bg-hover:#32383f}
*{box-sizing:border-box}
::selection{background:#dbeafe;color:#1f2328}
body{margin:0;background:var(--bg);color:var(--fg);font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Hiragino Kaku Gothic ProN","Noto Sans JP",sans-serif;font-size:16px;line-height:1.68;caret-color:var(--accent)}
a{color:var(--accent);text-decoration:none;text-decoration-thickness:1px;text-underline-offset:3px}
a:hover{text-decoration:underline}
a:focus-visible,button:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.wrap{max-width:720px;margin:0 auto;padding:24px 20px 56px}
header{display:flex;align-items:baseline;justify-content:space-between;flex-wrap:wrap;gap:12px 16px;padding-bottom:16px;border-bottom:1px solid var(--border)}
.site{color:var(--fg);font-weight:600;font-size:16px}
.site:hover{text-decoration:none}
nav{display:flex;gap:18px;font-size:14px}
main{padding-top:36px}
h1{margin:0 0 16px;font-size:1.5rem;font-weight:600;line-height:1.3;text-wrap:balance}
p{margin:0 0 16px;color:var(--fg)}
code{font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:13px;background:var(--surface);padding:2px 6px;border-radius:4px}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin:22px 0}
button{min-height:44px;padding:0 16px;font:inherit;font-size:14px;font-weight:500;cursor:pointer;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--fg)}
button:hover{background:var(--surface)}
button.primary{background:var(--btn-bg);border-color:var(--btn-bg);color:#ffffff}
button.primary:hover{background:var(--btn-bg-hover);border-color:var(--btn-bg-hover)}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <a class="site" href="/">Health Data Connector</a>
    <nav aria-label="Primary">
      <a href="/">トップページ</a>
      <a href="/privacy">プライバシーポリシー</a>
    </nav>
  </header>
  <main>
    <h1>管理画面</h1>
    <p>Google Health連携状態 <code>{{.Status}}</code></p>
    <div class="actions">
      <form method="POST" action="/oauth/google/start">
        <button class="primary" type="submit">Google Healthを連携 / 再認可</button>
      </form>
      <form method="POST" action="/oauth2/logout">
        <button type="submit">ログアウト</button>
      </form>
    </div>
  </main>
</div>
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
