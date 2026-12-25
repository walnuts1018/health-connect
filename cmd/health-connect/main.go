package main

import (
	"context"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
	"golang.org/x/oauth2"
	"golang.org/x/time/rate"
	"log"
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
	srv, err := serve(ctx, db)
	if err != nil {
		return err
	}
	defer srv.Close()
	owner := env("EXPECTED_GOOGLE_HEALTH_USER_ID")
	for _, name := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REFRESH_TOKEN", "EXPECTED_GOOGLE_HEALTH_USER_ID"} {
		if env(name) == "" {
			log.Print("Google Health configuration incomplete; sync is paused")
			<-ctx.Done()
			return ctx.Err()
		}
	}
	cfg := oauth2.Config{ClientID: env("GOOGLE_CLIENT_ID"), ClientSecret: env("GOOGLE_CLIENT_SECRET"), Endpoint: oauth2.Endpoint{TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}}
	client := cfg.Client(ctx, &oauth2.Token{RefreshToken: env("GOOGLE_REFRESH_TOKEN")})
	client.Timeout = time.Minute
	r := google.Reader{HTTP: client, Base: "https://health.googleapis.com", Limit: rate.NewLimiter(2, 2)}
	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	var ok bool
	if lock.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(548392)").Scan(&ok) != nil || !ok {
		return errors.New("leader")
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
		if err := lock.PingContext(ctx); err != nil {
			return err
		}
		id, err := bindAccount(ctx, db, r, owner)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Print("Google Health identity unavailable")
			if err := waitSyncInterval(ctx); err != nil {
				return err
			}
			continue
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
			log.Print("sync cycle finished with failures")
		}
		if err := waitSyncInterval(ctx); err != nil {
			return err
		}
	}
}

func waitSyncInterval(ctx context.Context) error {
	timer := time.NewTimer(15 * time.Minute)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
