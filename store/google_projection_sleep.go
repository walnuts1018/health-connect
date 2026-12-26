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

func insertGoogleDailyOxygenSaturation(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DailyOxygenSaturation
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthDailyOxygenSaturations.Insert(&models.HealthDailyOxygenSaturationSetter{
		RecordID:                    omit.From(recordID),
		AveragePercentage:           omitnull.FromPtr(v.AveragePercentage),
		DateDay:                     omitnull.FromPtr(v.Date.Day),
		DateMonth:                   omitnull.FromPtr(v.Date.Month),
		DateYear:                    omitnull.FromPtr(v.Date.Year),
		LowerBoundPercentage:        omitnull.FromPtr(v.LowerBoundPercentage),
		StandardDeviationPercentage: omitnull.FromPtr(v.StandardDeviationPercentage),
		UpperBoundPercentage:        omitnull.FromPtr(v.UpperBoundPercentage),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleDailyRespiratoryRates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DailyRespiratoryRates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthDailyRespiratoryRates.Insert(&models.HealthDailyRespiratoryRateSetter{
		RecordID:         omit.From(recordID),
		BreathsPerMinute: omitnull.FromPtr(v.BreathsPerMinute),
		DateDay:          omitnull.FromPtr(v.Date.Day),
		DateMonth:        omitnull.FromPtr(v.Date.Month),
		DateYear:         omitnull.FromPtr(v.Date.Year),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleDailySleepTemperatures(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DailySleepTemperatures
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthDailySleepTemperatures.Insert(&models.HealthDailySleepTemperatureSetter{
		RecordID:                        omit.From(recordID),
		BaselineTemperatureCelsius:      omitnull.FromPtr(v.BaselineTemperatureCelsius),
		DateDay:                         omitnull.FromPtr(v.Date.Day),
		DateMonth:                       omitnull.FromPtr(v.Date.Month),
		DateYear:                        omitnull.FromPtr(v.Date.Year),
		NightlyTemperatureCelsius:       omitnull.FromPtr(v.NightlyTemperatureCelsius),
		RelativeNightlyStddev30dCelsius: omitnull.FromPtr(v.RelativeNightlyStddev30dCelsius),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleOxygenSaturationMeasurements(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.OxygenSaturationMeasurements
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.SampleTime.UtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthOxygenSaturationMeasurements.Insert(&models.HealthOxygenSaturationMeasurementSetter{
		RecordID:                       omit.From(recordID),
		Percentage:                     omitnull.FromPtr(v.Percentage),
		SampleTimeCivilTimeDateDay:     omitnull.FromPtr(v.SampleTime.CivilTime.Date.Day),
		SampleTimeCivilTimeDateMonth:   omitnull.FromPtr(v.SampleTime.CivilTime.Date.Month),
		SampleTimeCivilTimeDateYear:    omitnull.FromPtr(v.SampleTime.CivilTime.Date.Year),
		SampleTimeCivilTimeTimeHours:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Hours),
		SampleTimeCivilTimeTimeMinutes: omitnull.FromPtr(v.SampleTime.CivilTime.Time.Minutes),
		SampleTimeCivilTimeTimeNanos:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Nanos),
		SampleTimeCivilTimeTimeSeconds: omitnull.FromPtr(v.SampleTime.CivilTime.Time.Seconds),
		SampleTimePhysicalTimeNS:       f0,
		SampleTimePhysicalTime:         f1,
		SampleTimeUtcOffsetNS:          f2,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleSleepRespiratoryRateSummaries(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.SleepRespiratoryRateSummaries
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.SampleTime.UtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthSleepRespiratoryRateSummaries.Insert(&models.HealthSleepRespiratoryRateSummarySetter{
		RecordID:                         omit.From(recordID),
		DeepSleepStatsBreathsPerMinute:   omitnull.FromPtr(v.DeepSleepStats.BreathsPerMinute),
		DeepSleepStatsSignalToNoise:      omitnull.FromPtr(v.DeepSleepStats.SignalToNoise),
		DeepSleepStatsStandardDeviation:  omitnull.FromPtr(v.DeepSleepStats.StandardDeviation),
		FullSleepStatsBreathsPerMinute:   omitnull.FromPtr(v.FullSleepStats.BreathsPerMinute),
		FullSleepStatsSignalToNoise:      omitnull.FromPtr(v.FullSleepStats.SignalToNoise),
		FullSleepStatsStandardDeviation:  omitnull.FromPtr(v.FullSleepStats.StandardDeviation),
		LightSleepStatsBreathsPerMinute:  omitnull.FromPtr(v.LightSleepStats.BreathsPerMinute),
		LightSleepStatsSignalToNoise:     omitnull.FromPtr(v.LightSleepStats.SignalToNoise),
		LightSleepStatsStandardDeviation: omitnull.FromPtr(v.LightSleepStats.StandardDeviation),
		RemSleepStatsBreathsPerMinute:    omitnull.FromPtr(v.RemSleepStats.BreathsPerMinute),
		RemSleepStatsSignalToNoise:       omitnull.FromPtr(v.RemSleepStats.SignalToNoise),
		RemSleepStatsStandardDeviation:   omitnull.FromPtr(v.RemSleepStats.StandardDeviation),
		SampleTimeCivilTimeDateDay:       omitnull.FromPtr(v.SampleTime.CivilTime.Date.Day),
		SampleTimeCivilTimeDateMonth:     omitnull.FromPtr(v.SampleTime.CivilTime.Date.Month),
		SampleTimeCivilTimeDateYear:      omitnull.FromPtr(v.SampleTime.CivilTime.Date.Year),
		SampleTimeCivilTimeTimeHours:     omitnull.FromPtr(v.SampleTime.CivilTime.Time.Hours),
		SampleTimeCivilTimeTimeMinutes:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Minutes),
		SampleTimeCivilTimeTimeNanos:     omitnull.FromPtr(v.SampleTime.CivilTime.Time.Nanos),
		SampleTimeCivilTimeTimeSeconds:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Seconds),
		SampleTimePhysicalTimeNS:         f0,
		SampleTimePhysicalTime:           f1,
		SampleTimeUtcOffsetNS:            f2,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleSleepSessions(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.SleepSessions
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.CreateTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.CreateTime)
	if err != nil {
		return err
	}
	f2, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f3, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f4, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f5, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f6, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f7, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	f8, err := parseInt64(v.Summary.MinutesAfterWakeUp)
	if err != nil {
		return err
	}
	f9, err := parseInt64(v.Summary.MinutesAsleep)
	if err != nil {
		return err
	}
	f10, err := parseInt64(v.Summary.MinutesAwake)
	if err != nil {
		return err
	}
	f11, err := parseInt64(v.Summary.MinutesInSleepPeriod)
	if err != nil {
		return err
	}
	f12, err := parseInt64(v.Summary.MinutesToFallAsleep)
	if err != nil {
		return err
	}
	f13, err := parseTimeNS(v.UpdateTime)
	if err != nil {
		return err
	}
	f14, err := parseTime(v.UpdateTime)
	if err != nil {
		return err
	}
	if _, err := models.HealthSleepSessions.Insert(&models.HealthSleepSessionSetter{
		RecordID:                          omit.From(recordID),
		CreateTimeNS:                      f0,
		CreateTime:                        f1,
		IntervalCivilEndTimeDateDay:       omitnull.FromPtr(v.Interval.CivilEndTime.Date.Day),
		IntervalCivilEndTimeDateMonth:     omitnull.FromPtr(v.Interval.CivilEndTime.Date.Month),
		IntervalCivilEndTimeDateYear:      omitnull.FromPtr(v.Interval.CivilEndTime.Date.Year),
		IntervalCivilEndTimeTimeHours:     omitnull.FromPtr(v.Interval.CivilEndTime.Time.Hours),
		IntervalCivilEndTimeTimeMinutes:   omitnull.FromPtr(v.Interval.CivilEndTime.Time.Minutes),
		IntervalCivilEndTimeTimeNanos:     omitnull.FromPtr(v.Interval.CivilEndTime.Time.Nanos),
		IntervalCivilEndTimeTimeSeconds:   omitnull.FromPtr(v.Interval.CivilEndTime.Time.Seconds),
		IntervalCivilStartTimeDateDay:     omitnull.FromPtr(v.Interval.CivilStartTime.Date.Day),
		IntervalCivilStartTimeDateMonth:   omitnull.FromPtr(v.Interval.CivilStartTime.Date.Month),
		IntervalCivilStartTimeDateYear:    omitnull.FromPtr(v.Interval.CivilStartTime.Date.Year),
		IntervalCivilStartTimeTimeHours:   omitnull.FromPtr(v.Interval.CivilStartTime.Time.Hours),
		IntervalCivilStartTimeTimeMinutes: omitnull.FromPtr(v.Interval.CivilStartTime.Time.Minutes),
		IntervalCivilStartTimeTimeNanos:   omitnull.FromPtr(v.Interval.CivilStartTime.Time.Nanos),
		IntervalCivilStartTimeTimeSeconds: omitnull.FromPtr(v.Interval.CivilStartTime.Time.Seconds),
		IntervalEndTimeNS:                 f2,
		IntervalEndTime:                   f3,
		IntervalEndUtcOffsetNS:            f4,
		IntervalStartTimeNS:               f5,
		IntervalStartTime:                 f6,
		IntervalStartUtcOffsetNS:          f7,
		MetadataExternalID:                omitnull.FromPtr(v.Metadata.ExternalId),
		MetadataMainSleep:                 omitnull.FromPtr(v.Metadata.MainSleep),
		MetadataManuallyEdited:            omitnull.FromPtr(v.Metadata.ManuallyEdited),
		MetadataNap:                       omitnull.FromPtr(v.Metadata.Nap),
		MetadataProcessed:                 omitnull.FromPtr(v.Metadata.Processed),
		MetadataStagesStatus:              omitnull.FromPtr(v.Metadata.StagesStatus),
		SummaryMinutesAfterWakeUp:         f8,
		SummaryMinutesAsleep:              f9,
		SummaryMinutesAwake:               f10,
		SummaryMinutesInSleepPeriod:       f11,
		SummaryMinutesToFallAsleep:        f12,
		Type:                              omitnull.FromPtr(v.Type),
		UpdateTimeNS:                      f13,
		UpdateTime:                        f14,
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.OutOfBedSegments {
			f0, err := parseTimeNS(e0.EndTime)
			if err != nil {
				return err
			}
			f1, err := parseTime(e0.EndTime)
			if err != nil {
				return err
			}
			f2, err := parseDurationNS(e0.EndUtcOffset)
			if err != nil {
				return err
			}
			f3, err := parseTimeNS(e0.StartTime)
			if err != nil {
				return err
			}
			f4, err := parseTime(e0.StartTime)
			if err != nil {
				return err
			}
			f5, err := parseDurationNS(e0.StartUtcOffset)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthSleepSessionsOutOfBedSegmentSetter{
				RecordID:         omit.From(recordID),
				Ord0:             omit.From(int64(i0)),
				EndTimeNS:        f0,
				EndTime:          f1,
				EndUtcOffsetNS:   f2,
				StartTimeNS:      f3,
				StartTime:        f4,
				StartUtcOffsetNS: f5,
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthSleepSessionsOutOfBedSegments.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.ShortAwakenings {
			f0, err := parseTimeNS(e0.CreateTime)
			if err != nil {
				return err
			}
			f1, err := parseTime(e0.CreateTime)
			if err != nil {
				return err
			}
			f2, err := parseTimeNS(e0.EndTime)
			if err != nil {
				return err
			}
			f3, err := parseTime(e0.EndTime)
			if err != nil {
				return err
			}
			f4, err := parseDurationNS(e0.EndUtcOffset)
			if err != nil {
				return err
			}
			f5, err := parseTimeNS(e0.StartTime)
			if err != nil {
				return err
			}
			f6, err := parseTime(e0.StartTime)
			if err != nil {
				return err
			}
			f7, err := parseDurationNS(e0.StartUtcOffset)
			if err != nil {
				return err
			}
			f8, err := parseTimeNS(e0.UpdateTime)
			if err != nil {
				return err
			}
			f9, err := parseTime(e0.UpdateTime)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthSleepSessionsShortAwakeningSetter{
				RecordID:         omit.From(recordID),
				Ord0:             omit.From(int64(i0)),
				CreateTimeNS:     f0,
				CreateTime:       f1,
				EndTimeNS:        f2,
				EndTime:          f3,
				EndUtcOffsetNS:   f4,
				StartTimeNS:      f5,
				StartTime:        f6,
				StartUtcOffsetNS: f7,
				Type:             omitnull.FromPtr(e0.Type),
				UpdateTimeNS:     f8,
				UpdateTime:       f9,
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthSleepSessionsShortAwakenings.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Stages {
			f0, err := parseTimeNS(e0.CreateTime)
			if err != nil {
				return err
			}
			f1, err := parseTime(e0.CreateTime)
			if err != nil {
				return err
			}
			f2, err := parseTimeNS(e0.EndTime)
			if err != nil {
				return err
			}
			f3, err := parseTime(e0.EndTime)
			if err != nil {
				return err
			}
			f4, err := parseDurationNS(e0.EndUtcOffset)
			if err != nil {
				return err
			}
			f5, err := parseTimeNS(e0.StartTime)
			if err != nil {
				return err
			}
			f6, err := parseTime(e0.StartTime)
			if err != nil {
				return err
			}
			f7, err := parseDurationNS(e0.StartUtcOffset)
			if err != nil {
				return err
			}
			f8, err := parseTimeNS(e0.UpdateTime)
			if err != nil {
				return err
			}
			f9, err := parseTime(e0.UpdateTime)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthSleepSessionsStageSetter{
				RecordID:         omit.From(recordID),
				Ord0:             omit.From(int64(i0)),
				CreateTimeNS:     f0,
				CreateTime:       f1,
				EndTimeNS:        f2,
				EndTime:          f3,
				EndUtcOffsetNS:   f4,
				StartTimeNS:      f5,
				StartTime:        f6,
				StartUtcOffsetNS: f7,
				Type:             omitnull.FromPtr(e0.Type),
				UpdateTimeNS:     f8,
				UpdateTime:       f9,
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthSleepSessionsStages.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Summary.StagesSummary {
			f0, err := parseInt64(e0.Count)
			if err != nil {
				return err
			}
			f1, err := parseInt64(e0.Minutes)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthSleepSessionsSummaryStagesSummarySetter{
				RecordID: omit.From(recordID),
				Ord0:     omit.From(int64(i0)),
				Count:    f0,
				Minutes:  f1,
				Type:     omitnull.FromPtr(e0.Type),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthSleepSessionsSummaryStagesSummaries.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleSkinTemperatureSamples(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.SkinTemperatureSamples
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.SampleTime.UtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthSkinTemperatureSamples.Insert(&models.HealthSkinTemperatureSampleSetter{
		RecordID:                       omit.From(recordID),
		SampleTimeCivilTimeDateDay:     omitnull.FromPtr(v.SampleTime.CivilTime.Date.Day),
		SampleTimeCivilTimeDateMonth:   omitnull.FromPtr(v.SampleTime.CivilTime.Date.Month),
		SampleTimeCivilTimeDateYear:    omitnull.FromPtr(v.SampleTime.CivilTime.Date.Year),
		SampleTimeCivilTimeTimeHours:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Hours),
		SampleTimeCivilTimeTimeMinutes: omitnull.FromPtr(v.SampleTime.CivilTime.Time.Minutes),
		SampleTimeCivilTimeTimeNanos:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Nanos),
		SampleTimeCivilTimeTimeSeconds: omitnull.FromPtr(v.SampleTime.CivilTime.Time.Seconds),
		SampleTimePhysicalTimeNS:       f0,
		SampleTimePhysicalTime:         f1,
		SampleTimeUtcOffsetNS:          f2,
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.SensorData {
			batch = append(batch, &models.HealthSkinTemperatureSamplesSensorDatumSetter{
				RecordID:                    omit.From(recordID),
				Ord0:                        omit.From(int64(i0)),
				MetadataMeasurementLocation: omitnull.FromPtr(e0.Metadata.MeasurementLocation),
				MetadataMeasurementState:    omitnull.FromPtr(e0.Metadata.MeasurementState),
				MetadataSensorType:          omitnull.FromPtr(e0.Metadata.SensorType),
				TemperatureCelsius:          omitnull.FromPtr(e0.TemperatureCelsius),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthSkinTemperatureSamplesSensorData.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}
