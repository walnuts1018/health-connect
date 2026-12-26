package store

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/stephenafamo/bob"
)

func InsertGoogleProjection(ctx context.Context, tx bob.Executor, table string, recordID int64, raw json.RawMessage) error {
	switch table {
	case "active_energy_expenditures":
		return insertGoogleActiveEnergyExpenditures(ctx, tx, recordID, raw)
	case "active_energy_expenditures_aggregates":
		return insertGoogleActiveEnergyExpendituresAggregates(ctx, tx, recordID, raw)
	case "active_minutes":
		return insertGoogleActiveMinutes(ctx, tx, recordID, raw)
	case "active_minutes_aggregates":
		return insertGoogleActiveMinutesAggregates(ctx, tx, recordID, raw)
	case "active_zone_minutes":
		return insertGoogleActiveZoneMinutes(ctx, tx, recordID, raw)
	case "active_zone_minutes_aggregates":
		return insertGoogleActiveZoneMinutesAggregates(ctx, tx, recordID, raw)
	case "activity_levels":
		return insertGoogleActivityLevels(ctx, tx, recordID, raw)
	case "elevation_changes":
		return insertGoogleElevationChanges(ctx, tx, recordID, raw)
	case "elevation_changes_aggregates":
		return insertGoogleElevationChangesAggregates(ctx, tx, recordID, raw)
	case "blood_glucose_measurements":
		return insertGoogleBloodGlucoseMeasurements(ctx, tx, recordID, raw)
	case "blood_glucose_measurements_aggregates":
		return insertGoogleBloodGlucoseMeasurementsAggregates(ctx, tx, recordID, raw)
	case "body_fat_measurements":
		return insertGoogleBodyFatMeasurements(ctx, tx, recordID, raw)
	case "body_fat_measurements_aggregates":
		return insertGoogleBodyFatMeasurementsAggregates(ctx, tx, recordID, raw)
	case "heart_rate_zone_energy_aggregates":
		return insertGoogleHeartRateZoneEnergyAggregates(ctx, tx, recordID, raw)
	case "body_temperature_measurements":
		return insertGoogleBodyTemperatureMeasurements(ctx, tx, recordID, raw)
	case "body_temperature_measurements_aggregates":
		return insertGoogleBodyTemperatureMeasurementsAggregates(ctx, tx, recordID, raw)
	case "daily_heart_rate_variability":
		return insertGoogleDailyHeartRateVariability(ctx, tx, recordID, raw)
	case "daily_heart_rate_zone_sets":
		return insertGoogleDailyHeartRateZoneSets(ctx, tx, recordID, raw)
	case "daily_oxygen_saturation":
		return insertGoogleDailyOxygenSaturation(ctx, tx, recordID, raw)
	case "daily_respiratory_rates":
		return insertGoogleDailyRespiratoryRates(ctx, tx, recordID, raw)
	case "daily_resting_heart_rates":
		return insertGoogleDailyRestingHeartRates(ctx, tx, recordID, raw)
	case "daily_sleep_temperatures":
		return insertGoogleDailySleepTemperatures(ctx, tx, recordID, raw)
	case "daily_vo2_max":
		return insertGoogleDailyVo2Max(ctx, tx, recordID, raw)
	case "distances":
		return insertGoogleDistances(ctx, tx, recordID, raw)
	case "distances_aggregates":
		return insertGoogleDistancesAggregates(ctx, tx, recordID, raw)
	case "electrocardiograms":
		return insertGoogleElectrocardiograms(ctx, tx, recordID, raw)
	case "workouts":
		return insertGoogleWorkouts(ctx, tx, recordID, raw)
	case "floors_climbed":
		return insertGoogleFloorsClimbed(ctx, tx, recordID, raw)
	case "floors_climbed_aggregates":
		return insertGoogleFloorsClimbedAggregates(ctx, tx, recordID, raw)
	case "foods":
		return insertGoogleFoods(ctx, tx, recordID, raw)
	case "food_measurement_units":
		return insertGoogleFoodMeasurementUnits(ctx, tx, recordID, raw)
	case "heart_rates":
		return insertGoogleHeartRates(ctx, tx, recordID, raw)
	case "heart_rates_aggregates":
		return insertGoogleHeartRatesAggregates(ctx, tx, recordID, raw)
	case "heart_rate_variability":
		return insertGoogleHeartRateVariability(ctx, tx, recordID, raw)
	case "height_measurements":
		return insertGoogleHeightMeasurements(ctx, tx, recordID, raw)
	case "hydration_logs":
		return insertGoogleHydrationLogs(ctx, tx, recordID, raw)
	case "hydration_logs_aggregates":
		return insertGoogleHydrationLogsAggregates(ctx, tx, recordID, raw)
	case "irregular_rhythm_notifications":
		return insertGoogleIrregularRhythmNotifications(ctx, tx, recordID, raw)
	case "nutrition_logs":
		return insertGoogleNutritionLogs(ctx, tx, recordID, raw)
	case "nutrition_logs_aggregates":
		return insertGoogleNutritionLogsAggregates(ctx, tx, recordID, raw)
	case "oxygen_saturation_measurements":
		return insertGoogleOxygenSaturationMeasurements(ctx, tx, recordID, raw)
	case "sleep_respiratory_rate_summaries":
		return insertGoogleSleepRespiratoryRateSummaries(ctx, tx, recordID, raw)
	case "running_vo2_max":
		return insertGoogleRunningVo2Max(ctx, tx, recordID, raw)
	case "running_vo2_max_aggregates":
		return insertGoogleRunningVo2MaxAggregates(ctx, tx, recordID, raw)
	case "sedentary_periods":
		return insertGoogleSedentaryPeriods(ctx, tx, recordID, raw)
	case "sedentary_periods_aggregates":
		return insertGoogleSedentaryPeriodsAggregates(ctx, tx, recordID, raw)
	case "sleep_sessions":
		return insertGoogleSleepSessions(ctx, tx, recordID, raw)
	case "step_counts":
		return insertGoogleStepCounts(ctx, tx, recordID, raw)
	case "step_counts_aggregates":
		return insertGoogleStepCountsAggregates(ctx, tx, recordID, raw)
	case "swim_lengths":
		return insertGoogleSwimLengths(ctx, tx, recordID, raw)
	case "swim_lengths_aggregates":
		return insertGoogleSwimLengthsAggregates(ctx, tx, recordID, raw)
	case "heart_rate_zone_durations":
		return insertGoogleHeartRateZoneDurations(ctx, tx, recordID, raw)
	case "heart_rate_zone_durations_aggregates":
		return insertGoogleHeartRateZoneDurationsAggregates(ctx, tx, recordID, raw)
	case "total_energy_expenditure_aggregates":
		return insertGoogleTotalEnergyExpenditureAggregates(ctx, tx, recordID, raw)
	case "vo2_max_measurements":
		return insertGoogleVo2MaxMeasurements(ctx, tx, recordID, raw)
	case "weight_measurements":
		return insertGoogleWeightMeasurements(ctx, tx, recordID, raw)
	case "weight_measurements_aggregates":
		return insertGoogleWeightMeasurementsAggregates(ctx, tx, recordID, raw)
	case "google_profile":
		return insertGoogleGoogleProfile(ctx, tx, recordID, raw)
	case "google_identity":
		return insertGoogleGoogleIdentity(ctx, tx, recordID, raw)
	case "google_settings":
		return insertGoogleGoogleSettings(ctx, tx, recordID, raw)
	case "google_paired_device":
		return insertGoogleGooglePairedDevice(ctx, tx, recordID, raw)
	case "google_irn_profile":
		return insertGoogleGoogleIrnProfile(ctx, tx, recordID, raw)
	case "google_data_source":
		return insertGoogleGoogleDataSource(ctx, tx, recordID, raw)
	case "heart_rate_variability_personal_ranges":
		return insertGoogleHeartRateVariabilityPersonalRanges(ctx, tx, recordID, raw)
	case "resting_heart_rate_personal_ranges":
		return insertGoogleRestingHeartRatePersonalRanges(ctx, tx, recordID, raw)
	case "skin_temperature_samples":
		return insertGoogleSkinTemperatureSamples(ctx, tx, recordID, raw)
	default:
		return errors.New("unsupported Google projection table: " + strconv.Quote(table))
	}
}
