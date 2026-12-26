package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/oauth"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
	"golang.org/x/sync/errgroup"
)

func collect(ctx context.Context, db bob.DB) error {
	env := os.Getenv
	googleOAuth, err := oauth.NewGoogle(db)
	if err != nil {
		return err
	}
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
	if err = queryBobRow(ctx, lock, psql.Select(
		sm.Columns(psql.F("pg_try_advisory_lock", psql.Arg(databaseLock))),
	), &acquired); err != nil {
		return err
	}
	if !acquired {
		return errors.New("another collection or migration owns the database lock")
	}
	r, id, owner, err := googleOAuth.Reader(ctx)
	if errors.Is(err, oauth.ErrReauthorization) {
		log.Print("Waiting for Google Health reauthorization")
		return nil
	}
	if errors.Is(err, oauth.ErrNotAuthorized) {
		log.Print("Waiting for initial Google Health consent")
		return nil
	}
	if err != nil {
		return err
	}
	var failed atomic.Bool
	now := time.Now()
	today := now.UTC().Truncate(24 * time.Hour)
	unsupportedCutoff := now.Add(-7 * 24 * time.Hour)
	resourceCutoff := now.Add(-6 * time.Hour)

	for _, resource := range google.Resources {
		if windowRecentlySucceeded(ctx, db, id, resource.Type, "resource", today.Format(time.DateOnly), resourceCutoff) {
			continue
		}
		if err := snapshot(ctx, db, r, resource, "resource", today, id, owner); err != nil {
			failed.Store(true)
			log.Printf("resource failed type=%s", resource.Type)
		}
	}

	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(2)
	for day := range 2 {
		targetDay := today.AddDate(0, 0, -day)
		dayKey := targetDay.Format(time.DateOnly)
		for _, e := range google.Catalog {
			if e.Shape == "C" {
				continue
			}
			if day > 0 && e.Type == "irregular-rhythm-notification" {
				continue
			}
			for _, m := range representations {
				if !strings.Contains(e.Methods, m.code) {
					continue
				}
				if streamUnsupportedRecently(ctx, db, id, e.Type, m.rep, unsupportedCutoff) {
					continue
				}
				if day > 0 {
					cutoff := now.Add(-6 * time.Hour)
					if m.rep == "physical_rollup" {
						cutoff = today
					}
					if windowRecentlySucceeded(ctx, db, id, e.Type, m.rep, dayKey, cutoff) {
						continue
					}
				}
				e, rep := e, m.rep
				group.Go(func() error {
					if groupCtx.Err() != nil {
						return nil
					}
					if err := snapshot(groupCtx, db, r, e, rep, targetDay, id, owner); err != nil {
						failed.Store(true)
						log.Printf("sync failed type=%s representation=%s", e.Type, rep)
					}
					return nil
				})
			}
		}
	}
	_ = group.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := syncWorkoutExports(ctx, db, r, id); err != nil {
		failed.Store(true)
		log.Print("workout export sync failed")
	}
	if err := syncHistory(ctx, db, r, id, owner, earliest, today); err != nil {
		failed.Store(true)
		log.Print("history scheduling failed")
	}
	if err := syncCatalogs(ctx, db, r, id, owner, today); err != nil {
		failed.Store(true)
		log.Print("catalog sync failed")
	}
	if failed.Load() {
		return errors.New("collection finished with failures")
	}

	return nil
}

func syncCatalogs(ctx context.Context, db bob.DB, r google.Reader, account int64, owner string, today time.Time) error {
	failed := false
	cutoff := time.Now().Add(-24 * time.Hour)
	for _, e := range google.Catalog {
		if e.Shape != "C" {
			continue
		}
		for _, m := range representations {
			if !strings.Contains(e.Methods, m.code) {
				continue
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if windowRecentlySucceeded(ctx, db, account, e.Type, m.rep, "all", cutoff) {
				continue
			}
			catalogCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			err := snapshot(catalogCtx, db, r, e, m.rep, today, account, owner)
			cancel()
			if err != nil {
				failed = true
				log.Printf("catalog sync failed type=%s representation=%s", e.Type, m.rep)
			}
		}
	}
	if failed {
		return errors.New("catalog sync finished with failures")
	}
	return nil
}

func windowRecentlySucceeded(ctx context.Context, db bob.DB, account int64, providerType, rep, key string, cutoff time.Time) bool {
	stream, err := models.OpsStreams.Query(
		sm.Where(models.OpsStreams.Columns.ProviderAccountID.EQ(psql.Arg(account))),
		sm.Where(models.OpsStreams.Columns.ProviderType.EQ(psql.Arg(providerType))),
		sm.Where(models.OpsStreams.Columns.Representation.EQ(psql.Arg(rep))),
	).One(ctx, db)
	if err != nil {
		return false
	}
	cov, err := models.OpsCoverages.Query(
		sm.Where(models.OpsCoverages.Columns.StreamID.EQ(psql.Arg(stream.ID))),
		sm.Where(models.OpsCoverages.Columns.WindowKey.EQ(psql.Arg(key))),
		sm.Where(models.OpsCoverages.Columns.Status.EQ(psql.S("succeeded"))),
	).One(ctx, db)
	if err != nil {
		return false
	}
	succeeded, ok := cov.Succeeded.Get()
	return ok && succeeded.After(cutoff)
}

func streamUnsupportedRecently(ctx context.Context, db bob.DB, account int64, providerType, rep string, cutoff time.Time) bool {
	stream, err := models.OpsStreams.Query(
		sm.Where(models.OpsStreams.Columns.ProviderAccountID.EQ(psql.Arg(account))),
		sm.Where(models.OpsStreams.Columns.ProviderType.EQ(psql.Arg(providerType))),
		sm.Where(models.OpsStreams.Columns.Representation.EQ(psql.Arg(rep))),
	).One(ctx, db)
	if err != nil {
		return false
	}
	cov, err := models.OpsCoverages.Query(
		sm.Where(models.OpsCoverages.Columns.StreamID.EQ(psql.Arg(stream.ID))),
		sm.OrderBy(models.OpsCoverages.Columns.Attempted).Desc(),
		sm.Limit(1),
	).One(ctx, db)
	if err != nil || cov.Status != "unsupported" {
		return false
	}
	attempted, ok := cov.Attempted.Get()
	return ok && attempted.After(cutoff)
}
