package main

import (
	"context"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
	"golang.org/x/time/rate"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestWeightSnapshot(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL")
	}
	ctx := context.Background()
	db, err := bob.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var id int64
	err = db.QueryRowContext(ctx, "INSERT INTO health.provider_accounts(provider,external_subject) VALUES ('test','synthetic') ON CONFLICT(provider) DO UPDATE SET provider='test' RETURNING id").Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"dataPoints":[{"weight":{"sampleTime":{"physicalTime":"2026-01-01T02:00:00.123456789Z"},"weightGrams":61321}}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
	defer srv.Close()
	read := google.Reader{HTTP: srv.Client(), Base: srv.URL, Limit: rate.NewLimiter(rate.Inf, 1)}
	e := google.Entry{Type: "weight", Field: "weight", Shape: "S", Version: "v4", Table: "weight_measurements"}
	run := func() error {
		return snapshot(ctx, db, read, e, "raw", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), id, "synthetic")
	}
	for range 2 {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	body = `{"dataPoints":[{"weight":{"unknown":1}}]}`
	if run() == nil {
		t.Fatal("schema error accepted")
	}
	var n int
	err = db.QueryRowContext(ctx, "SELECT count(*) FROM analytics.weight_measurements w JOIN health.records r ON w.record_id=r.id WHERE w.provider='test' AND kilograms=61.321 AND start_submicrosecond_ns=789").Scan(&n)
	if err != nil || n != 1 {
		t.Fatalf("rows %d: %v", n, err)
	}
}
