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

func insertGoogleActiveEnergyExpenditures(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ActiveEnergyExpenditures
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f3, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f4, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthActiveEnergyExpenditures.Insert(&models.HealthActiveEnergyExpenditureSetter{
		RecordID:                          omit.From(recordID),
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
		IntervalEndTimeNS:                 f0,
		IntervalEndTime:                   f1,
		IntervalEndUtcOffsetNS:            f2,
		IntervalStartTimeNS:               f3,
		IntervalStartTime:                 f4,
		IntervalStartUtcOffsetNS:          f5,
		Kcal:                              omitnull.FromPtr(v.Kcal),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleActiveEnergyExpendituresAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ActiveEnergyExpendituresAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthActiveEnergyExpendituresAggregates.Insert(&models.HealthActiveEnergyExpendituresAggregateSetter{
		RecordID: omit.From(recordID),
		KcalSum:  omitnull.FromPtr(v.KcalSum),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleActiveMinutes(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ActiveMinutes
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f3, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f4, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthActiveMinutes.Insert(&models.HealthActiveMinuteSetter{
		RecordID:                          omit.From(recordID),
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
		IntervalEndTimeNS:                 f0,
		IntervalEndTime:                   f1,
		IntervalEndUtcOffsetNS:            f2,
		IntervalStartTimeNS:               f3,
		IntervalStartTime:                 f4,
		IntervalStartUtcOffsetNS:          f5,
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.ActiveMinutesByActivityLevel {
			f0, err := parseInt64(e0.ActiveMinutes)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthActiveMinutesActiveMinutesByActivityLevelSetter{
				RecordID:      omit.From(recordID),
				Ord0:          omit.From(int64(i0)),
				ActiveMinutes: f0,
				ActivityLevel: omitnull.FromPtr(e0.ActivityLevel),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthActiveMinutesActiveMinutesByActivityLevels.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleActiveMinutesAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ActiveMinutesAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthActiveMinutesAggregates.Insert(&models.HealthActiveMinutesAggregateSetter{
		RecordID: omit.From(recordID),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.ActiveMinutesRollupByActivityLevel {
			f0, err := parseInt64(e0.ActiveMinutesSum)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthActiveMinutesAggregatesActiveMinutesRollupByA34050C1C6Setter{
				RecordID:         omit.From(recordID),
				Ord0:             omit.From(int64(i0)),
				ActiveMinutesSum: f0,
				ActivityLevel:    omitnull.FromPtr(e0.ActivityLevel),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthActiveMinutesAggregatesActiveMinutesRollupByA34050C1C6S.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleActiveZoneMinutes(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ActiveZoneMinutes
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.ActiveZoneMinutes)
	if err != nil {
		return err
	}
	f1, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f3, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f4, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f6, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthActiveZoneMinutes.Insert(&models.HealthActiveZoneMinuteSetter{
		RecordID:                          omit.From(recordID),
		ActiveZoneMinutes:                 f0,
		HeartRateZone:                     omitnull.FromPtr(v.HeartRateZone),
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
		IntervalEndTimeNS:                 f1,
		IntervalEndTime:                   f2,
		IntervalEndUtcOffsetNS:            f3,
		IntervalStartTimeNS:               f4,
		IntervalStartTime:                 f5,
		IntervalStartUtcOffsetNS:          f6,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleActiveZoneMinutesAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ActiveZoneMinutesAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.SumInCardioHeartZone)
	if err != nil {
		return err
	}
	f1, err := parseInt64(v.SumInFatBurnHeartZone)
	if err != nil {
		return err
	}
	f2, err := parseInt64(v.SumInPeakHeartZone)
	if err != nil {
		return err
	}
	if _, err := models.HealthActiveZoneMinutesAggregates.Insert(&models.HealthActiveZoneMinutesAggregateSetter{
		RecordID:              omit.From(recordID),
		SumInCardioHeartZone:  f0,
		SumInFatBurnHeartZone: f1,
		SumInPeakHeartZone:    f2,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleActivityLevels(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ActivityLevels
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f3, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f4, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthActivityLevels.Insert(&models.HealthActivityLevelSetter{
		RecordID:                          omit.From(recordID),
		ActivityLevelType:                 omitnull.FromPtr(v.ActivityLevelType),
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
		IntervalEndTimeNS:                 f0,
		IntervalEndTime:                   f1,
		IntervalEndUtcOffsetNS:            f2,
		IntervalStartTimeNS:               f3,
		IntervalStartTime:                 f4,
		IntervalStartUtcOffsetNS:          f5,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleElevationChanges(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ElevationChanges
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.GainMillimeters)
	if err != nil {
		return err
	}
	f1, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f3, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f4, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f6, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthElevationChanges.Insert(&models.HealthElevationChangeSetter{
		RecordID:                          omit.From(recordID),
		GainMillimeters:                   f0,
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
		IntervalEndTimeNS:                 f1,
		IntervalEndTime:                   f2,
		IntervalEndUtcOffsetNS:            f3,
		IntervalStartTimeNS:               f4,
		IntervalStartTime:                 f5,
		IntervalStartUtcOffsetNS:          f6,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleElevationChangesAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.ElevationChangesAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.GainMillimetersSum)
	if err != nil {
		return err
	}
	if _, err := models.HealthElevationChangesAggregates.Insert(&models.HealthElevationChangesAggregateSetter{
		RecordID:           omit.From(recordID),
		GainMillimetersSum: f0,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleDailyVo2Max(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DailyVo2Max
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthDailyVo2Maxes.Insert(&models.HealthDailyVo2MaxSetter{
		RecordID:           omit.From(recordID),
		CardioFitnessLevel: omitnull.FromPtr(v.CardioFitnessLevel),
		DateDay:            omitnull.FromPtr(v.Date.Day),
		DateMonth:          omitnull.FromPtr(v.Date.Month),
		DateYear:           omitnull.FromPtr(v.Date.Year),
		Estimated:          omitnull.FromPtr(v.Estimated),
		Vo2Max:             omitnull.FromPtr(v.Vo2Max),
		Vo2MaxCovariance:   omitnull.FromPtr(v.Vo2MaxCovariance),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleDistances(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.Distances
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f3, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f4, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	f6, err := div1000Number(v.Millimeters)
	if err != nil {
		return err
	}
	if _, err := models.HealthDistances.Insert(&models.HealthDistanceSetter{
		RecordID:                          omit.From(recordID),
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
		IntervalEndTimeNS:                 f0,
		IntervalEndTime:                   f1,
		IntervalEndUtcOffsetNS:            f2,
		IntervalStartTimeNS:               f3,
		IntervalStartTime:                 f4,
		IntervalStartUtcOffsetNS:          f5,
		Meters:                            f6,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleDistancesAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DistancesAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.MillimetersSum)
	if err != nil {
		return err
	}
	if _, err := models.HealthDistancesAggregates.Insert(&models.HealthDistancesAggregateSetter{
		RecordID:       omit.From(recordID),
		MillimetersSum: f0,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleFloorsClimbed(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.FloorsClimbed
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.Count)
	if err != nil {
		return err
	}
	f1, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f3, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f4, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f6, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthFloorsClimbeds.Insert(&models.HealthFloorsClimbedSetter{
		RecordID:                          omit.From(recordID),
		Count:                             f0,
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
		IntervalEndTimeNS:                 f1,
		IntervalEndTime:                   f2,
		IntervalEndUtcOffsetNS:            f3,
		IntervalStartTimeNS:               f4,
		IntervalStartTime:                 f5,
		IntervalStartUtcOffsetNS:          f6,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleFloorsClimbedAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.FloorsClimbedAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.CountSum)
	if err != nil {
		return err
	}
	if _, err := models.HealthFloorsClimbedAggregates.Insert(&models.HealthFloorsClimbedAggregateSetter{
		RecordID: omit.From(recordID),
		CountSum: f0,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleRunningVo2Max(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.RunningVo2Max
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
	if _, err := models.HealthRunningVo2Maxes.Insert(&models.HealthRunningVo2MaxSetter{
		RecordID:                       omit.From(recordID),
		RunVo2Max:                      omitnull.FromPtr(v.RunVo2Max),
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

func insertGoogleRunningVo2MaxAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.RunningVo2MaxAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthRunningVo2MaxAggregates.Insert(&models.HealthRunningVo2MaxAggregateSetter{
		RecordID: omit.From(recordID),
		RateAvg:  omitnull.FromPtr(v.RateAvg),
		RateMax:  omitnull.FromPtr(v.RateMax),
		RateMin:  omitnull.FromPtr(v.RateMin),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleSedentaryPeriods(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.SedentaryPeriods
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f3, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f4, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthSedentaryPeriods.Insert(&models.HealthSedentaryPeriodSetter{
		RecordID:                          omit.From(recordID),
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
		IntervalEndTimeNS:                 f0,
		IntervalEndTime:                   f1,
		IntervalEndUtcOffsetNS:            f2,
		IntervalStartTimeNS:               f3,
		IntervalStartTime:                 f4,
		IntervalStartUtcOffsetNS:          f5,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleSedentaryPeriodsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.SedentaryPeriodsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseDurationNS(v.DurationSum)
	if err != nil {
		return err
	}
	if _, err := models.HealthSedentaryPeriodsAggregates.Insert(&models.HealthSedentaryPeriodsAggregateSetter{
		RecordID:      omit.From(recordID),
		DurationSumNS: f0,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleStepCounts(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.StepCounts
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.Count)
	if err != nil {
		return err
	}
	f1, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f3, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f4, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f6, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthStepCounts.Insert(&models.HealthStepCountSetter{
		RecordID:                          omit.From(recordID),
		Count:                             f0,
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
		IntervalEndTimeNS:                 f1,
		IntervalEndTime:                   f2,
		IntervalEndUtcOffsetNS:            f3,
		IntervalStartTimeNS:               f4,
		IntervalStartTime:                 f5,
		IntervalStartUtcOffsetNS:          f6,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleStepCountsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.StepCountsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.CountSum)
	if err != nil {
		return err
	}
	if _, err := models.HealthStepCountsAggregates.Insert(&models.HealthStepCountsAggregateSetter{
		RecordID: omit.From(recordID),
		CountSum: f0,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleSwimLengths(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.SwimLengths
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.Interval.EndTime)
	if err != nil {
		return err
	}
	f2, err := parseDurationNS(v.Interval.EndUtcOffset)
	if err != nil {
		return err
	}
	f3, err := parseTimeNS(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f4, err := parseTime(v.Interval.StartTime)
	if err != nil {
		return err
	}
	f5, err := parseDurationNS(v.Interval.StartUtcOffset)
	if err != nil {
		return err
	}
	f6, err := parseInt64(v.StrokeCount)
	if err != nil {
		return err
	}
	if _, err := models.HealthSwimLengths.Insert(&models.HealthSwimLengthSetter{
		RecordID:                          omit.From(recordID),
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
		IntervalEndTimeNS:                 f0,
		IntervalEndTime:                   f1,
		IntervalEndUtcOffsetNS:            f2,
		IntervalStartTimeNS:               f3,
		IntervalStartTime:                 f4,
		IntervalStartUtcOffsetNS:          f5,
		StrokeCount:                       f6,
		SwimStrokeType:                    omitnull.FromPtr(v.SwimStrokeType),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleSwimLengthsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.SwimLengthsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.StrokeCountSum)
	if err != nil {
		return err
	}
	if _, err := models.HealthSwimLengthsAggregates.Insert(&models.HealthSwimLengthsAggregateSetter{
		RecordID:       omit.From(recordID),
		StrokeCountSum: f0,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleTotalEnergyExpenditureAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.TotalEnergyExpenditureAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthTotalEnergyExpenditureAggregates.Insert(&models.HealthTotalEnergyExpenditureAggregateSetter{
		RecordID: omit.From(recordID),
		KcalSum:  omitnull.FromPtr(v.KcalSum),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleVo2MaxMeasurements(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.Vo2MaxMeasurements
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
	if _, err := models.HealthVo2MaxMeasurements.Insert(&models.HealthVo2MaxMeasurementSetter{
		RecordID:                       omit.From(recordID),
		MeasurementMethod:              omitnull.FromPtr(v.MeasurementMethod),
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
		Vo2Max:                         omitnull.FromPtr(v.Vo2Max),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}
