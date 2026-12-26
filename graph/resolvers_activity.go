package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) ActiveEnergyExpenditures(ctx context.Context, limit int, offset int) ([]*model.ActiveEnergyExpenditures, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveEnergyExpenditures.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveEnergyExpenditures.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveEnergyExpenditures, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveEnergyExpenditures{
			RecordID:                          int64StrPtr(row.RecordID),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kcal:                              nullDecimalStrPtr(row.Kcal),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ActiveEnergyExpendituresAggregates(ctx context.Context, limit int, offset int) ([]*model.ActiveEnergyExpendituresAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveEnergyExpendituresAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveEnergyExpendituresAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveEnergyExpendituresAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveEnergyExpendituresAggregates{
			RecordID: int64StrPtr(row.RecordID),
			KcalSum:  nullDecimalStrPtr(row.KcalSum),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ActiveMinutes(ctx context.Context, limit int, offset int) ([]*model.ActiveMinutes, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveMinutes.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveMinutes.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveMinutes, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveMinutes{
			RecordID:                          int64StrPtr(row.RecordID),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ActiveMinutesActiveMinutesByActivityLevel(ctx context.Context, limit int, offset int) ([]*model.ActiveMinutesActiveMinutesByActivityLevel, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveMinutesActiveMinutesByActivityLevels.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveMinutesActiveMinutesByActivityLevels.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthActiveMinutesActiveMinutesByActivityLevels.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveMinutesActiveMinutesByActivityLevel, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveMinutesActiveMinutesByActivityLevel{
			RecordID:      int64StrPtr(row.RecordID),
			Ord0:          int64StrPtr(row.Ord0),
			ActiveMinutes: nullInt64StrPtr(row.ActiveMinutes),
			ActivityLevel: nullStrPtr(row.ActivityLevel),
		}
	}
	return out, nil
}

func (r *Resolver) ActiveMinutesAggregates(ctx context.Context, limit int, offset int) ([]*model.ActiveMinutesAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveMinutesAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveMinutesAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveMinutesAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveMinutesAggregates{
			RecordID: int64StrPtr(row.RecordID),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ActiveMinutesAggregatesActiveMinutesRollupByA34050c1c6(ctx context.Context, limit int, offset int) ([]*model.ActiveMinutesAggregatesActiveMinutesRollupByA34050c1c6, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveMinutesAggregatesActiveMinutesRollupByA34050C1C6S.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveMinutesAggregatesActiveMinutesRollupByA34050C1C6S.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthActiveMinutesAggregatesActiveMinutesRollupByA34050C1C6S.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveMinutesAggregatesActiveMinutesRollupByA34050c1c6, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveMinutesAggregatesActiveMinutesRollupByA34050c1c6{
			RecordID:         int64StrPtr(row.RecordID),
			Ord0:             int64StrPtr(row.Ord0),
			ActiveMinutesSum: nullInt64StrPtr(row.ActiveMinutesSum),
			ActivityLevel:    nullStrPtr(row.ActivityLevel),
		}
	}
	return out, nil
}

func (r *Resolver) ActiveZoneMinutes(ctx context.Context, limit int, offset int) ([]*model.ActiveZoneMinutes, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveZoneMinutes.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveZoneMinutes.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveZoneMinutes, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveZoneMinutes{
			RecordID:                          int64StrPtr(row.RecordID),
			ActiveZoneMinutes:                 nullInt64StrPtr(row.ActiveZoneMinutes),
			HeartRateZone:                     nullStrPtr(row.HeartRateZone),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ActiveZoneMinutesAggregates(ctx context.Context, limit int, offset int) ([]*model.ActiveZoneMinutesAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActiveZoneMinutesAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActiveZoneMinutesAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActiveZoneMinutesAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.ActiveZoneMinutesAggregates{
			RecordID:              int64StrPtr(row.RecordID),
			SumInCardioHeartZone:  nullInt64StrPtr(row.SumInCardioHeartZone),
			SumInFatBurnHeartZone: nullInt64StrPtr(row.SumInFatBurnHeartZone),
			SumInPeakHeartZone:    nullInt64StrPtr(row.SumInPeakHeartZone),
			Kind:                  strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ActivityLevels(ctx context.Context, limit int, offset int) ([]*model.ActivityLevels, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthActivityLevels.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthActivityLevels.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ActivityLevels, len(rows))
	for i, row := range rows {
		out[i] = &model.ActivityLevels{
			RecordID:                          int64StrPtr(row.RecordID),
			ActivityLevelType:                 nullStrPtr(row.ActivityLevelType),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) DailyVo2Max(ctx context.Context, limit int, offset int) ([]*model.DailyVo2Max, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailyVo2Maxes.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailyVo2Maxes.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailyVo2Max, len(rows))
	for i, row := range rows {
		out[i] = &model.DailyVo2Max{
			RecordID:           int64StrPtr(row.RecordID),
			CardioFitnessLevel: nullStrPtr(row.CardioFitnessLevel),
			DateDay:            nullInt32Ptr(row.DateDay),
			DateMonth:          nullInt32Ptr(row.DateMonth),
			DateYear:           nullInt32Ptr(row.DateYear),
			Estimated:          nullBoolPtr(row.Estimated),
			Vo2Max:             nullDecimalStrPtr(row.Vo2Max),
			Vo2MaxCovariance:   nullDecimalStrPtr(row.Vo2MaxCovariance),
			Kind:               strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) Distances(ctx context.Context, limit int, offset int) ([]*model.Distances, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDistances.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDistances.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.Distances, len(rows))
	for i, row := range rows {
		out[i] = &model.Distances{
			RecordID:                          int64StrPtr(row.RecordID),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Meters:                            nullDecimalStrPtr(row.Meters),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) DistancesAggregates(ctx context.Context, limit int, offset int) ([]*model.DistancesAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDistancesAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDistancesAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DistancesAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.DistancesAggregates{
			RecordID:       int64StrPtr(row.RecordID),
			MillimetersSum: nullInt64StrPtr(row.MillimetersSum),
			Kind:           strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ElevationChanges(ctx context.Context, limit int, offset int) ([]*model.ElevationChanges, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthElevationChanges.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthElevationChanges.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ElevationChanges, len(rows))
	for i, row := range rows {
		out[i] = &model.ElevationChanges{
			RecordID:                          int64StrPtr(row.RecordID),
			GainMillimeters:                   nullInt64StrPtr(row.GainMillimeters),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ElevationChangesAggregates(ctx context.Context, limit int, offset int) ([]*model.ElevationChangesAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthElevationChangesAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthElevationChangesAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ElevationChangesAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.ElevationChangesAggregates{
			RecordID:           int64StrPtr(row.RecordID),
			GainMillimetersSum: nullInt64StrPtr(row.GainMillimetersSum),
			Kind:               strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) FloorsClimbed(ctx context.Context, limit int, offset int) ([]*model.FloorsClimbed, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthFloorsClimbeds.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthFloorsClimbeds.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.FloorsClimbed, len(rows))
	for i, row := range rows {
		out[i] = &model.FloorsClimbed{
			RecordID:                          int64StrPtr(row.RecordID),
			Count:                             nullInt64StrPtr(row.Count),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) FloorsClimbedAggregates(ctx context.Context, limit int, offset int) ([]*model.FloorsClimbedAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthFloorsClimbedAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthFloorsClimbedAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.FloorsClimbedAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.FloorsClimbedAggregates{
			RecordID: int64StrPtr(row.RecordID),
			CountSum: nullInt64StrPtr(row.CountSum),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) RunningVo2Max(ctx context.Context, limit int, offset int) ([]*model.RunningVo2Max, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthRunningVo2Maxes.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthRunningVo2Maxes.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.RunningVo2Max, len(rows))
	for i, row := range rows {
		out[i] = &model.RunningVo2Max{
			RecordID:                       int64StrPtr(row.RecordID),
			RunVo2Max:                      nullDecimalStrPtr(row.RunVo2Max),
			SampleTimeCivilTimeDateDay:     nullInt32Ptr(row.SampleTimeCivilTimeDateDay),
			SampleTimeCivilTimeDateMonth:   nullInt32Ptr(row.SampleTimeCivilTimeDateMonth),
			SampleTimeCivilTimeDateYear:    nullInt32Ptr(row.SampleTimeCivilTimeDateYear),
			SampleTimeCivilTimeTimeHours:   nullInt32Ptr(row.SampleTimeCivilTimeTimeHours),
			SampleTimeCivilTimeTimeMinutes: nullInt32Ptr(row.SampleTimeCivilTimeTimeMinutes),
			SampleTimeCivilTimeTimeNanos:   nullInt32Ptr(row.SampleTimeCivilTimeTimeNanos),
			SampleTimeCivilTimeTimeSeconds: nullInt32Ptr(row.SampleTimeCivilTimeTimeSeconds),
			SampleTimePhysicalTimeNs:       nullInt16Ptr(row.SampleTimePhysicalTimeNS),
			SampleTimePhysicalTime:         nullTimeStrPtr(row.SampleTimePhysicalTime),
			SampleTimeUtcOffsetNs:          nullDecimalStrPtr(row.SampleTimeUtcOffsetNS),
			Kind:                           strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) RunningVo2MaxAggregates(ctx context.Context, limit int, offset int) ([]*model.RunningVo2MaxAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthRunningVo2MaxAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthRunningVo2MaxAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.RunningVo2MaxAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.RunningVo2MaxAggregates{
			RecordID: int64StrPtr(row.RecordID),
			RateAvg:  nullDecimalStrPtr(row.RateAvg),
			RateMax:  nullDecimalStrPtr(row.RateMax),
			RateMin:  nullDecimalStrPtr(row.RateMin),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) SedentaryPeriods(ctx context.Context, limit int, offset int) ([]*model.SedentaryPeriods, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSedentaryPeriods.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSedentaryPeriods.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SedentaryPeriods, len(rows))
	for i, row := range rows {
		out[i] = &model.SedentaryPeriods{
			RecordID:                          int64StrPtr(row.RecordID),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) SedentaryPeriodsAggregates(ctx context.Context, limit int, offset int) ([]*model.SedentaryPeriodsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSedentaryPeriodsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSedentaryPeriodsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SedentaryPeriodsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.SedentaryPeriodsAggregates{
			RecordID:      int64StrPtr(row.RecordID),
			DurationSumNs: nullDecimalStrPtr(row.DurationSumNS),
			Kind:          strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) StepCounts(ctx context.Context, limit int, offset int) ([]*model.StepCounts, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthStepCounts.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthStepCounts.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.StepCounts, len(rows))
	for i, row := range rows {
		out[i] = &model.StepCounts{
			RecordID:                          int64StrPtr(row.RecordID),
			Count:                             nullInt64StrPtr(row.Count),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) StepCountsAggregates(ctx context.Context, limit int, offset int) ([]*model.StepCountsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthStepCountsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthStepCountsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.StepCountsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.StepCountsAggregates{
			RecordID: int64StrPtr(row.RecordID),
			CountSum: nullInt64StrPtr(row.CountSum),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) SwimLengths(ctx context.Context, limit int, offset int) ([]*model.SwimLengths, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSwimLengths.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSwimLengths.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SwimLengths, len(rows))
	for i, row := range rows {
		out[i] = &model.SwimLengths{
			RecordID:                          int64StrPtr(row.RecordID),
			IntervalCivilEndTimeDateDay:       nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:     nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:      nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:     nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:   nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:     nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:   nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:     nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:   nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:    nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:   nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes: nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:   nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds: nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                 nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                   nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:            nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:               nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                 nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:          nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			StrokeCount:                       nullInt64StrPtr(row.StrokeCount),
			SwimStrokeType:                    nullStrPtr(row.SwimStrokeType),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) SwimLengthsAggregates(ctx context.Context, limit int, offset int) ([]*model.SwimLengthsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSwimLengthsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSwimLengthsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SwimLengthsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.SwimLengthsAggregates{
			RecordID:       int64StrPtr(row.RecordID),
			StrokeCountSum: nullInt64StrPtr(row.StrokeCountSum),
			Kind:           strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) TotalEnergyExpenditureAggregates(ctx context.Context, limit int, offset int) ([]*model.TotalEnergyExpenditureAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthTotalEnergyExpenditureAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthTotalEnergyExpenditureAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.TotalEnergyExpenditureAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.TotalEnergyExpenditureAggregates{
			RecordID: int64StrPtr(row.RecordID),
			KcalSum:  nullDecimalStrPtr(row.KcalSum),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) Vo2MaxMeasurements(ctx context.Context, limit int, offset int) ([]*model.Vo2MaxMeasurements, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthVo2MaxMeasurements.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthVo2MaxMeasurements.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.Vo2MaxMeasurements, len(rows))
	for i, row := range rows {
		out[i] = &model.Vo2MaxMeasurements{
			RecordID:                       int64StrPtr(row.RecordID),
			MeasurementMethod:              nullStrPtr(row.MeasurementMethod),
			SampleTimeCivilTimeDateDay:     nullInt32Ptr(row.SampleTimeCivilTimeDateDay),
			SampleTimeCivilTimeDateMonth:   nullInt32Ptr(row.SampleTimeCivilTimeDateMonth),
			SampleTimeCivilTimeDateYear:    nullInt32Ptr(row.SampleTimeCivilTimeDateYear),
			SampleTimeCivilTimeTimeHours:   nullInt32Ptr(row.SampleTimeCivilTimeTimeHours),
			SampleTimeCivilTimeTimeMinutes: nullInt32Ptr(row.SampleTimeCivilTimeTimeMinutes),
			SampleTimeCivilTimeTimeNanos:   nullInt32Ptr(row.SampleTimeCivilTimeTimeNanos),
			SampleTimeCivilTimeTimeSeconds: nullInt32Ptr(row.SampleTimeCivilTimeTimeSeconds),
			SampleTimePhysicalTimeNs:       nullInt16Ptr(row.SampleTimePhysicalTimeNS),
			SampleTimePhysicalTime:         nullTimeStrPtr(row.SampleTimePhysicalTime),
			SampleTimeUtcOffsetNs:          nullDecimalStrPtr(row.SampleTimeUtcOffsetNS),
			Vo2Max:                         nullDecimalStrPtr(row.Vo2Max),
			Kind:                           strPtr(row.Kind),
		}
	}
	return out, nil
}
