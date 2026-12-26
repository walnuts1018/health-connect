package store

import (
	"context"
	"encoding/json"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql/dialect"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
)

func insertGoogleWorkouts(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.Workouts
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseDurationNS(v.ActiveDuration)
	if err != nil {
		return err
	}
	f1, err := parseTimeNS(v.CreateTime)
	if err != nil {
		return err
	}
	f2, err := parseTime(v.CreateTime)
	if err != nil {
		return err
	}
	f3, err := parseInt64(v.ExerciseMetadata.PoolLengthMillimeters)
	if err != nil {
		return err
	}
	f4, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f5, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f6, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f7, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f8, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f9, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	f10, err := parseInt64(v.MetricsSummary.ActiveZoneMinutes)
	if err != nil {
		return err
	}
	f11, err := parseInt64(v.MetricsSummary.AverageHeartRateBeatsPerMinute)
	if err != nil {
		return err
	}
	f12, err := parseDurationNS(v.MetricsSummary.HeartRateZoneDurations.LightTime)
	if err != nil {
		return err
	}
	f13, err := parseDurationNS(v.MetricsSummary.HeartRateZoneDurations.ModerateTime)
	if err != nil {
		return err
	}
	f14, err := parseDurationNS(v.MetricsSummary.HeartRateZoneDurations.PeakTime)
	if err != nil {
		return err
	}
	f15, err := parseDurationNS(v.MetricsSummary.HeartRateZoneDurations.VigorousTime)
	if err != nil {
		return err
	}
	f16, err := parseDurationNS(v.MetricsSummary.MobilityMetrics.AvgGroundContactTimeDuration)
	if err != nil {
		return err
	}
	f17, err := parseInt64(v.MetricsSummary.MobilityMetrics.AvgStrideLengthMillimeters)
	if err != nil {
		return err
	}
	f18, err := parseInt64(v.MetricsSummary.MobilityMetrics.AvgVerticalOscillationMillimeters)
	if err != nil {
		return err
	}
	f19, err := parseInt64(v.MetricsSummary.Steps)
	if err != nil {
		return err
	}
	f20, err := parseTimeNS(v.UpdateTime)
	if err != nil {
		return err
	}
	f21, err := parseTime(v.UpdateTime)
	if err != nil {
		return err
	}
	if _, err := models.HealthWorkouts.Insert(&models.HealthWorkoutSetter{
		RecordID:                                                omit.From(recordID),
		ActiveDurationNS:                                        f0,
		CreateTimeNS:                                            f1,
		CreateTime:                                              f2,
		DisplayName:                                             omitnull.FromPtr(v.DisplayName),
		ExerciseMetadataHasGPS:                                  omitnull.FromPtr(v.ExerciseMetadata.HasGps),
		ExerciseMetadataPoolLengthMillimeters:                   f3,
		ExerciseType:                                            omitnull.FromPtr(v.ExerciseType),
		IntervalCivilEndTimeDateDay:                             omitnull.FromPtr(v.Interval.CivilEndTime.Date.Day),
		IntervalCivilEndTimeDateMonth:                           omitnull.FromPtr(v.Interval.CivilEndTime.Date.Month),
		IntervalCivilEndTimeDateYear:                            omitnull.FromPtr(v.Interval.CivilEndTime.Date.Year),
		IntervalCivilEndTimeTimeHours:                           omitnull.FromPtr(v.Interval.CivilEndTime.Time.Hours),
		IntervalCivilEndTimeTimeMinutes:                         omitnull.FromPtr(v.Interval.CivilEndTime.Time.Minutes),
		IntervalCivilEndTimeTimeNanos:                           omitnull.FromPtr(v.Interval.CivilEndTime.Time.Nanos),
		IntervalCivilEndTimeTimeSeconds:                         omitnull.FromPtr(v.Interval.CivilEndTime.Time.Seconds),
		IntervalCivilStartTimeDateDay:                           omitnull.FromPtr(v.Interval.CivilStartTime.Date.Day),
		IntervalCivilStartTimeDateMonth:                         omitnull.FromPtr(v.Interval.CivilStartTime.Date.Month),
		IntervalCivilStartTimeDateYear:                          omitnull.FromPtr(v.Interval.CivilStartTime.Date.Year),
		IntervalCivilStartTimeTimeHours:                         omitnull.FromPtr(v.Interval.CivilStartTime.Time.Hours),
		IntervalCivilStartTimeTimeMinutes:                       omitnull.FromPtr(v.Interval.CivilStartTime.Time.Minutes),
		IntervalCivilStartTimeTimeNanos:                         omitnull.FromPtr(v.Interval.CivilStartTime.Time.Nanos),
		IntervalCivilStartTimeTimeSeconds:                       omitnull.FromPtr(v.Interval.CivilStartTime.Time.Seconds),
		IntervalEndTimeNS:                                       f4,
		IntervalEndTime:                                         f5,
		IntervalEndUtcOffsetNS:                                  f6,
		IntervalStartTimeNS:                                     f7,
		IntervalStartTime:                                       f8,
		IntervalStartUtcOffsetNS:                                f9,
		MetricsSummaryActiveZoneMinutes:                         f10,
		MetricsSummaryAverageHeartRateBeatsPerMinute:            f11,
		MetricsSummaryAveragePaceSecondsPerMeter:                omitnull.FromPtr(v.MetricsSummary.AveragePaceSecondsPerMeter),
		MetricsSummaryAverageSpeedMillimetersPerSecond:          omitnull.FromPtr(v.MetricsSummary.AverageSpeedMillimetersPerSecond),
		MetricsSummaryCaloriesKcal:                              omitnull.FromPtr(v.MetricsSummary.CaloriesKcal),
		MetricsSummaryDistanceMillimeters:                       omitnull.FromPtr(v.MetricsSummary.DistanceMillimeters),
		MetricsSummaryElevationGainMillimeters:                  omitnull.FromPtr(v.MetricsSummary.ElevationGainMillimeters),
		MetricsSummaryHeartRateZoneDurationsLightTimeNS:         f12,
		MetricsSummaryHeartRateZoneDurationsModerateTimeNS:      f13,
		MetricsSummaryHeartRateZoneDurationsPeakTimeNS:          f14,
		MetricsSummaryHeartRateZoneDurationsVigorousTimeNS:      f15,
		MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute:   omitnull.FromPtr(v.MetricsSummary.MobilityMetrics.AvgCadenceStepsPerMinute),
		MetricsSummaryMobilityMetricsAvgGroundContactDba245136:  f16,
		MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters: f17,
		MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab: f18,
		MetricsSummaryMobilityMetricsAvgVerticalRatio:           omitnull.FromPtr(v.MetricsSummary.MobilityMetrics.AvgVerticalRatio),
		MetricsSummaryRunVo2Max:                                 omitnull.FromPtr(v.MetricsSummary.RunVo2Max),
		MetricsSummarySteps:                                     f19,
		MetricsSummaryTotalSwimLengths:                          omitnull.FromPtr(v.MetricsSummary.TotalSwimLengths),
		Notes:                                                   omitnull.FromPtr(v.Notes),
		UpdateTimeNS:                                            f20,
		UpdateTime:                                              f21,
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.ExerciseEvents {
			f0, err := parseTimeNS(e0.EventTime)
			if err != nil {
				return err
			}
			f1, err := parseTime(e0.EventTime)
			if err != nil {
				return err
			}
			f2, err := parseDurationNS(e0.EventUtcOffset)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthWorkoutsExerciseEventSetter{
				RecordID:          omit.From(recordID),
				Ord0:              omit.From(int64(i0)),
				EventTimeNS:       f0,
				EventTime:         f1,
				EventUtcOffsetNS:  f2,
				ExerciseEventType: omitnull.FromPtr(e0.ExerciseEventType),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthWorkoutsExerciseEvents.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.SplitSummaries {
			f0, err := parseDurationNS(e0.ActiveDuration)
			if err != nil {
				return err
			}
			f1, err := parseTimeNS(e0.EndTime)
			if err != nil {
				return err
			}
			f2, err := parseTime(e0.EndTime)
			if err != nil {
				return err
			}
			f3, err := parseDurationNS(e0.EndUtcOffset)
			if err != nil {
				return err
			}
			f4, err := parseInt64(e0.MetricsSummary.ActiveZoneMinutes)
			if err != nil {
				return err
			}
			f5, err := parseInt64(e0.MetricsSummary.AverageHeartRateBeatsPerMinute)
			if err != nil {
				return err
			}
			f6, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.LightTime)
			if err != nil {
				return err
			}
			f7, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.ModerateTime)
			if err != nil {
				return err
			}
			f8, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.PeakTime)
			if err != nil {
				return err
			}
			f9, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.VigorousTime)
			if err != nil {
				return err
			}
			f10, err := parseDurationNS(e0.MetricsSummary.MobilityMetrics.AvgGroundContactTimeDuration)
			if err != nil {
				return err
			}
			f11, err := parseInt64(e0.MetricsSummary.MobilityMetrics.AvgStrideLengthMillimeters)
			if err != nil {
				return err
			}
			f12, err := parseInt64(e0.MetricsSummary.MobilityMetrics.AvgVerticalOscillationMillimeters)
			if err != nil {
				return err
			}
			f13, err := parseInt64(e0.MetricsSummary.Steps)
			if err != nil {
				return err
			}
			f14, err := parseTimeNS(e0.StartTime)
			if err != nil {
				return err
			}
			f15, err := parseTime(e0.StartTime)
			if err != nil {
				return err
			}
			f16, err := parseDurationNS(e0.StartUtcOffset)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthWorkoutsSplitSummarySetter{
				RecordID:                        omit.From(recordID),
				Ord0:                            omit.From(int64(i0)),
				ActiveDurationNS:                f0,
				EndTimeNS:                       f1,
				EndTime:                         f2,
				EndUtcOffsetNS:                  f3,
				MetricsSummaryActiveZoneMinutes: f4,
				MetricsSummaryAverageHeartRateBeatsPerMinute:            f5,
				MetricsSummaryAveragePaceSecondsPerMeter:                omitnull.FromPtr(e0.MetricsSummary.AveragePaceSecondsPerMeter),
				MetricsSummaryAverageSpeedMillimetersPerSecond:          omitnull.FromPtr(e0.MetricsSummary.AverageSpeedMillimetersPerSecond),
				MetricsSummaryCaloriesKcal:                              omitnull.FromPtr(e0.MetricsSummary.CaloriesKcal),
				MetricsSummaryDistanceMillimeters:                       omitnull.FromPtr(e0.MetricsSummary.DistanceMillimeters),
				MetricsSummaryElevationGainMillimeters:                  omitnull.FromPtr(e0.MetricsSummary.ElevationGainMillimeters),
				MetricsSummaryHeartRateZoneDurationsLightTimeNS:         f6,
				MetricsSummaryHeartRateZoneDurationsModerateTimeNS:      f7,
				MetricsSummaryHeartRateZoneDurationsPeakTimeNS:          f8,
				MetricsSummaryHeartRateZoneDurationsVigorousTimeNS:      f9,
				MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute:   omitnull.FromPtr(e0.MetricsSummary.MobilityMetrics.AvgCadenceStepsPerMinute),
				MetricsSummaryMobilityMetricsAvgGroundContactDba245136:  f10,
				MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters: f11,
				MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab: f12,
				MetricsSummaryMobilityMetricsAvgVerticalRatio:           omitnull.FromPtr(e0.MetricsSummary.MobilityMetrics.AvgVerticalRatio),
				MetricsSummaryRunVo2Max:                                 omitnull.FromPtr(e0.MetricsSummary.RunVo2Max),
				MetricsSummarySteps:                                     f13,
				MetricsSummaryTotalSwimLengths:                          omitnull.FromPtr(e0.MetricsSummary.TotalSwimLengths),
				SplitType:                                               omitnull.FromPtr(e0.SplitType),
				StartTimeNS:                                             f14,
				StartTime:                                               f15,
				StartUtcOffsetNS:                                        f16,
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthWorkoutsSplitSummaries.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Splits {
			f0, err := parseDurationNS(e0.ActiveDuration)
			if err != nil {
				return err
			}
			f1, err := parseTimeNS(e0.EndTime)
			if err != nil {
				return err
			}
			f2, err := parseTime(e0.EndTime)
			if err != nil {
				return err
			}
			f3, err := parseDurationNS(e0.EndUtcOffset)
			if err != nil {
				return err
			}
			f4, err := parseInt64(e0.MetricsSummary.ActiveZoneMinutes)
			if err != nil {
				return err
			}
			f5, err := parseInt64(e0.MetricsSummary.AverageHeartRateBeatsPerMinute)
			if err != nil {
				return err
			}
			f6, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.LightTime)
			if err != nil {
				return err
			}
			f7, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.ModerateTime)
			if err != nil {
				return err
			}
			f8, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.PeakTime)
			if err != nil {
				return err
			}
			f9, err := parseDurationNS(e0.MetricsSummary.HeartRateZoneDurations.VigorousTime)
			if err != nil {
				return err
			}
			f10, err := parseDurationNS(e0.MetricsSummary.MobilityMetrics.AvgGroundContactTimeDuration)
			if err != nil {
				return err
			}
			f11, err := parseInt64(e0.MetricsSummary.MobilityMetrics.AvgStrideLengthMillimeters)
			if err != nil {
				return err
			}
			f12, err := parseInt64(e0.MetricsSummary.MobilityMetrics.AvgVerticalOscillationMillimeters)
			if err != nil {
				return err
			}
			f13, err := parseInt64(e0.MetricsSummary.Steps)
			if err != nil {
				return err
			}
			f14, err := parseTimeNS(e0.StartTime)
			if err != nil {
				return err
			}
			f15, err := parseTime(e0.StartTime)
			if err != nil {
				return err
			}
			f16, err := parseDurationNS(e0.StartUtcOffset)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthWorkoutsSplitSetter{
				RecordID:                        omit.From(recordID),
				Ord0:                            omit.From(int64(i0)),
				ActiveDurationNS:                f0,
				EndTimeNS:                       f1,
				EndTime:                         f2,
				EndUtcOffsetNS:                  f3,
				MetricsSummaryActiveZoneMinutes: f4,
				MetricsSummaryAverageHeartRateBeatsPerMinute:            f5,
				MetricsSummaryAveragePaceSecondsPerMeter:                omitnull.FromPtr(e0.MetricsSummary.AveragePaceSecondsPerMeter),
				MetricsSummaryAverageSpeedMillimetersPerSecond:          omitnull.FromPtr(e0.MetricsSummary.AverageSpeedMillimetersPerSecond),
				MetricsSummaryCaloriesKcal:                              omitnull.FromPtr(e0.MetricsSummary.CaloriesKcal),
				MetricsSummaryDistanceMillimeters:                       omitnull.FromPtr(e0.MetricsSummary.DistanceMillimeters),
				MetricsSummaryElevationGainMillimeters:                  omitnull.FromPtr(e0.MetricsSummary.ElevationGainMillimeters),
				MetricsSummaryHeartRateZoneDurationsLightTimeNS:         f6,
				MetricsSummaryHeartRateZoneDurationsModerateTimeNS:      f7,
				MetricsSummaryHeartRateZoneDurationsPeakTimeNS:          f8,
				MetricsSummaryHeartRateZoneDurationsVigorousTimeNS:      f9,
				MetricsSummaryMobilityMetricsAvgCadenceStepsPerMinute:   omitnull.FromPtr(e0.MetricsSummary.MobilityMetrics.AvgCadenceStepsPerMinute),
				MetricsSummaryMobilityMetricsAvgGroundContactDba245136:  f10,
				MetricsSummaryMobilityMetricsAvgStrideLengthMillimeters: f11,
				MetricsSummaryMobilityMetricsAvgVerticalOscill3a66ee1ab: f12,
				MetricsSummaryMobilityMetricsAvgVerticalRatio:           omitnull.FromPtr(e0.MetricsSummary.MobilityMetrics.AvgVerticalRatio),
				MetricsSummaryRunVo2Max:                                 omitnull.FromPtr(e0.MetricsSummary.RunVo2Max),
				MetricsSummarySteps:                                     f13,
				MetricsSummaryTotalSwimLengths:                          omitnull.FromPtr(e0.MetricsSummary.TotalSwimLengths),
				SplitType:                                               omitnull.FromPtr(e0.SplitType),
				StartTimeNS:                                             f14,
				StartTime:                                               f15,
				StartUtcOffsetNS:                                        f16,
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthWorkoutsSplits.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}
