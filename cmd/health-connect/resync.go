package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"strings"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
)

func enqueueResync(ctx context.Context, db bob.DB, args []string) error {
	flags := flag.NewFlagSet("sync", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	kind := flags.String("type", "", "Google Health data type")
	from := flags.String("from", "", "inclusive date in YYYY-MM-DD format")
	to := flags.String("to", "", "exclusive date in YYYY-MM-DD format")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return errors.New("invalid sync options")
	}
	entry, ok := resyncEntry(*kind)
	if !ok {
		return errors.New("unknown data type")
	}
	start, err := time.Parse(time.DateOnly, *from)
	if err != nil {
		return errors.New("invalid from date")
	}
	end, err := time.Parse(time.DateOnly, *to)
	tomorrow := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)
	if err != nil || !end.After(start) || end.After(tomorrow) {
		return errors.New("invalid to date")
	}
	windowless := entry.Shape == "C" || entry.Type == "irregular-rhythm-notification"
	if windowless {
		start = end.AddDate(0, 0, -1)
	}
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		for _, mode := range representations {
			if !strings.Contains(entry.Methods, mode.code) {
				continue
			}
			_, err := tx.ExecContext(ctx, `INSERT INTO ops.resync_windows(provider_type,representation,day)
   SELECT $1,$2,d::date FROM generate_series($3::date::timestamp,($4::date - 1)::timestamp,interval '1 day') d
   ON CONFLICT(provider_type,representation,day) DO UPDATE SET next_attempt=now(),requested_at=now(),attempts=0`, entry.Type, mode.rep, start, end)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func resyncEntry(kind string) (google.Entry, bool) {
	for _, entry := range google.Catalog {
		if entry.Type == kind {
			return entry, true
		}
	}
	return google.Entry{}, false
}

func runResync(ctx context.Context, db bob.DB, reader google.Reader, account int64, subject string) error {
	rows, err := db.QueryContext(ctx, `SELECT provider_type,representation,day,requested_at FROM ops.resync_windows
 WHERE next_attempt<=now() ORDER BY requested_at,day DESC,provider_type,representation LIMIT 12`)
	if err != nil {
		return err
	}
	type job struct {
		kind, rep      string
		day, requested time.Time
	}
	var jobs []job
	for rows.Next() {
		var j job
		if err := rows.Scan(&j.kind, &j.rep, &j.day, &j.requested); err != nil {
			rows.Close()
			return err
		}
		jobs = append(jobs, j)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, j := range jobs {
		entry, valid := resyncEntry(j.kind)
		if !valid {
			return errors.New("queued type removed from catalog")
		}
		if err := snapshot(ctx, db, reader, entry, j.rep, j.day, account, subject); err != nil {
			log.Printf("manual sync failed type=%s representation=%s", j.kind, j.rep)
			_, err = db.ExecContext(ctx, `UPDATE ops.resync_windows SET attempts=attempts+1,
   next_attempt=now()+least(interval '1 day',interval '15 minutes' * power(2,least(attempts,7)))
   WHERE provider_type=$1 AND representation=$2 AND day=$3 AND requested_at=$4`, j.kind, j.rep, j.day, j.requested)
			if err != nil {
				return err
			}
			continue
		}
		_, err = db.ExecContext(ctx, "DELETE FROM ops.resync_windows WHERE provider_type=$1 AND representation=$2 AND day=$3 AND requested_at=$4", j.kind, j.rep, j.day, j.requested)
		if err != nil {
			return err
		}
	}
	return nil
}
