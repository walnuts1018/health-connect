package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
	"golang.org/x/oauth2"
	"golang.org/x/time/rate"
)

func collect(ctx context.Context, db bob.DB) error {
	env := os.Getenv
	owner := env("EXPECTED_GOOGLE_HEALTH_USER_ID")
	for _, name := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REFRESH_TOKEN", "EXPECTED_GOOGLE_HEALTH_USER_ID"} {
		if env(name) == "" {
			return fmt.Errorf("missing configuration: %s", name)
		}
	}
	cfg := oauth2.Config{ClientID: env("GOOGLE_CLIENT_ID"), ClientSecret: env("GOOGLE_CLIENT_SECRET"), Endpoint: oauth2.Endpoint{TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}}
	client := cfg.Client(ctx, &oauth2.Token{RefreshToken: env("GOOGLE_REFRESH_TOKEN")})
	client.Timeout = time.Minute
	r := google.Reader{HTTP: client, Base: "https://health.googleapis.com", Limit: rate.NewLimiter(2, 2)}
	historyStart := env("SYNC_HISTORY_START")
	if historyStart == "" {
		historyStart = "2007-01-01"
	}
	earliest, err := time.Parse(time.DateOnly, historyStart)
	if err != nil {
		return errors.New("invalid history start")
	}

	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	var acquired bool
	if err = lock.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", databaseLock).Scan(&acquired); err != nil {
		return err
	}
	if !acquired {
		return errors.New("another collection or migration owns the database lock")
	}
	id, err := bindAccount(ctx, db, r, owner)
	if err != nil {
		return err
	}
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
		return errors.New("collection finished with failures")
	}

	return nil
}
