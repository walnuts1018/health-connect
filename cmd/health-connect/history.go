package main

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
	"golang.org/x/sync/errgroup"
)

var representations = []struct{ code, rep string }{
	{"L", "raw"}, {"R", "reconciled"}, {"C", "civil_rollup"}, {"A", "civil_rollup"}, {"A", "physical_rollup"},
}

type dateRange struct {
	start time.Time
	end   time.Time
}

func chunkDays(providerType, rep string) int {
	if providerType == "heart-rate" {
		if rep == "civil_rollup" {
			return 30
		}
		return 1
	}
	if rep == "civil_rollup" {
		return 30
	}
	if rep == "physical_rollup" {
		return 7
	}
	switch providerType {
	case "steps", "active-energy-burned", "total-calories", "distance", "skin-temperature-sensors":
		return 7
	default:
		return 90
	}
}

func syncHistory(ctx context.Context, db bob.DB, reader google.Reader, account int64, subject string, earliest, today time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	type streamQueue struct {
		entry  google.Entry
		rep    string
		chunks []dateRange
	}
	var queues []streamQueue
	for _, entry := range google.Catalog {
		if entry.Shape == "C" || entry.Type == "irregular-rhythm-notification" {
			continue
		}
		for _, mode := range representations {
			if !strings.Contains(entry.Methods, mode.code) {
				continue
			}
			chunks, err := historyChunks(ctx, db, account, entry, mode.rep, earliest, today)
			if err != nil {
				return err
			}
			if len(chunks) > 0 {
				queues = append(queues, streamQueue{entry: entry, rep: mode.rep, chunks: chunks})
			}
		}
	}

	const maxRounds = 12
	for round := range maxRounds {
		if ctx.Err() != nil {
			return nil
		}
		group, groupCtx := errgroup.WithContext(ctx)
		group.SetLimit(2)
		scheduled := 0
		for _, q := range queues {
			if round >= len(q.chunks) {
				continue
			}
			scheduled++
			q := q
			chunk := q.chunks[round]
			group.Go(func() error {
				if groupCtx.Err() != nil {
					return nil
				}
				if err := snapshotRange(groupCtx, db, reader, q.entry, q.rep, chunk.start, chunk.end, account, subject); err != nil {
					log.Printf("history chunk failed type=%s representation=%s window=%s..%s", q.entry.Type, q.rep, chunk.start.Format(time.DateOnly), chunk.end.Format(time.DateOnly))
				}
				return nil
			})
		}
		if scheduled == 0 {
			break
		}
		_ = group.Wait()
	}
	return nil
}

func historyChunks(ctx context.Context, db bob.DB, account int64, entry google.Entry, rep string, earliest, today time.Time) ([]dateRange, error) {
	endBoundary := today.AddDate(0, 0, -1)
	if !endBoundary.After(earliest) {
		return nil, nil
	}
	if streamUnsupportedRecently(ctx, db, account, entry.Type, rep, time.Now().Add(-7*24*time.Hour)) {
		return nil, nil
	}
	coverage := map[string]coverageInfo{}
	stream, err := models.OpsStreams.Query(
		sm.Where(models.OpsStreams.Columns.ProviderAccountID.EQ(psql.Arg(account))),
		sm.Where(models.OpsStreams.Columns.ProviderType.EQ(psql.Arg(entry.Type))),
		sm.Where(models.OpsStreams.Columns.Representation.EQ(psql.Arg(rep))),
	).One(ctx, db)
	if err == nil {
		rows, err := stream.Coverages().All(ctx, db)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			attempted, hasAttempt := row.Attempted.Get()
			succeeded, hasSuccess := row.Succeeded.Get()
			coverage[row.WindowKey] = coverageInfo{
				status:     row.Status,
				attempted:  attempted,
				hasAttempt: hasAttempt,
				succeeded:  succeeded,
				hasSuccess: hasSuccess,
			}
		}
	}

	now := time.Now()
	size := chunkDays(entry.Type, rep)
	var result []dateRange
	for curEnd := endBoundary; curEnd.After(earliest); curEnd = curEnd.AddDate(0, 0, -size) {
		curStart := curEnd.AddDate(0, 0, -size)
		if curStart.Before(earliest) {
			curStart = earliest
		}
		key := windowKey(entry, curStart, curEnd)
		info, found := coverage[key]
		if !found {
			result = append(result, dateRange{start: curStart, end: curEnd})
			continue
		}
		if info.status == "unsupported" && info.hasAttempt && info.attempted.After(now.Add(-7*24*time.Hour)) {
			continue
		}
		if info.status != "succeeded" && info.hasAttempt && info.attempted.After(now.Add(-24*time.Hour)) {
			continue
		}
		if info.status == "succeeded" && info.hasSuccess {
			retryAfter := now.Add(-90 * 24 * time.Hour)
			if !curEnd.Before(today.AddDate(0, 0, -30)) {
				retryAfter = now.Add(-24 * time.Hour)
			}
			if info.succeeded.After(retryAfter) {
				continue
			}
		}
		result = append(result, dateRange{start: curStart, end: curEnd})
	}
	return result, nil
}

type coverageInfo struct {
	status     string
	attempted  time.Time
	hasAttempt bool
	succeeded  time.Time
	hasSuccess bool
}
