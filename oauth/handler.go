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

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan"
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
		if _, err := tx.ExecContext(ctx, "DELETE FROM ops.google_oauth_state"); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO ops.google_oauth_state(state_hash,browser_hash,verifier,expires_at)
   VALUES($1,$2,$3,now()+interval '10 minutes')`, stateHash[:], browserHash[:], crypt)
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
	err = g.db.QueryRowContext(ctx, `DELETE FROM ops.google_oauth_state WHERE state_hash=$1 AND browser_hash=$2 AND expires_at>now()
 RETURNING verifier`, stateHash[:], browserHash[:]).Scan(&encrypted)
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
		account, err := scan.One(ctx, tx, scan.SingleColumnMapper[int64], `INSERT INTO health.provider_accounts(provider,external_subject) VALUES('google_health',$1)
  ON CONFLICT(provider) DO UPDATE SET provider=excluded.provider
  WHERE health.provider_accounts.external_subject=excluded.external_subject RETURNING id`, subject)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO ops.google_credentials(account_id,refresh_token,granted_scopes) VALUES($1,$2,nullif($3,''))
   ON CONFLICT(account_id) DO UPDATE SET refresh_token=excluded.refresh_token,granted_scopes=excluded.granted_scopes,status='authorized',updated_at=now()`,
			account, g.cipher.Seal(nil, nil, []byte(refresh), []byte(subject)), scopes)
		return err
	})
}

func (g *Google) Status(w http.ResponseWriter, r *http.Request) {
	var status string
	err := g.db.QueryRowContext(r.Context(), `SELECT c.status FROM ops.google_credentials c
 JOIN health.provider_accounts a ON a.id=c.account_id WHERE a.provider='google_health'`).Scan(&status)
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
