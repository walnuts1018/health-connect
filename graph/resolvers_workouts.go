package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) WorkoutActivities(ctx context.Context, limit int, offset int) ([]*model.WorkoutActivities, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutActivities.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutActivities.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutActivities.Columns.RecordID).Asc(),
		sm.OrderBy(models.HealthWorkoutActivities.Columns.PartialData).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutActivities, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutActivities{
			RecordID:    int64StrPtr(row.RecordID),
			PartialData: boolPtr(row.PartialData),
			Ord0:        intPtr(int(row.Ord0)),
			Sport:       nullStrPtr(row.Sport),
			ActivityID:  nullStrPtr(row.ActivityID),
			Notes:       nullStrPtr(row.Notes),
		}
	}
	return out, nil
}

func (r *Resolver) WorkoutExports(ctx context.Context, limit int, offset int) ([]*model.WorkoutExports, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutExports.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutExports.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutExports.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutExports, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutExports{
			RecordID:      int64StrPtr(row.RecordID),
			PartialData:   boolPtr(row.PartialData),
			MimeType:      strPtr(row.MimeType),
			FetchedAt:     timeStrPtr(row.FetchedAt),
			ParserVersion: intPtr(int(row.ParserVersion)),
		}
	}
	return out, nil
}

func (r *Resolver) WorkoutLaps(ctx context.Context, limit int, offset int) ([]*model.WorkoutLaps, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutLaps.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutLaps.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutLaps.Columns.RecordID).Asc(),
		sm.OrderBy(models.HealthWorkoutLaps.Columns.PartialData).Asc(),
		sm.OrderBy(models.HealthWorkoutLaps.Columns.Ord0).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutLaps, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutLaps{
			RecordID:       int64StrPtr(row.RecordID),
			PartialData:    boolPtr(row.PartialData),
			Ord0:           intPtr(int(row.Ord0)),
			Ord1:           intPtr(int(row.Ord1)),
			StartAt:        nullTimeStrPtr(row.StartAt),
			TotalSeconds:   nullDecimalStrPtr(row.TotalSeconds),
			DistanceMeters: nullDecimalStrPtr(row.DistanceMeters),
			Calories:       nullInt32Ptr(row.Calories),
			Intensity:      nullStrPtr(row.Intensity),
			TriggerMethod:  nullStrPtr(row.TriggerMethod),
		}
	}
	return out, nil
}

func (r *Resolver) WorkoutRoutePoints(ctx context.Context, limit int, offset int) ([]*model.WorkoutRoutePoints, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutRoutePoints.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutRoutePoints.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutRoutePoints.Columns.RecordID).Asc(),
		sm.OrderBy(models.HealthWorkoutRoutePoints.Columns.PartialData).Asc(),
		sm.OrderBy(models.HealthWorkoutRoutePoints.Columns.Ord0).Asc(),
		sm.OrderBy(models.HealthWorkoutRoutePoints.Columns.Ord1).Asc(),
		sm.OrderBy(models.HealthWorkoutRoutePoints.Columns.Ord2).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutRoutePoints, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutRoutePoints{
			RecordID:         int64StrPtr(row.RecordID),
			PartialData:      boolPtr(row.PartialData),
			Ord0:             intPtr(int(row.Ord0)),
			Ord1:             intPtr(int(row.Ord1)),
			Ord2:             intPtr(int(row.Ord2)),
			Ord3:             intPtr(int(row.Ord3)),
			ObservedAt:       nullTimeStrPtr(row.ObservedAt),
			SubmicrosecondNs: nullInt16Ptr(row.SubmicrosecondNS),
			Latitude:         nullDecimalStrPtr(row.Latitude),
			Longitude:        nullDecimalStrPtr(row.Longitude),
			AltitudeMeters:   nullDecimalStrPtr(row.AltitudeMeters),
			DistanceMeters:   nullDecimalStrPtr(row.DistanceMeters),
			HeartRateBpm:     nullInt32Ptr(row.HeartRateBPM),
			Cadence:          nullInt32Ptr(row.Cadence),
			SpeedMps:         nullDecimalStrPtr(row.SpeedMPS),
			Watts:            nullDecimalStrPtr(row.Watts),
			RunCadence:       nullInt32Ptr(row.RunCadence),
		}
	}
	return out, nil
}

func (r *Resolver) WorkoutTracks(ctx context.Context, limit int, offset int) ([]*model.WorkoutTracks, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutTracks.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutTracks.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutTracks.Columns.RecordID).Asc(),
		sm.OrderBy(models.HealthWorkoutTracks.Columns.PartialData).Asc(),
		sm.OrderBy(models.HealthWorkoutTracks.Columns.Ord0).Asc(),
		sm.OrderBy(models.HealthWorkoutTracks.Columns.Ord1).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutTracks, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutTracks{
			RecordID:    int64StrPtr(row.RecordID),
			PartialData: boolPtr(row.PartialData),
			Ord0:        intPtr(int(row.Ord0)),
			Ord1:        intPtr(int(row.Ord1)),
			Ord2:        intPtr(int(row.Ord2)),
		}
	}
	return out, nil
}

func (r *Resolver) Workouts(ctx context.Context, limit int, offset int) ([]*model.Workouts, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkouts.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkouts.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.Workouts, len(rows))
	for i, row := range rows {
		out[i] = &model.Workouts{
			RecordID:                                                int64StrPtr(row.RecordID),
			ActiveDurationNs:                                        nullDecimalStrPtr(row.ActiveDurationNS),
			CreateTimeNs:                                            nullInt16Ptr(row.CreateTimeNS),
			CreateTime:                                              nullTimeStrPtr(row.CreateTime),
			DisplayName:                                             nullStrPtr(row.DisplayName),
			ExerciseMetadataHasGps:                                  nullBoolPtr(row.ExerciseMetadataHasGPS),
			ExerciseMetadataPoolLengthMillimeters:                   nullInt64StrPtr(row.ExerciseMetadataPoolLengthMillimeters),
			ExerciseType:                                            nullStrPtr(row.ExerciseType),
			IntervalCivilEndTimeDateDay:                             nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:                           nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:                            nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:                           nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:                         nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:                           nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:                         nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:                           nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:                         nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:                          nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:                         nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes:                       nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:                         nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds:                       nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                                       nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                                         nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:                                  nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:                                     nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                                       nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:                                nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			MetricsSummaryActiveZoneMinutes:                         nullInt64StrPtr(row.MetricsSummaryActiveZoneMinutes),
			MetricsSummaryAverageHeartRateBeatsPerMinute:            nullInt64StrPtr(row.MetricsSummaryAverageHeartRateBeatsPerMinute),
			MetricsSummaryAveragePaceSecondsPerMeter:                nullDecimalStrPtr(row.MetricsSummaryAveragePaceSecondsPerMeter),
			MetricsSummaryAverageSpeedMillimetersPerSecond:          nullDecimalStrPtr(row.MetricsSummaryAverageSpeedMillimetersPerSecond),
			MetricsSummaryCaloriesKcal:                              nullDecimalStrPtr(row.MetricsSummaryCaloriesKcal),
			MetricsSummaryDistanceMillimeters:                       nullDecimalStrPtr(row.MetricsSummaryDistanceMillimeters),
			MetricsSummaryElevationGainMillimeters:                  nullDecimalStrPtr(row.MetricsSummaryElevationGainMillimeters),
			MetricsSummaryHeartRateZoneDurationsLightTimeNs:         nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsLightTimeNS),
			MetricsSummaryHeartRateZoneDurationsModerateTimeNs:      nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsModerateTimeNS),
			MetricsSummaryHeartRateZoneDurationsPeakTimeNs:          nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsPeakTimeNS),
			MetricsSummaryHeartRateZoneDurationsVigorousTimeNs:      nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsVigorousTimeNS),
			MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute:   nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute),
			MetricsSummaryMobilityMetricsAvgGroundContactDba245136:  nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgGroundContactDba245136),
			MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters: nullInt64StrPtr(row.MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters),
			MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab: nullInt64StrPtr(row.MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab),
			MetricsSummaryMobilityMetricsAvgVerticalRatio:           nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgVerticalRatio),
			MetricsSummaryRunVo2Max:                                 nullDecimalStrPtr(row.MetricsSummaryRunVo2Max),
			MetricsSummarySteps:                                     nullInt64StrPtr(row.MetricsSummarySteps),
			MetricsSummaryTotalSwimLengths:                          nullDecimalStrPtr(row.MetricsSummaryTotalSwimLengths),
			Notes:                                                   nullStrPtr(row.Notes),
			UpdateTimeNs:                                            nullInt16Ptr(row.UpdateTimeNS),
			UpdateTime:                                              nullTimeStrPtr(row.UpdateTime),
			Kind:                                                    strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) WorkoutsExerciseEvents(ctx context.Context, limit int, offset int) ([]*model.WorkoutsExerciseEvents, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutsExerciseEvents.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutsExerciseEvents.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutsExerciseEvents.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutsExerciseEvents, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutsExerciseEvents{
			RecordID:          int64StrPtr(row.RecordID),
			Ord0:              int64StrPtr(row.Ord0),
			EventTimeNs:       nullInt16Ptr(row.EventTimeNS),
			EventTime:         nullTimeStrPtr(row.EventTime),
			EventUtcOffsetNs:  nullDecimalStrPtr(row.EventUtcOffsetNS),
			ExerciseEventType: nullStrPtr(row.ExerciseEventType),
		}
	}
	return out, nil
}

func (r *Resolver) WorkoutsSplitSummaries(ctx context.Context, limit int, offset int) ([]*model.WorkoutsSplitSummaries, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutsSplitSummaries.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutsSplitSummaries.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutsSplitSummaries.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutsSplitSummaries, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutsSplitSummaries{
			RecordID:                        int64StrPtr(row.RecordID),
			Ord0:                            int64StrPtr(row.Ord0),
			ActiveDurationNs:                nullDecimalStrPtr(row.ActiveDurationNS),
			EndTimeNs:                       nullInt16Ptr(row.EndTimeNS),
			EndTime:                         nullTimeStrPtr(row.EndTime),
			EndUtcOffsetNs:                  nullDecimalStrPtr(row.EndUtcOffsetNS),
			MetricsSummaryActiveZoneMinutes: nullInt64StrPtr(row.MetricsSummaryActiveZoneMinutes),
			MetricsSummaryAverageHeartRateBeatsPerMinute:            nullInt64StrPtr(row.MetricsSummaryAverageHeartRateBeatsPerMinute),
			MetricsSummaryAveragePaceSecondsPerMeter:                nullDecimalStrPtr(row.MetricsSummaryAveragePaceSecondsPerMeter),
			MetricsSummaryAverageSpeedMillimetersPerSecond:          nullDecimalStrPtr(row.MetricsSummaryAverageSpeedMillimetersPerSecond),
			MetricsSummaryCaloriesKcal:                              nullDecimalStrPtr(row.MetricsSummaryCaloriesKcal),
			MetricsSummaryDistanceMillimeters:                       nullDecimalStrPtr(row.MetricsSummaryDistanceMillimeters),
			MetricsSummaryElevationGainMillimeters:                  nullDecimalStrPtr(row.MetricsSummaryElevationGainMillimeters),
			MetricsSummaryHeartRateZoneDurationsLightTimeNs:         nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsLightTimeNS),
			MetricsSummaryHeartRateZoneDurationsModerateTimeNs:      nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsModerateTimeNS),
			MetricsSummaryHeartRateZoneDurationsPeakTimeNs:          nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsPeakTimeNS),
			MetricsSummaryHeartRateZoneDurationsVigorousTimeNs:      nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsVigorousTimeNS),
			MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute:   nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute),
			MetricsSummaryMobilityMetricsAvgGroundContactDba245136:  nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgGroundContactDba245136),
			MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters: nullInt64StrPtr(row.MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters),
			MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab: nullInt64StrPtr(row.MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab),
			MetricsSummaryMobilityMetricsAvgVerticalRatio:           nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgVerticalRatio),
			MetricsSummaryRunVo2Max:                                 nullDecimalStrPtr(row.MetricsSummaryRunVo2Max),
			MetricsSummarySteps:                                     nullInt64StrPtr(row.MetricsSummarySteps),
			MetricsSummaryTotalSwimLengths:                          nullDecimalStrPtr(row.MetricsSummaryTotalSwimLengths),
			SplitType:                                               nullStrPtr(row.SplitType),
			StartTimeNs:                                             nullInt16Ptr(row.StartTimeNS),
			StartTime:                                               nullTimeStrPtr(row.StartTime),
			StartUtcOffsetNs:                                        nullDecimalStrPtr(row.StartUtcOffsetNS),
		}
	}
	return out, nil
}

func (r *Resolver) WorkoutsSplits(ctx context.Context, limit int, offset int) ([]*model.WorkoutsSplits, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWorkoutsSplits.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWorkoutsSplits.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthWorkoutsSplits.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WorkoutsSplits, len(rows))
	for i, row := range rows {
		out[i] = &model.WorkoutsSplits{
			RecordID:                        int64StrPtr(row.RecordID),
			Ord0:                            int64StrPtr(row.Ord0),
			ActiveDurationNs:                nullDecimalStrPtr(row.ActiveDurationNS),
			EndTimeNs:                       nullInt16Ptr(row.EndTimeNS),
			EndTime:                         nullTimeStrPtr(row.EndTime),
			EndUtcOffsetNs:                  nullDecimalStrPtr(row.EndUtcOffsetNS),
			MetricsSummaryActiveZoneMinutes: nullInt64StrPtr(row.MetricsSummaryActiveZoneMinutes),
			MetricsSummaryAverageHeartRateBeatsPerMinute:            nullInt64StrPtr(row.MetricsSummaryAverageHeartRateBeatsPerMinute),
			MetricsSummaryAveragePaceSecondsPerMeter:                nullDecimalStrPtr(row.MetricsSummaryAveragePaceSecondsPerMeter),
			MetricsSummaryAverageSpeedMillimetersPerSecond:          nullDecimalStrPtr(row.MetricsSummaryAverageSpeedMillimetersPerSecond),
			MetricsSummaryCaloriesKcal:                              nullDecimalStrPtr(row.MetricsSummaryCaloriesKcal),
			MetricsSummaryDistanceMillimeters:                       nullDecimalStrPtr(row.MetricsSummaryDistanceMillimeters),
			MetricsSummaryElevationGainMillimeters:                  nullDecimalStrPtr(row.MetricsSummaryElevationGainMillimeters),
			MetricsSummaryHeartRateZoneDurationsLightTimeNs:         nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsLightTimeNS),
			MetricsSummaryHeartRateZoneDurationsModerateTimeNs:      nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsModerateTimeNS),
			MetricsSummaryHeartRateZoneDurationsPeakTimeNs:          nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsPeakTimeNS),
			MetricsSummaryHeartRateZoneDurationsVigorousTimeNs:      nullDecimalStrPtr(row.MetricsSummaryHeartRateZoneDurationsVigorousTimeNS),
			MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute:   nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute),
			MetricsSummaryMobilityMetricsAvgGroundContactDba245136:  nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgGroundContactDba245136),
			MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters: nullInt64StrPtr(row.MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters),
			MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab: nullInt64StrPtr(row.MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab),
			MetricsSummaryMobilityMetricsAvgVerticalRatio:           nullDecimalStrPtr(row.MetricsSummaryMobilityMetricsAvgVerticalRatio),
			MetricsSummaryRunVo2Max:                                 nullDecimalStrPtr(row.MetricsSummaryRunVo2Max),
			MetricsSummarySteps:                                     nullInt64StrPtr(row.MetricsSummarySteps),
			MetricsSummaryTotalSwimLengths:                          nullDecimalStrPtr(row.MetricsSummaryTotalSwimLengths),
			SplitType:                                               nullStrPtr(row.SplitType),
			StartTimeNs:                                             nullInt16Ptr(row.StartTimeNS),
			StartTime:                                               nullTimeStrPtr(row.StartTime),
			StartUtcOffsetNs:                                        nullDecimalStrPtr(row.StartUtcOffsetNS),
		}
	}
	return out, nil
}
