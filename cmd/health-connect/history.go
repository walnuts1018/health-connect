package main

import (
	"context"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
)

var representations = []struct{ code, rep string }{
	{"L", "raw"}, {"R", "reconciled"}, {"C", "civil_rollup"}, {"A", "civil_rollup"}, {"A", "physical_rollup"},
}

func syncHistory(ctx context.Context, db bob.DB, reader google.Reader, account int64, subject string, earliest, today time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	for _, entry := range google.Catalog {
		if entry.Shape == "C" || entry.Type == "irregular-rhythm-notification" {
			continue
		}
		for _, mode := range representations {
			if !strings.Contains(entry.Methods, mode.code) {
				continue
			}
			dates, err := historyWindows(ctx, db, account, entry.Type, mode.rep, earliest, today)
			if err != nil {
				return err
			}
			for _, day := range dates {
				if err := ctx.Err(); err != nil {
					return err
				}
				if err := snapshot(ctx, db, reader, entry, mode.rep, day, account, subject); err != nil {
					log.Printf("history window failed type=%s representation=%s", entry.Type, mode.rep)
					break
				}
			}
		}
	}
	return nil
}

func historyWindows(ctx context.Context, db bob.DB, account int64, kind, rep string, earliest, today time.Time) ([]time.Time, error) {
	lastDay := today.AddDate(0, 0, -3)
	if earliest.After(lastDay) {
		return nil, nil
	}
	streams, err := models.OpsStreams.Query(
		sm.Where(models.OpsStreams.Columns.ProviderAccountID.EQ(psql.Arg(account))),
		sm.Where(models.OpsStreams.Columns.ProviderType.EQ(psql.Arg(kind))),
		sm.Where(models.OpsStreams.Columns.Representation.EQ(psql.Arg(rep))),
	).All(ctx, db)
	if err != nil {
		return nil, err
	}
	type coverageWindow struct {
		windowKey  string
		attempted  time.Time
		hasAttempt bool
		succeeded  time.Time
		hasSuccess bool
	}
	var coverage []coverageWindow
	for _, stream := range streams {
		rows, err := stream.Coverages().All(ctx, db)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			attempted, hasAttempt := row.Attempted.Get()
			succeeded, hasSuccess := row.Succeeded.Get()
			coverage = append(coverage, coverageWindow{
				windowKey:  row.WindowKey,
				attempted:  attempted,
				hasAttempt: hasAttempt,
				succeeded:  succeeded,
				hasSuccess: hasSuccess,
			})
		}
	}
	now := time.Now()
	type candidate struct {
		day              time.Time
		recent           bool
		successMissing   bool
		attempted        time.Time
		attemptedMissing bool
	}
	var candidates []candidate
	for day := earliest; !day.After(lastDay); day = day.AddDate(0, 0, 1) {
		windowKey := day.Format(time.DateOnly)
		recent := !day.Before(lastDay.AddDate(0, 0, -27))
		found := false
		for _, row := range coverage {
			if row.windowKey != windowKey {
				continue
			}
			found = true
			if !row.hasAttempt {
				candidates = append(candidates, candidate{day: day, recent: recent, successMissing: !row.hasSuccess, attemptedMissing: true})
				continue
			}
			if !row.attempted.Before(now.Add(-24 * time.Hour)) {
				continue
			}
			retryAfter := now.Add(-90 * 24 * time.Hour)
			if recent {
				retryAfter = now.Add(-24 * time.Hour)
			}
			if !row.hasSuccess || row.succeeded.Before(retryAfter) {
				candidates = append(candidates, candidate{day: day, recent: recent, successMissing: !row.hasSuccess, attempted: row.attempted})
			}
		}
		if !found {
			candidates = append(candidates, candidate{day: day, recent: recent, successMissing: true, attemptedMissing: true})
		}
	}
	slices.SortFunc(candidates, func(a, b candidate) int {
		if a.recent != b.recent {
			if a.recent {
				return -1
			}
			return 1
		}
		if a.successMissing != b.successMissing {
			if a.successMissing {
				return -1
			}
			return 1
		}
		if a.attemptedMissing != b.attemptedMissing {
			if a.attemptedMissing {
				return -1
			}
			return 1
		}
		if !a.attempted.Equal(b.attempted) {
			if a.attempted.Before(b.attempted) {
				return -1
			}
			return 1
		}
		if !a.day.Equal(b.day) {
			if a.day.After(b.day) {
				return -1
			}
			return 1
		}
		return 0
	})
	result := make([]time.Time, 0, min(len(candidates), 3))
	for _, candidate := range candidates[:min(len(candidates), 3)] {
		result = append(result, time.Date(candidate.day.Year(), candidate.day.Month(), candidate.day.Day(), 0, 0, 0, 0, time.UTC))
	}
	return result, nil
}
