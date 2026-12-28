package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph"
	"github.com/walnuts1018/health-connect/oauth"
)

const schemaVersion = 8

func serve(ctx context.Context, db bob.DB) (*http.Server, error) {
	mux := http.NewServeMux()
	zitadel, err := oauth.NewZitadel(ctx)
	if err != nil {
		return nil, err
	}
	googleOAuth, err := oauth.NewGoogle(db)
	if err != nil {
		return nil, err
	}
	mux.HandleFunc("GET /{$}", oauth.Home)
	mux.HandleFunc("GET /privacy", oauth.Privacy)
	mux.Handle("GET /admin", zitadel.RequireBrowserOwner(http.HandlerFunc(googleOAuth.Index)))
	mux.HandleFunc("GET /oauth2/login", zitadel.Login)
	mux.HandleFunc("GET /oauth2/callback", zitadel.Callback)
	mux.HandleFunc("POST /oauth2/logout", zitadel.Logout)
	mux.Handle("POST /graphql", zitadel.RequireGraphQL(graph.Handler(db)))
	mux.Handle("POST /oauth/google/start", zitadel.RequireOwner(http.HandlerFunc(googleOAuth.Start)))
	mux.Handle("GET /oauth/google/status", zitadel.RequireOwner(http.HandlerFunc(googleOAuth.Status)))
	mux.HandleFunc("GET /oauth/google/callback", googleOAuth.Callback)
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		conn, err := db.Conn(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		defer conn.Close()
		var v int64
		err = queryBobRow(r.Context(), conn, psql.Select(
			sm.Columns(psql.F("max", psql.Quote("version_id"))),
			sm.From(psql.Quote("public", "goose_db_version")),
			sm.Where(psql.Quote("is_applied").EQ(psql.Arg(true))),
		), &v)
		if err != nil || v != schemaVersion {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	srv := http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("http server failed")
		}
	}()
	return &srv, nil
}
