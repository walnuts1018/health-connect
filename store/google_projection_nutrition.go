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

func insertGoogleFoods(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.Foods
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthFoods.Insert(&models.HealthFoodSetter{
		RecordID:                          omit.From(recordID),
		AccessLevel:                       omitnull.FromPtr(v.AccessLevel),
		Brand:                             omitnull.FromPtr(v.Brand),
		DefaultServingAmount:              omitnull.FromPtr(v.DefaultServing.Amount),
		DefaultServingFoodMeasurementUnit: omitnull.FromPtr(v.DefaultServing.FoodMeasurementUnit),
		DefaultServingFoodMeasurementUnitDisplayName:       omitnull.FromPtr(v.DefaultServing.FoodMeasurementUnitDisplayName),
		DefaultServingFoodMeasurementUnitDisplayNamePlural: omitnull.FromPtr(v.DefaultServing.FoodMeasurementUnitDisplayNamePlural),
		DefaultServingMultiplier:                           omitnull.FromPtr(v.DefaultServing.Multiplier),
		Description:                                        omitnull.FromPtr(v.Description),
		DisplayName:                                        omitnull.FromPtr(v.DisplayName),
		EnergyAvgKcal:                                      omitnull.FromPtr(v.EnergyAvg.Kcal),
		EnergyAvgUserProvidedUnit:                          omitnull.FromPtr(v.EnergyAvg.UserProvidedUnit),
		EnergyFromFatKcal:                                  omitnull.FromPtr(v.EnergyFromFat.Kcal),
		EnergyFromFatUserProvidedUnit:                      omitnull.FromPtr(v.EnergyFromFat.UserProvidedUnit),
		EnergyMaxKcal:                                      omitnull.FromPtr(v.EnergyMax.Kcal),
		EnergyMaxUserProvidedUnit:                          omitnull.FromPtr(v.EnergyMax.UserProvidedUnit),
		EnergyMinKcal:                                      omitnull.FromPtr(v.EnergyMin.Kcal),
		EnergyMinUserProvidedUnit:                          omitnull.FromPtr(v.EnergyMin.UserProvidedUnit),
		LanguageCode:                                       omitnull.FromPtr(v.LanguageCode),
		MealType:                                           omitnull.FromPtr(v.MealType),
		TotalCarbohydrateGrams:                             omitnull.FromPtr(v.TotalCarbohydrate.Grams),
		TotalCarbohydrateUserProvidedUnit:                  omitnull.FromPtr(v.TotalCarbohydrate.UserProvidedUnit),
		TotalFatGrams:                                      omitnull.FromPtr(v.TotalFat.Grams),
		TotalFatUserProvidedUnit:                           omitnull.FromPtr(v.TotalFat.UserProvidedUnit),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Nutrients {
			batch = append(batch, &models.HealthFoodsNutrientSetter{
				RecordID:                 omit.From(recordID),
				Ord0:                     omit.From(int64(i0)),
				Nutrient:                 omitnull.FromPtr(e0.Nutrient),
				QuantityGrams:            omitnull.FromPtr(e0.Quantity.Grams),
				QuantityUserProvidedUnit: omitnull.FromPtr(e0.Quantity.UserProvidedUnit),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthFoodsNutrients.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Servings {
			batch = append(batch, &models.HealthFoodsServingSetter{
				RecordID:                             omit.From(recordID),
				Ord0:                                 omit.From(int64(i0)),
				Amount:                               omitnull.FromPtr(e0.Amount),
				FoodMeasurementUnit:                  omitnull.FromPtr(e0.FoodMeasurementUnit),
				FoodMeasurementUnitDisplayName:       omitnull.FromPtr(e0.FoodMeasurementUnitDisplayName),
				FoodMeasurementUnitDisplayNamePlural: omitnull.FromPtr(e0.FoodMeasurementUnitDisplayNamePlural),
				Multiplier:                           omitnull.FromPtr(e0.Multiplier),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthFoodsServings.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleFoodMeasurementUnits(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.FoodMeasurementUnits
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthFoodMeasurementUnits.Insert(&models.HealthFoodMeasurementUnitSetter{
		RecordID:          omit.From(recordID),
		DisplayName:       omitnull.FromPtr(v.DisplayName),
		PluralDisplayName: omitnull.FromPtr(v.PluralDisplayName),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleHydrationLogs(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HydrationLogs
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
	if _, err := models.HealthHydrationLogs.Insert(&models.HealthHydrationLogSetter{
		RecordID:                          omit.From(recordID),
		AmountConsumedMilliliters:         omitnull.FromPtr(v.AmountConsumed.Milliliters),
		AmountConsumedUserProvidedUnit:    omitnull.FromPtr(v.AmountConsumed.UserProvidedUnit),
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

func insertGoogleHydrationLogsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HydrationLogsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthHydrationLogsAggregates.Insert(&models.HealthHydrationLogsAggregateSetter{
		RecordID:                           omit.From(recordID),
		AmountConsumedMillilitersSum:       omitnull.FromPtr(v.AmountConsumed.MillilitersSum),
		AmountConsumedUserProvidedUnitLast: omitnull.FromPtr(v.AmountConsumed.UserProvidedUnitLast),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleNutritionLogs(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.NutritionLogs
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
	if _, err := models.HealthNutritionLogs.Insert(&models.HealthNutritionLogSetter{
		RecordID:                              omit.From(recordID),
		EnergyKcal:                            omitnull.FromPtr(v.Energy.Kcal),
		EnergyUserProvidedUnit:                omitnull.FromPtr(v.Energy.UserProvidedUnit),
		EnergyFromFatKcal:                     omitnull.FromPtr(v.EnergyFromFat.Kcal),
		EnergyFromFatUserProvidedUnit:         omitnull.FromPtr(v.EnergyFromFat.UserProvidedUnit),
		Food:                                  omitnull.FromPtr(v.Food),
		FoodDisplayName:                       omitnull.FromPtr(v.FoodDisplayName),
		IntervalCivilEndTimeDateDay:           omitnull.FromPtr(v.Interval.CivilEndTime.Date.Day),
		IntervalCivilEndTimeDateMonth:         omitnull.FromPtr(v.Interval.CivilEndTime.Date.Month),
		IntervalCivilEndTimeDateYear:          omitnull.FromPtr(v.Interval.CivilEndTime.Date.Year),
		IntervalCivilEndTimeTimeHours:         omitnull.FromPtr(v.Interval.CivilEndTime.Time.Hours),
		IntervalCivilEndTimeTimeMinutes:       omitnull.FromPtr(v.Interval.CivilEndTime.Time.Minutes),
		IntervalCivilEndTimeTimeNanos:         omitnull.FromPtr(v.Interval.CivilEndTime.Time.Nanos),
		IntervalCivilEndTimeTimeSeconds:       omitnull.FromPtr(v.Interval.CivilEndTime.Time.Seconds),
		IntervalCivilStartTimeDateDay:         omitnull.FromPtr(v.Interval.CivilStartTime.Date.Day),
		IntervalCivilStartTimeDateMonth:       omitnull.FromPtr(v.Interval.CivilStartTime.Date.Month),
		IntervalCivilStartTimeDateYear:        omitnull.FromPtr(v.Interval.CivilStartTime.Date.Year),
		IntervalCivilStartTimeTimeHours:       omitnull.FromPtr(v.Interval.CivilStartTime.Time.Hours),
		IntervalCivilStartTimeTimeMinutes:     omitnull.FromPtr(v.Interval.CivilStartTime.Time.Minutes),
		IntervalCivilStartTimeTimeNanos:       omitnull.FromPtr(v.Interval.CivilStartTime.Time.Nanos),
		IntervalCivilStartTimeTimeSeconds:     omitnull.FromPtr(v.Interval.CivilStartTime.Time.Seconds),
		IntervalEndTimeNS:                     f0,
		IntervalEndTime:                       f1,
		IntervalEndUtcOffsetNS:                f2,
		IntervalStartTimeNS:                   f3,
		IntervalStartTime:                     f4,
		IntervalStartUtcOffsetNS:              f5,
		MealType:                              omitnull.FromPtr(v.MealType),
		ServingAmount:                         omitnull.FromPtr(v.Serving.Amount),
		ServingFoodMeasurementUnit:            omitnull.FromPtr(v.Serving.FoodMeasurementUnit),
		ServingFoodMeasurementUnitDisplayName: omitnull.FromPtr(v.Serving.FoodMeasurementUnitDisplayName),
		TotalCarbohydrateGrams:                omitnull.FromPtr(v.TotalCarbohydrate.Grams),
		TotalCarbohydrateUserProvidedUnit:     omitnull.FromPtr(v.TotalCarbohydrate.UserProvidedUnit),
		TotalFatGrams:                         omitnull.FromPtr(v.TotalFat.Grams),
		TotalFatUserProvidedUnit:              omitnull.FromPtr(v.TotalFat.UserProvidedUnit),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Nutrients {
			batch = append(batch, &models.HealthNutritionLogsNutrientSetter{
				RecordID:                 omit.From(recordID),
				Ord0:                     omit.From(int64(i0)),
				Nutrient:                 omitnull.FromPtr(e0.Nutrient),
				QuantityGrams:            omitnull.FromPtr(e0.Quantity.Grams),
				QuantityUserProvidedUnit: omitnull.FromPtr(e0.Quantity.UserProvidedUnit),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthNutritionLogsNutrients.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleNutritionLogsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.NutritionLogsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthNutritionLogsAggregates.Insert(&models.HealthNutritionLogsAggregateSetter{
		RecordID:                              omit.From(recordID),
		EnergyKcalSum:                         omitnull.FromPtr(v.Energy.KcalSum),
		EnergyUserProvidedUnitLast:            omitnull.FromPtr(v.Energy.UserProvidedUnitLast),
		EnergyFromFatKcalSum:                  omitnull.FromPtr(v.EnergyFromFat.KcalSum),
		EnergyFromFatUserProvidedUnitLast:     omitnull.FromPtr(v.EnergyFromFat.UserProvidedUnitLast),
		TotalCarbohydrateGramsSum:             omitnull.FromPtr(v.TotalCarbohydrate.GramsSum),
		TotalCarbohydrateUserProvidedUnitLast: omitnull.FromPtr(v.TotalCarbohydrate.UserProvidedUnitLast),
		TotalFatGramsSum:                      omitnull.FromPtr(v.TotalFat.GramsSum),
		TotalFatUserProvidedUnitLast:          omitnull.FromPtr(v.TotalFat.UserProvidedUnitLast),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Nutrients {
			batch = append(batch, &models.HealthNutritionLogsAggregatesNutrientSetter{
				RecordID:                     omit.From(recordID),
				Ord0:                         omit.From(int64(i0)),
				Nutrient:                     omitnull.FromPtr(e0.Nutrient),
				QuantityGramsSum:             omitnull.FromPtr(e0.Quantity.GramsSum),
				QuantityUserProvidedUnitLast: omitnull.FromPtr(e0.Quantity.UserProvidedUnitLast),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthNutritionLogsAggregatesNutrients.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}
