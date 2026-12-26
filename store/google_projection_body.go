package store

import (
	"context"
	"encoding/json"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
)

func insertGoogleBloodGlucoseMeasurements(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.BloodGlucoseMeasurements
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
	if _, err := models.HealthBloodGlucoseMeasurements.Insert(&models.HealthBloodGlucoseMeasurementSetter{
		RecordID:                           omit.From(recordID),
		BloodGlucoseMilligramsPerDeciliter: omitnull.FromPtr(v.BloodGlucoseMilligramsPerDeciliter),
		MealType:                           omitnull.FromPtr(v.MealType),
		MeasurementSource:                  omitnull.FromPtr(v.MeasurementSource),
		MeasurementTiming:                  omitnull.FromPtr(v.MeasurementTiming),
		Notes:                              omitnull.FromPtr(v.Notes),
		SampleTimeCivilTimeDateDay:         omitnull.FromPtr(v.SampleTime.CivilTime.Date.Day),
		SampleTimeCivilTimeDateMonth:       omitnull.FromPtr(v.SampleTime.CivilTime.Date.Month),
		SampleTimeCivilTimeDateYear:        omitnull.FromPtr(v.SampleTime.CivilTime.Date.Year),
		SampleTimeCivilTimeTimeHours:       omitnull.FromPtr(v.SampleTime.CivilTime.Time.Hours),
		SampleTimeCivilTimeTimeMinutes:     omitnull.FromPtr(v.SampleTime.CivilTime.Time.Minutes),
		SampleTimeCivilTimeTimeNanos:       omitnull.FromPtr(v.SampleTime.CivilTime.Time.Nanos),
		SampleTimeCivilTimeTimeSeconds:     omitnull.FromPtr(v.SampleTime.CivilTime.Time.Seconds),
		SampleTimePhysicalTimeNS:           f0,
		SampleTimePhysicalTime:             f1,
		SampleTimeUtcOffsetNS:              f2,
		Specimen:                           omitnull.FromPtr(v.Specimen),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleBloodGlucoseMeasurementsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.BloodGlucoseMeasurementsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthBloodGlucoseMeasurementsAggregates.Insert(&models.HealthBloodGlucoseMeasurementsAggregateSetter{
		RecordID:                              omit.From(recordID),
		BloodGlucoseMilligramsPerDeciliterAvg: omitnull.FromPtr(v.BloodGlucoseMilligramsPerDeciliterAvg),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleBodyFatMeasurements(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.BodyFatMeasurements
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
	if _, err := models.HealthBodyFatMeasurements.Insert(&models.HealthBodyFatMeasurementSetter{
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

func insertGoogleBodyFatMeasurementsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.BodyFatMeasurementsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthBodyFatMeasurementsAggregates.Insert(&models.HealthBodyFatMeasurementsAggregateSetter{
		RecordID:             omit.From(recordID),
		BodyFatPercentageAvg: omitnull.FromPtr(v.BodyFatPercentageAvg),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleBodyTemperatureMeasurements(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.BodyTemperatureMeasurements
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
	if _, err := models.HealthBodyTemperatureMeasurements.Insert(&models.HealthBodyTemperatureMeasurementSetter{
		RecordID:                       omit.From(recordID),
		ID:                             omitnull.FromPtr(v.Id),
		MeasurementLocation:            omitnull.FromPtr(v.MeasurementLocation),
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
		TemperatureCelsius:             omitnull.FromPtr(v.TemperatureCelsius),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleBodyTemperatureMeasurementsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.BodyTemperatureMeasurementsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthBodyTemperatureMeasurementsAggregates.Insert(&models.HealthBodyTemperatureMeasurementsAggregateSetter{
		RecordID:              omit.From(recordID),
		TemperatureCelsiusAvg: omitnull.FromPtr(v.TemperatureCelsiusAvg),
		TemperatureCelsiusMax: omitnull.FromPtr(v.TemperatureCelsiusMax),
		TemperatureCelsiusMin: omitnull.FromPtr(v.TemperatureCelsiusMin),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleHeightMeasurements(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeightMeasurements
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := div1000Number(v.HeightMillimeters)
	if err != nil {
		return err
	}
	f1, err := parseTimeNS(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f2, err := parseTime(v.SampleTime.PhysicalTime)
	if err != nil {
		return err
	}
	f3, err := parseDurationNS(v.SampleTime.UtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthHeightMeasurements.Insert(&models.HealthHeightMeasurementSetter{
		RecordID:                       omit.From(recordID),
		Meters:                         f0,
		SampleTimeCivilTimeDateDay:     omitnull.FromPtr(v.SampleTime.CivilTime.Date.Day),
		SampleTimeCivilTimeDateMonth:   omitnull.FromPtr(v.SampleTime.CivilTime.Date.Month),
		SampleTimeCivilTimeDateYear:    omitnull.FromPtr(v.SampleTime.CivilTime.Date.Year),
		SampleTimeCivilTimeTimeHours:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Hours),
		SampleTimeCivilTimeTimeMinutes: omitnull.FromPtr(v.SampleTime.CivilTime.Time.Minutes),
		SampleTimeCivilTimeTimeNanos:   omitnull.FromPtr(v.SampleTime.CivilTime.Time.Nanos),
		SampleTimeCivilTimeTimeSeconds: omitnull.FromPtr(v.SampleTime.CivilTime.Time.Seconds),
		SampleTimePhysicalTimeNS:       f1,
		SampleTimePhysicalTime:         f2,
		SampleTimeUtcOffsetNS:          f3,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleWeightMeasurements(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.WeightMeasurements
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
	if _, err := models.HealthWeightMeasurements.Insert(&models.HealthWeightMeasurementSetter{
		RecordID:                       omit.From(recordID),
		Notes:                          omitnull.FromPtr(v.Notes),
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
		Kilograms:                      div1000Decimal(v.WeightGrams),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleWeightMeasurementsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.WeightMeasurementsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthWeightMeasurementsAggregates.Insert(&models.HealthWeightMeasurementsAggregateSetter{
		RecordID:       omit.From(recordID),
		WeightGramsAvg: omitnull.FromPtr(v.WeightGramsAvg),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}
