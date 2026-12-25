package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/graph"
)

const schemaVersion = 6

func serve(ctx context.Context, db bob.DB) (*http.Server, error) {
	env := os.Getenv
	mux := http.NewServeMux()
	api, err := graph.New(ctx, db, env("OIDC_ISSUER"), env("OIDC_AUDIENCE"), env("EXPECTED_OWNER_SUBJECT"))
	if err != nil {
		return nil, err
	}
	mux.Handle("POST /graphql", api)
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		v, err := goose.GetDBVersionContext(r.Context(), db.DB)
		if err != nil || v != schemaVersion {
			w.WriteHeader(503)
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
