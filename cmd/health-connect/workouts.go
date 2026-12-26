package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/stephenafamo/bob/types/pgtypes"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store"
	"github.com/walnuts1018/health-connect/store/models"
)

func syncWorkoutExports(ctx context.Context, db bob.DB, reader google.Reader, account int64) error {
	streams, err := models.OpsStreams.Query(
		sm.Where(models.OpsStreams.Columns.ProviderAccountID.EQ(psql.Arg(account))),
		sm.Where(models.OpsStreams.Columns.Representation.EQ(psql.S("raw"))),
	).All(ctx, db)
	if err != nil {
		return err
	}
	var records models.IngestRecordSlice
	for _, stream := range streams {
		streamRecords, err := models.IngestRecords.Query(
			sm.Where(models.IngestRecords.Columns.StreamID.EQ(psql.Arg(stream.ID))),
			sm.Where(models.IngestRecords.Columns.ExternalID.IsNotNull()),
			sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		).All(ctx, db)
		if err != nil {
			return err
		}
		records = append(records, streamRecords...)
	}
	if len(records) == 0 {
		return nil
	}
	recordIDs := make(pgtypes.Array[int64], 0, len(records))
	recordNames := make(map[int64]string, len(records))
	for _, record := range records {
		if name, ok := record.ExternalID.Get(); ok {
			recordIDs = append(recordIDs, record.ID)
			recordNames[record.ID] = name
		}
	}
	if len(recordIDs) == 0 {
		return nil
	}
	recordIDFilter := psql.Any(psql.Cast(psql.Arg(recordIDs), "bigint[]"))
	workouts, err := models.HealthWorkouts.Query(
		sm.Where(models.HealthWorkouts.Columns.RecordID.EQ(recordIDFilter)),
	).All(ctx, db)
	if err != nil {
		return err
	}
	recordIDs = recordIDs[:0]
	for _, workout := range workouts {
		recordIDs = append(recordIDs, workout.RecordID)
	}
	if len(recordIDs) == 0 {
		return nil
	}
	recordIDFilter = psql.Any(psql.Cast(psql.Arg(recordIDs), "bigint[]"))
	exports, err := models.HealthWorkoutExports.Query(
		sm.Where(models.HealthWorkoutExports.Columns.RecordID.EQ(recordIDFilter)),
	).All(ctx, db)
	if err != nil {
		return err
	}
	failures, err := models.IngestFailedExports.Query(
		sm.Where(models.IngestFailedExports.Columns.RecordID.EQ(recordIDFilter)),
	).All(ctx, db)
	if err != nil {
		return err
	}
	type exportKey struct {
		id      int64
		partial bool
	}
	exportByKey := make(map[exportKey]time.Time, len(exports))
	for _, export := range exports {
		exportByKey[exportKey{export.RecordID, export.PartialData}] = export.FetchedAt
	}
	failureByKey := make(map[exportKey]time.Time, len(failures))
	for _, failure := range failures {
		if failedAt, ok := failure.FailedAt.Get(); ok {
			failureByKey[exportKey{failure.RecordID, failure.PartialData}] = failedAt
		}
	}
	type job struct {
		id       int64
		name     string
		partial  bool
		fetched  time.Time
		hasFetch bool
	}
	var jobs []job
	now := time.Now()
	for _, workout := range workouts {
		for _, partial := range []bool{false, true} {
			key := exportKey{workout.RecordID, partial}
			failedAt, failed := failureByKey[key]
			if failed && !failedAt.Before(now.Add(-24*time.Hour)) {
				continue
			}
			fetchedAt, fetched := exportByKey[key]
			if fetched && !fetchedAt.Before(now.Add(-30*24*time.Hour)) {
				continue
			}
			jobs = append(jobs, job{
				id: workout.RecordID, name: recordNames[workout.RecordID],
				partial: partial, fetched: fetchedAt, hasFetch: fetched,
			})
		}
	}
	slices.SortFunc(jobs, func(a, b job) int {
		if a.hasFetch != b.hasFetch {
			if !a.hasFetch {
				return -1
			}
			return 1
		}
		if a.fetched.Before(b.fetched) {
			return -1
		}
		if a.fetched.After(b.fetched) {
			return 1
		}
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		if a.partial == b.partial {
			return 0
		}
		if !a.partial {
			return -1
		}
		return 1
	})
	if len(jobs) > 30 {
		jobs = jobs[:30]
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
	if err := store.UpsertWorkoutExportFailure(ctx, db, id, partial, raw); err != nil {
		return errors.New("record failed export")
	}
	return nil
}
