package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store"
)

func syncWorkoutExports(ctx context.Context, db bob.DB, reader google.Reader, account int64) error {
	rows, err := db.QueryContext(ctx, `
 SELECT i.id,i.external_id,mode.partial_data
 FROM health.workouts w
 JOIN ingest.records i ON i.id=w.record_id
 JOIN ops.streams s ON s.id=i.stream_id
 CROSS JOIN (VALUES(false),(true)) mode(partial_data)
 LEFT JOIN health.workout_exports x ON x.record_id=i.id AND x.partial_data=mode.partial_data
 LEFT JOIN ingest.failed_exports f ON f.record_id=i.id AND f.partial_data=mode.partial_data
 WHERE s.provider_account_id=$1 AND s.representation='raw' AND i.external_id IS NOT NULL AND i.absent_since IS NULL
 AND (f.failed_at IS NULL OR f.failed_at<now()-interval '1 day')
 AND (x.fetched_at IS NULL OR x.fetched_at<now()-interval '30 days')
 ORDER BY x.fetched_at NULLS FIRST,i.id,mode.partial_data LIMIT 30`, account)
	if err != nil {
		return err
	}
	type job struct {
		id      int64
		name    string
		partial bool
	}
	var jobs []job
	for rows.Next() {
		var j job
		if err = rows.Scan(&j.id, &j.name, &j.partial); err != nil {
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
		raw, mime, err := reader.Export(ctx, j.name, j.partial)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			var request *google.RequestError
			if errors.As(err, &request) && request.Status == http.StatusNotFound {
				if err = recordExportFailure(ctx, db, j.id, j.partial, []byte{}); err != nil {
					return err
				}
				continue
			}
			return err
		}
		activities, err := google.DecodeTCX(raw)
		if err != nil {
			if err = recordExportFailure(ctx, db, j.id, j.partial, raw); err != nil {
				return err
			}
			log.Print("workout export schema error")
			continue
		}
		if err = store.SaveWorkout(ctx, db, store.WorkoutExport{RecordID: j.id, Partial: j.partial, MIME: mime, Raw: raw, Activities: activities}); err != nil {
			return err
		}
	}
	return nil
}

func recordExportFailure(ctx context.Context, db bob.DB, id int64, partial bool, raw []byte) error {
	_, err := db.ExecContext(ctx, `INSERT INTO ingest.failed_exports(record_id,partial_data,raw_tcx) VALUES($1,$2,$3)
 ON CONFLICT(record_id,partial_data) DO UPDATE SET raw_tcx=excluded.raw_tcx,failed_at=now()`, id, partial, raw)
	if err != nil {
		return errors.New("record failed export")
	}
	return nil
}
