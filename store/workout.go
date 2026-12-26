package store

import (
	"context"
	"crypto/sha256"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/dialect"
	"github.com/stephenafamo/bob/dialect/psql/dm"
	"github.com/stephenafamo/bob/dialect/psql/im"
	"github.com/walnuts1018/health-connect/domain"
	"github.com/walnuts1018/health-connect/store/models"
)

type WorkoutExport struct {
	RecordID   int64
	Partial    bool
	MIME       string
	Raw        []byte
	Activities []domain.Activity
}

func SaveWorkout(ctx context.Context, db bob.DB, export WorkoutExport) error {
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		if _, err := models.HealthWorkoutExports.Delete(
			dm.Where(psql.And(
				models.HealthWorkoutExports.Columns.RecordID.EQ(psql.Arg(export.RecordID)),
				models.HealthWorkoutExports.Columns.PartialData.EQ(psql.Arg(export.Partial)),
			)),
		).Exec(ctx, tx); err != nil {
			return err
		}
		digest := sha256.Sum256(export.Raw)
		id, partial := omit.From(export.RecordID), omit.From(export.Partial)
		if _, err := models.HealthWorkoutExports.Insert(&models.HealthWorkoutExportSetter{RecordID: id, PartialData: partial, MimeType: omit.From(export.MIME), RawTCX: omit.From(export.Raw), Sha256: omit.From(digest[:]), ParserVersion: omit.From(int32(1))}).One(ctx, tx); err != nil {
			return err
		}
		for activityIndex, activity := range export.Activities {
			a := omit.From(int32(activityIndex))
			if _, err := models.HealthWorkoutActivities.Insert(&models.HealthWorkoutActivitySetter{RecordID: id, PartialData: partial, Ord0: a, Sport: omitnull.FromPtr(activity.Sport), ActivityID: omitnull.FromPtr(activity.ID), Notes: omitnull.FromPtr(activity.Notes)}).One(ctx, tx); err != nil {
				return err
			}
			for lapIndex, lap := range activity.Laps {
				l := omit.From(int32(lapIndex))
				if _, err := models.HealthWorkoutLaps.Insert(&models.HealthWorkoutLapSetter{RecordID: id, PartialData: partial, Ord0: a, Ord1: l, StartAt: omitnull.FromPtr(lap.Start), TotalSeconds: omitnull.FromPtr(lap.TotalTimeSeconds), DistanceMeters: omitnull.FromPtr(lap.DistanceMeters), Calories: omitnull.FromPtr(lap.Calories), Intensity: omitnull.FromPtr(lap.Intensity), TriggerMethod: omitnull.FromPtr(lap.TriggerMethod)}).One(ctx, tx); err != nil {
					return err
				}
				for trackIndex, track := range lap.Tracks {
					k := omit.From(int32(trackIndex))
					if _, err := models.HealthWorkoutTracks.Insert(&models.HealthWorkoutTrackSetter{RecordID: id, PartialData: partial, Ord0: a, Ord1: l, Ord2: k}).One(ctx, tx); err != nil {
						return err
					}
					points := make([]bob.Mod[*dialect.InsertQuery], 0, min(len(track.Points), 500))
					for pointIndex, point := range track.Points {
						observed, remainder := split(point.Time)
						points = append(points, &models.HealthWorkoutRoutePointSetter{RecordID: id, PartialData: partial, Ord0: a, Ord1: l, Ord2: k, Ord3: omit.From(int32(pointIndex)), ObservedAt: observed, SubmicrosecondNS: remainder, Latitude: omitnull.FromPtr(point.Latitude), Longitude: omitnull.FromPtr(point.Longitude), AltitudeMeters: omitnull.FromPtr(point.AltitudeMeters), DistanceMeters: omitnull.FromPtr(point.DistanceMeters), HeartRateBPM: omitnull.FromPtr(point.HeartRate), Cadence: omitnull.FromPtr(point.Cadence), SpeedMPS: omitnull.FromPtr(point.Speed), Watts: omitnull.FromPtr(point.Watts), RunCadence: omitnull.FromPtr(point.RunCadence)})
						if len(points) == 500 || pointIndex+1 == len(track.Points) {
							if _, err := models.HealthWorkoutRoutePoints.Insert(points...).Exec(ctx, tx); err != nil {
								return err
							}
							points = points[:0]
						}
					}
				}
			}
		}
		_, err := models.IngestFailedExports.Delete(
			dm.Where(psql.And(
				models.IngestFailedExports.Columns.RecordID.EQ(psql.Arg(export.RecordID)),
				models.IngestFailedExports.Columns.PartialData.EQ(psql.Arg(export.Partial)),
			)),
		).Exec(ctx, tx)
		return err
	})
}

func UpsertWorkoutExportFailure(ctx context.Context, db bob.DB, id int64, partial bool, raw []byte) error {
	_, err := models.IngestFailedExports.Insert(
		&models.IngestFailedExportSetter{
			RecordID:    omit.From(id),
			PartialData: omit.From(partial),
			RawTCX:      omit.From(raw),
		},
		im.OnConflict(models.IngestFailedExports.Columns.RecordID, models.IngestFailedExports.Columns.PartialData).DoUpdate(
			im.Set(
				im.SetExpr(models.IngestFailedExports.Columns.RawTCX).To(im.Excluded("raw_tcx")),
				im.SetExpr(models.IngestFailedExports.Columns.FailedAt).To(psql.F("now")),
			),
		),
	).One(ctx, db)
	return err
}
