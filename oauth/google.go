package oauth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/stephenafamo/bob/dialect/psql/um"
	provider "github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
	"golang.org/x/oauth2"
	endpoints "golang.org/x/oauth2/google"
	"golang.org/x/time/rate"
)

var ErrNotAuthorized = errors.New("Google Health authorization required")
var ErrReauthorization = errors.New("Google Health consent has expired or been revoked")

type Google struct {
	db         bob.DB
	config     oauth2.Config
	cipher     cipher.AEAD
	limiter    *rate.Limiter
	httpClient *http.Client
}

func NewGoogle(db bob.DB) (*Google, error) {
	config := oauth2.Config{ClientID: os.Getenv("GOOGLE_CLIENT_ID"), ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"), RedirectURL: os.Getenv("GOOGLE_REDIRECT_URL"), Endpoint: endpoints.Endpoint,
		Scopes: []string{
			"https://www.googleapis.com/auth/googlehealth.activity_and_fitness.readonly",
			"https://www.googleapis.com/auth/googlehealth.health_metrics_and_measurements.readonly",
			"https://www.googleapis.com/auth/googlehealth.sleep.readonly",
			"https://www.googleapis.com/auth/googlehealth.nutrition.readonly",
			"https://www.googleapis.com/auth/googlehealth.profile.readonly",
			"https://www.googleapis.com/auth/googlehealth.settings.readonly",
			"https://www.googleapis.com/auth/googlehealth.ecg.readonly",
			"https://www.googleapis.com/auth/googlehealth.irn.readonly",
			"https://www.googleapis.com/auth/googlehealth.location.readonly",
		}}
	redirect, err := url.Parse(config.RedirectURL)
	if err != nil || redirect.Scheme != "https" || redirect.Host == "" || redirect.Path != "/oauth/google/callback" || redirect.RawQuery != "" || redirect.Fragment != "" || redirect.User != nil || config.ClientID == "" || config.ClientSecret == "" {
		return nil, errors.New("invalid Google OAuth configuration")
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv("GOOGLE_TOKEN_KEY"))
	if err != nil || len(key) != 32 {
		return nil, errors.New("invalid Google token encryption key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Google{db: db, config: config, cipher: aead, limiter: rate.NewLimiter(2, 2), httpClient: &http.Client{Timeout: 30 * time.Second}}, nil
}

func (g *Google) context(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, g.httpClient)
}

func (g *Google) reader(ctx context.Context, source oauth2.TokenSource) provider.Reader {
	client := oauth2.NewClient(g.context(ctx), source)
	client.Timeout = time.Minute
	return provider.Reader{HTTP: client, Base: "https://health.googleapis.com", Limit: g.limiter}
}

func (g *Google) identity(ctx context.Context, reader provider.Reader) (string, error) {
	var identity provider.GoogleIdentity
	err := reader.Read(ctx, provider.Entry{Type: "identity", Version: "v4", Shape: "C"}, "resource", time.Time{}, func(raw json.RawMessage) error {
		return json.Unmarshal(raw, &identity)
	})
	if err != nil {
		return "", err
	}
	if identity.HealthUserId == nil || *identity.HealthUserId == "" {
		return "", errors.New("missing Google Health user ID")
	}
	return *identity.HealthUserId, nil
}

func (g *Google) Reader(ctx context.Context) (provider.Reader, int64, string, error) {
	var account int64
	var subject, status string
	var encrypted []byte
	providerAccount, err := models.HealthProviderAccounts.Query(
		sm.Where(models.HealthProviderAccounts.Columns.Provider.EQ(psql.S("google_health"))),
	).One(ctx, g.db)
	if err == nil {
		credential, credentialErr := models.FindOpsGoogleCredential(ctx, g.db, providerAccount.ID)
		err = credentialErr
		if err == nil {
			account, subject, encrypted, status = credential.AccountID, providerAccount.ExternalSubject, credential.RefreshToken, credential.Status
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		return provider.Reader{}, 0, "", ErrNotAuthorized
	}
	if err != nil {
		return provider.Reader{}, 0, "", err
	}
	if status == "reauthorization_required" {
		return provider.Reader{}, 0, "", ErrReauthorization
	}
	clear, err := g.cipher.Open(nil, nil, encrypted, []byte(subject))
	if err != nil {
		return provider.Reader{}, 0, "", errors.New("could not open Google authorization")
	}
	source := g.config.TokenSource(g.context(ctx), &oauth2.Token{RefreshToken: string(clear)})
	reader := g.reader(ctx, oauth2.ReuseTokenSource(nil, &persistingSource{ctx: ctx, google: g, source: source, account: account, subject: subject, refresh: string(clear), encrypted: encrypted}))
	actual, err := g.identity(ctx, reader)
	if err != nil {
		return provider.Reader{}, 0, "", err
	}
	if actual != subject {
		return provider.Reader{}, 0, "", errors.New("Google Health identity mismatch")
	}
	return reader, account, subject, nil
}

type persistingSource struct {
	ctx              context.Context
	google           *Google
	source           oauth2.TokenSource
	account          int64
	subject, refresh string
	encrypted        []byte
}

func (s *persistingSource) Token() (*oauth2.Token, error) {
	if err := s.google.limiter.Wait(s.ctx); err != nil {
		return nil, err
	}
	token, err := s.source.Token()
	if err != nil {
		var rejected *oauth2.RetrieveError
		if errors.As(err, &rejected) && rejected.ErrorCode == "invalid_grant" {
			_, writeErr := models.OpsGoogleCredentials.Update(
				(&models.OpsGoogleCredentialSetter{
					Status:    omit.From("reauthorization_required"),
					UpdatedAt: omit.From(time.Now()),
				}).UpdateMod(),
				um.Where(psql.And(
					models.OpsGoogleCredentials.Columns.AccountID.EQ(psql.Arg(s.account)),
					models.OpsGoogleCredentials.Columns.RefreshToken.EQ(psql.Arg(s.encrypted)),
				)),
			).All(s.ctx, s.google.db)
			if writeErr != nil {
				return nil, writeErr
			}
			return nil, ErrReauthorization
		}
		return nil, errors.New("Google Health token refresh failed")
	}
	refresh := token.RefreshToken
	scopes, _ := token.Extra("scope").(string)
	if refresh == "" {
		refresh = s.refresh
	}
	if refresh == s.refresh && scopes == "" {
		return token, nil
	}
	updated := s.encrypted
	if refresh != s.refresh {
		updated = s.google.cipher.Seal(nil, nil, []byte(refresh), []byte(s.subject))
	}
	setter := &models.OpsGoogleCredentialSetter{
		RefreshToken: omit.From(updated),
		UpdatedAt:    omit.From(time.Now()),
	}
	if scopes != "" {
		setter.GrantedScopes = omitnull.From(scopes)
	}
	updatedRows, err := models.OpsGoogleCredentials.Update(
		setter.UpdateMod(),
		um.Where(psql.And(
			models.OpsGoogleCredentials.Columns.AccountID.EQ(psql.Arg(s.account)),
			models.OpsGoogleCredentials.Columns.RefreshToken.EQ(psql.Arg(s.encrypted)),
			models.OpsGoogleCredentials.Columns.Status.EQ(psql.S("authorized")),
		)),
	).Exec(s.ctx, s.google.db)
	if err != nil {
		return nil, err
	}
	if updatedRows != 1 {
		return nil, ErrNotAuthorized
	}
	s.refresh, s.encrypted = refresh, updated
	return token, nil
}
