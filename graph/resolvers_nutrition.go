package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) FoodMeasurementUnits(ctx context.Context, limit int, offset int) ([]*model.FoodMeasurementUnits, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthFoodMeasurementUnits.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthFoodMeasurementUnits.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.FoodMeasurementUnits, len(rows))
	for i, row := range rows {
		out[i] = &model.FoodMeasurementUnits{
			RecordID:          int64StrPtr(row.RecordID),
			DisplayName:       nullStrPtr(row.DisplayName),
			PluralDisplayName: nullStrPtr(row.PluralDisplayName),
			Kind:              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) Foods(ctx context.Context, limit int, offset int) ([]*model.Foods, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthFoods.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthFoods.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.Foods, len(rows))
	for i, row := range rows {
		out[i] = &model.Foods{
			RecordID:                          int64StrPtr(row.RecordID),
			AccessLevel:                       nullStrPtr(row.AccessLevel),
			Brand:                             nullStrPtr(row.Brand),
			DefaultServingAmount:              nullDecimalStrPtr(row.DefaultServingAmount),
			DefaultServingFoodMeasurementUnit: nullStrPtr(row.DefaultServingFoodMeasurementUnit),
			DefaultServingFoodMeasurementUnitDisplayName:       nullStrPtr(row.DefaultServingFoodMeasurementUnitDisplayName),
			DefaultServingFoodMeasurementUnitDisplayNamePlural: nullStrPtr(row.DefaultServingFoodMeasurementUnitDisplayNamePlural),
			DefaultServingMultiplier:                           nullDecimalStrPtr(row.DefaultServingMultiplier),
			Description:                                        nullStrPtr(row.Description),
			DisplayName:                                        nullStrPtr(row.DisplayName),
			EnergyAvgKcal:                                      nullDecimalStrPtr(row.EnergyAvgKcal),
			EnergyAvgUserProvidedUnit:                          nullStrPtr(row.EnergyAvgUserProvidedUnit),
			EnergyFromFatKcal:                                  nullDecimalStrPtr(row.EnergyFromFatKcal),
			EnergyFromFatUserProvidedUnit:                      nullStrPtr(row.EnergyFromFatUserProvidedUnit),
			EnergyMaxKcal:                                      nullDecimalStrPtr(row.EnergyMaxKcal),
			EnergyMaxUserProvidedUnit:                          nullStrPtr(row.EnergyMaxUserProvidedUnit),
			EnergyMinKcal:                                      nullDecimalStrPtr(row.EnergyMinKcal),
			EnergyMinUserProvidedUnit:                          nullStrPtr(row.EnergyMinUserProvidedUnit),
			LanguageCode:                                       nullStrPtr(row.LanguageCode),
			MealType:                                           nullStrPtr(row.MealType),
			TotalCarbohydrateGrams:                             nullDecimalStrPtr(row.TotalCarbohydrateGrams),
			TotalCarbohydrateUserProvidedUnit:                  nullStrPtr(row.TotalCarbohydrateUserProvidedUnit),
			TotalFatGrams:                                      nullDecimalStrPtr(row.TotalFatGrams),
			TotalFatUserProvidedUnit:                           nullStrPtr(row.TotalFatUserProvidedUnit),
			Kind:                                               strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) FoodsNutrients(ctx context.Context, limit int, offset int) ([]*model.FoodsNutrients, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthFoodsNutrients.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthFoodsNutrients.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthFoodsNutrients.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.FoodsNutrients, len(rows))
	for i, row := range rows {
		out[i] = &model.FoodsNutrients{
			RecordID:                 int64StrPtr(row.RecordID),
			Ord0:                     int64StrPtr(row.Ord0),
			Nutrient:                 nullStrPtr(row.Nutrient),
			QuantityGrams:            nullDecimalStrPtr(row.QuantityGrams),
			QuantityUserProvidedUnit: nullStrPtr(row.QuantityUserProvidedUnit),
		}
	}
	return out, nil
}

func (r *Resolver) FoodsServings(ctx context.Context, limit int, offset int) ([]*model.FoodsServings, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthFoodsServings.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthFoodsServings.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthFoodsServings.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.FoodsServings, len(rows))
	for i, row := range rows {
		out[i] = &model.FoodsServings{
			RecordID:                             int64StrPtr(row.RecordID),
			Ord0:                                 int64StrPtr(row.Ord0),
			Amount:                               nullDecimalStrPtr(row.Amount),
			FoodMeasurementUnit:                  nullStrPtr(row.FoodMeasurementUnit),
			FoodMeasurementUnitDisplayName:       nullStrPtr(row.FoodMeasurementUnitDisplayName),
			FoodMeasurementUnitDisplayNamePlural: nullStrPtr(row.FoodMeasurementUnitDisplayNamePlural),
			Multiplier:                           nullDecimalStrPtr(row.Multiplier),
		}
	}
	return out, nil
}

func (r *Resolver) HydrationLogs(ctx context.Context, limit int, offset int) ([]*model.HydrationLogs, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHydrationLogs.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHydrationLogs.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HydrationLogs, len(rows))
	for i, row := range rows {
		out[i] = &model.HydrationLogs{
			RecordID:                          int64StrPtr(row.RecordID),
			AmountConsumedMilliliters:         nullDecimalStrPtr(row.AmountConsumedMilliliters),
			AmountConsumedUserProvidedUnit:    nullStrPtr(row.AmountConsumedUserProvidedUnit),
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

func (r *Resolver) HydrationLogsAggregates(ctx context.Context, limit int, offset int) ([]*model.HydrationLogsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHydrationLogsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHydrationLogsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HydrationLogsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.HydrationLogsAggregates{
			RecordID:                           int64StrPtr(row.RecordID),
			AmountConsumedMillilitersSum:       nullDecimalStrPtr(row.AmountConsumedMillilitersSum),
			AmountConsumedUserProvidedUnitLast: nullStrPtr(row.AmountConsumedUserProvidedUnitLast),
			Kind:                               strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) NutritionLogs(ctx context.Context, limit int, offset int) ([]*model.NutritionLogs, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthNutritionLogs.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthNutritionLogs.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.NutritionLogs, len(rows))
	for i, row := range rows {
		out[i] = &model.NutritionLogs{
			RecordID:                              int64StrPtr(row.RecordID),
			EnergyKcal:                            nullDecimalStrPtr(row.EnergyKcal),
			EnergyUserProvidedUnit:                nullStrPtr(row.EnergyUserProvidedUnit),
			EnergyFromFatKcal:                     nullDecimalStrPtr(row.EnergyFromFatKcal),
			EnergyFromFatUserProvidedUnit:         nullStrPtr(row.EnergyFromFatUserProvidedUnit),
			Food:                                  nullStrPtr(row.Food),
			FoodDisplayName:                       nullStrPtr(row.FoodDisplayName),
			IntervalCivilEndTimeDateDay:           nullInt32Ptr(row.IntervalCivilEndTimeDateDay),
			IntervalCivilEndTimeDateMonth:         nullInt32Ptr(row.IntervalCivilEndTimeDateMonth),
			IntervalCivilEndTimeDateYear:          nullInt32Ptr(row.IntervalCivilEndTimeDateYear),
			IntervalCivilEndTimeTimeHours:         nullInt32Ptr(row.IntervalCivilEndTimeTimeHours),
			IntervalCivilEndTimeTimeMinutes:       nullInt32Ptr(row.IntervalCivilEndTimeTimeMinutes),
			IntervalCivilEndTimeTimeNanos:         nullInt32Ptr(row.IntervalCivilEndTimeTimeNanos),
			IntervalCivilEndTimeTimeSeconds:       nullInt32Ptr(row.IntervalCivilEndTimeTimeSeconds),
			IntervalCivilStartTimeDateDay:         nullInt32Ptr(row.IntervalCivilStartTimeDateDay),
			IntervalCivilStartTimeDateMonth:       nullInt32Ptr(row.IntervalCivilStartTimeDateMonth),
			IntervalCivilStartTimeDateYear:        nullInt32Ptr(row.IntervalCivilStartTimeDateYear),
			IntervalCivilStartTimeTimeHours:       nullInt32Ptr(row.IntervalCivilStartTimeTimeHours),
			IntervalCivilStartTimeTimeMinutes:     nullInt32Ptr(row.IntervalCivilStartTimeTimeMinutes),
			IntervalCivilStartTimeTimeNanos:       nullInt32Ptr(row.IntervalCivilStartTimeTimeNanos),
			IntervalCivilStartTimeTimeSeconds:     nullInt32Ptr(row.IntervalCivilStartTimeTimeSeconds),
			IntervalEndTimeNs:                     nullInt16Ptr(row.IntervalEndTimeNS),
			IntervalEndTime:                       nullTimeStrPtr(row.IntervalEndTime),
			IntervalEndUtcOffsetNs:                nullDecimalStrPtr(row.IntervalEndUtcOffsetNS),
			IntervalStartTimeNs:                   nullInt16Ptr(row.IntervalStartTimeNS),
			IntervalStartTime:                     nullTimeStrPtr(row.IntervalStartTime),
			IntervalStartUtcOffsetNs:              nullDecimalStrPtr(row.IntervalStartUtcOffsetNS),
			MealType:                              nullStrPtr(row.MealType),
			ServingAmount:                         nullDecimalStrPtr(row.ServingAmount),
			ServingFoodMeasurementUnit:            nullStrPtr(row.ServingFoodMeasurementUnit),
			ServingFoodMeasurementUnitDisplayName: nullStrPtr(row.ServingFoodMeasurementUnitDisplayName),
			TotalCarbohydrateGrams:                nullDecimalStrPtr(row.TotalCarbohydrateGrams),
			TotalCarbohydrateUserProvidedUnit:     nullStrPtr(row.TotalCarbohydrateUserProvidedUnit),
			TotalFatGrams:                         nullDecimalStrPtr(row.TotalFatGrams),
			TotalFatUserProvidedUnit:              nullStrPtr(row.TotalFatUserProvidedUnit),
			Kind:                                  strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) NutritionLogsAggregates(ctx context.Context, limit int, offset int) ([]*model.NutritionLogsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthNutritionLogsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthNutritionLogsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.NutritionLogsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.NutritionLogsAggregates{
			RecordID:                              int64StrPtr(row.RecordID),
			EnergyKcalSum:                         nullDecimalStrPtr(row.EnergyKcalSum),
			EnergyUserProvidedUnitLast:            nullStrPtr(row.EnergyUserProvidedUnitLast),
			EnergyFromFatKcalSum:                  nullDecimalStrPtr(row.EnergyFromFatKcalSum),
			EnergyFromFatUserProvidedUnitLast:     nullStrPtr(row.EnergyFromFatUserProvidedUnitLast),
			TotalCarbohydrateGramsSum:             nullDecimalStrPtr(row.TotalCarbohydrateGramsSum),
			TotalCarbohydrateUserProvidedUnitLast: nullStrPtr(row.TotalCarbohydrateUserProvidedUnitLast),
			TotalFatGramsSum:                      nullDecimalStrPtr(row.TotalFatGramsSum),
			TotalFatUserProvidedUnitLast:          nullStrPtr(row.TotalFatUserProvidedUnitLast),
			Kind:                                  strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) NutritionLogsAggregatesNutrients(ctx context.Context, limit int, offset int) ([]*model.NutritionLogsAggregatesNutrients, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthNutritionLogsAggregatesNutrients.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthNutritionLogsAggregatesNutrients.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthNutritionLogsAggregatesNutrients.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.NutritionLogsAggregatesNutrients, len(rows))
	for i, row := range rows {
		out[i] = &model.NutritionLogsAggregatesNutrients{
			RecordID:                     int64StrPtr(row.RecordID),
			Ord0:                         int64StrPtr(row.Ord0),
			Nutrient:                     nullStrPtr(row.Nutrient),
			QuantityGramsSum:             nullDecimalStrPtr(row.QuantityGramsSum),
			QuantityUserProvidedUnitLast: nullStrPtr(row.QuantityUserProvidedUnitLast),
		}
	}
	return out, nil
}

func (r *Resolver) NutritionLogsNutrients(ctx context.Context, limit int, offset int) ([]*model.NutritionLogsNutrients, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthNutritionLogsNutrients.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthNutritionLogsNutrients.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthNutritionLogsNutrients.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.NutritionLogsNutrients, len(rows))
	for i, row := range rows {
		out[i] = &model.NutritionLogsNutrients{
			RecordID:                 int64StrPtr(row.RecordID),
			Ord0:                     int64StrPtr(row.Ord0),
			Nutrient:                 nullStrPtr(row.Nutrient),
			QuantityGrams:            nullDecimalStrPtr(row.QuantityGrams),
			QuantityUserProvidedUnit: nullStrPtr(row.QuantityUserProvidedUnit),
		}
	}
	return out, nil
}
