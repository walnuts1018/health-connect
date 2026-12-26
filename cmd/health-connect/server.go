package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph"
	"github.com/walnuts1018/health-connect/oauth"
)

const schemaVersion = 8

func serve(ctx context.Context, db bob.DB) (*http.Server, error) {
	env := os.Getenv
	mux := http.NewServeMux()
	owner, err := graph.NewOwner(ctx, env("OIDC_ISSUER"), env("OIDC_AUDIENCE"), env("EXPECTED_OWNER_SUBJECT"))
	if err != nil {
		return nil, err
	}
	googleOAuth, err := oauth.NewGoogle(db)
	if err != nil {
		return nil, err
	}
	mux.Handle("POST /graphql", owner(graph.Handler(db)))
	mux.Handle("POST /oauth/google/start", owner(http.HandlerFunc(googleOAuth.Start)))
	mux.Handle("GET /oauth/google/status", owner(http.HandlerFunc(googleOAuth.Status)))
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
