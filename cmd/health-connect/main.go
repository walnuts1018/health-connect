package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/graph"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
	"golang.org/x/oauth2"
	"golang.org/x/time/rate"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := execute(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal("command failed")
	}
}
func execute(ctx context.Context) error {
	env := os.Getenv
	if len(os.Args) < 2 || env("DATABASE_URL") == "" {
		return errors.New("configuration")
	}
	db, err := bob.Open("pgx", env("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	switch os.Args[1] {
	case "migrate":
		if len(os.Args) != 3 || os.Args[2] != "up" {
			return errors.New("usage")
		}
		return goose.UpContext(ctx, db.DB, "migrations")
	case "status":
		rows, err := models.OpsCoverages.Query().All(ctx, db)
		if err != nil {
			return err
		}
		for _, v := range rows {
			fmt.Println(v.StreamID, v.WindowKey, v.Status)
		}
		return nil
	case "sync":
		return enqueueResync(ctx, db, os.Args[2:])
	case "run":
	default:
		return errors.New("command")
	}
	owner := env("EXPECTED_GOOGLE_HEALTH_USER_ID")
	for _, k := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REFRESH_TOKEN", "EXPECTED_GOOGLE_HEALTH_USER_ID"} {
		if env(k) == "" {
			return errors.New("configuration")
		}
	}
	cfg := oauth2.Config{ClientID: env("GOOGLE_CLIENT_ID"), ClientSecret: env("GOOGLE_CLIENT_SECRET"), Endpoint: oauth2.Endpoint{TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}}
	client := cfg.Client(ctx, &oauth2.Token{RefreshToken: env("GOOGLE_REFRESH_TOKEN")})
	client.Timeout = time.Minute
	r := google.Reader{HTTP: client, Base: "https://health.googleapis.com", Limit: rate.NewLimiter(2, 2)}
	if err := r.Read(ctx, google.Entry{Type: "identity", Version: "v4", Shape: "C"}, "resource", time.Time{}, func(raw json.RawMessage) error {
		var identity google.GoogleIdentity
		if json.Unmarshal(raw, &identity) != nil || identity.HealthUserId == nil || *identity.HealthUserId != owner {
			return errors.New("identity mismatch")
		}
		return nil
	}); err != nil {
		return err
	}
	var id int64
	err = db.QueryRowContext(ctx, "INSERT INTO health.provider_accounts(provider,external_subject) VALUES('google_health',$1) ON CONFLICT(provider) DO UPDATE SET provider=excluded.provider WHERE health.provider_accounts.external_subject=excluded.external_subject RETURNING id", owner).Scan(&id)
	if err != nil {
		return err
	}
	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	var ok bool
	if lock.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(548392)").Scan(&ok) != nil || !ok {
		return errors.New("leader")
	}
	if os.Args[1] == "run" {
		mux := http.NewServeMux()
		api, err := graph.New(ctx, db, env("OIDC_ISSUER"), env("OIDC_AUDIENCE"), env("EXPECTED_OWNER_SUBJECT"))
		if err != nil {
			return err
		}
		mux.Handle("POST /graphql", api)
		mux.HandleFunc("GET /livez", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
		mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
			v, err := goose.GetDBVersionContext(r.Context(), db.DB)
			if err != nil || v != 6 {
				w.WriteHeader(503)
			}
		})
		srv := http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		defer srv.Close()
		go func() {
			if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				log.Fatal("http server failed")
			}
		}()
	}
	historyStart := env("SYNC_HISTORY_START")
	if historyStart == "" {
		historyStart = "2007-01-01"
	}
	earliest, err := time.Parse(time.DateOnly, historyStart)
	if err != nil {
		return errors.New("invalid history start")
	}
	for {
		failed := false
		today := time.Now().UTC().Truncate(24 * time.Hour)
		for _, resource := range google.Resources {
			if err := snapshot(ctx, db, r, resource, "resource", today, id, owner); err != nil {
				failed = true
				log.Printf("resource failed type=%s", resource.Type)
			}
		}
		for day := 0; day < 3; day++ {
			for _, e := range google.Catalog {
				if day > 0 && (e.Shape == "C" || e.Type == "irregular-rhythm-notification") {
					continue
				}
				for _, m := range representations {
					if !strings.Contains(e.Methods, m.code) {
						continue
					}
					if err := ctx.Err(); err != nil {
						return err
					}
					if err := lock.PingContext(ctx); err != nil {
						return err
					}
					if err := snapshot(ctx, db, r, e, m.rep, today.AddDate(0, 0, -day), id, owner); err != nil {
						failed = true
						log.Printf("sync failed type=%s representation=%s", e.Type, m.rep)
					}
				}
			}
		}
		if err := syncWorkoutExports(ctx, db, r, id); err != nil {
			failed = true
			log.Print("workout export sync failed")
		}
		if err := syncHistory(ctx, db, r, id, owner, earliest, today); err != nil {
			failed = true
			log.Print("history scheduling failed")
		}
		if err := runResync(ctx, db, r, id, owner); err != nil {
			failed = true
			log.Print("manual sync scheduling failed")
		}
		if failed {
			log.Print("sync cycle finished with failures")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Minute):
		}
	}
}
