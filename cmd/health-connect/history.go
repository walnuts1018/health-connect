package main

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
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
	if earliest.After(today.AddDate(0, 0, -3)) {
		return nil, nil
	}
	rows, err := db.QueryContext(ctx, `
 WITH dates AS (
   SELECT value::date AS day
   FROM generate_series($1::date::timestamp,$2::date::timestamp,interval '1 day') dates(value)
 ), coverage AS (
   SELECT c.window_key,c.attempted,c.succeeded
   FROM ops.coverage c JOIN ops.streams s ON s.id=c.stream_id
   WHERE s.provider_account_id=$3 AND s.provider_type=$4 AND s.representation=$5
 )
 SELECT day FROM dates LEFT JOIN coverage ON coverage.window_key=to_char(day,'YYYY-MM-DD')
 WHERE attempted IS NULL OR (
  attempted<now()-interval '1 day' AND (
   succeeded IS NULL OR
   succeeded<now()-CASE WHEN day >= $2::date-27 THEN interval '1 day' ELSE interval '90 days' END
  )
 )
 ORDER BY (day >= $2::date-27) DESC, (succeeded IS NULL) DESC,
          attempted NULLS FIRST,day DESC LIMIT 3`, earliest, today.AddDate(0, 0, -3), account, kind, rep)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []time.Time
	for rows.Next() {
		var day time.Time
		if err = rows.Scan(&day); err != nil {
			return nil, err
		}
		result = append(result, time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC))
	}
	return result, rows.Err()
}
