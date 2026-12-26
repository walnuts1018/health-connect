package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) BloodGlucoseMeasurements(ctx context.Context, limit int, offset int) ([]*model.BloodGlucoseMeasurements, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthBloodGlucoseMeasurements.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthBloodGlucoseMeasurements.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.BloodGlucoseMeasurements, len(rows))
	for i, row := range rows {
		out[i] = &model.BloodGlucoseMeasurements{
			RecordID:                           int64StrPtr(row.RecordID),
			BloodGlucoseMilligramsPerDeciliter: nullDecimalStrPtr(row.BloodGlucoseMilligramsPerDeciliter),
			MealType:                           nullStrPtr(row.MealType),
			MeasurementSource:                  nullStrPtr(row.MeasurementSource),
			MeasurementTiming:                  nullStrPtr(row.MeasurementTiming),
			Notes:                              nullStrPtr(row.Notes),
			SampleTimeCivilTimeDateDay:         nullInt32Ptr(row.SampleTimeCivilTimeDateDay),
			SampleTimeCivilTimeDateMonth:       nullInt32Ptr(row.SampleTimeCivilTimeDateMonth),
			SampleTimeCivilTimeDateYear:        nullInt32Ptr(row.SampleTimeCivilTimeDateYear),
			SampleTimeCivilTimeTimeHours:       nullInt32Ptr(row.SampleTimeCivilTimeTimeHours),
			SampleTimeCivilTimeTimeMinutes:     nullInt32Ptr(row.SampleTimeCivilTimeTimeMinutes),
			SampleTimeCivilTimeTimeNanos:       nullInt32Ptr(row.SampleTimeCivilTimeTimeNanos),
			SampleTimeCivilTimeTimeSeconds:     nullInt32Ptr(row.SampleTimeCivilTimeTimeSeconds),
			SampleTimePhysicalTimeNs:           nullInt16Ptr(row.SampleTimePhysicalTimeNS),
			SampleTimePhysicalTime:             nullTimeStrPtr(row.SampleTimePhysicalTime),
			SampleTimeUtcOffsetNs:              nullDecimalStrPtr(row.SampleTimeUtcOffsetNS),
			Specimen:                           nullStrPtr(row.Specimen),
			Kind:                               strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) BloodGlucoseMeasurementsAggregates(ctx context.Context, limit int, offset int) ([]*model.BloodGlucoseMeasurementsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthBloodGlucoseMeasurementsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthBloodGlucoseMeasurementsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.BloodGlucoseMeasurementsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.BloodGlucoseMeasurementsAggregates{
			RecordID:                              int64StrPtr(row.RecordID),
			BloodGlucoseMilligramsPerDeciliterAvg: nullDecimalStrPtr(row.BloodGlucoseMilligramsPerDeciliterAvg),
			Kind:                                  strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) BodyFatMeasurements(ctx context.Context, limit int, offset int) ([]*model.BodyFatMeasurements, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthBodyFatMeasurements.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthBodyFatMeasurements.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.BodyFatMeasurements, len(rows))
	for i, row := range rows {
		out[i] = &model.BodyFatMeasurements{
			RecordID:                       int64StrPtr(row.RecordID),
			Percentage:                     nullDecimalStrPtr(row.Percentage),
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

func (r *Resolver) BodyFatMeasurementsAggregates(ctx context.Context, limit int, offset int) ([]*model.BodyFatMeasurementsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthBodyFatMeasurementsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthBodyFatMeasurementsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.BodyFatMeasurementsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.BodyFatMeasurementsAggregates{
			RecordID:             int64StrPtr(row.RecordID),
			BodyFatPercentageAvg: nullDecimalStrPtr(row.BodyFatPercentageAvg),
			Kind:                 strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) BodyTemperatureMeasurements(ctx context.Context, limit int, offset int) ([]*model.BodyTemperatureMeasurements, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthBodyTemperatureMeasurements.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthBodyTemperatureMeasurements.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthBodyTemperatureMeasurements.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.BodyTemperatureMeasurements, len(rows))
	for i, row := range rows {
		out[i] = &model.BodyTemperatureMeasurements{
			RecordID:                       int64StrPtr(row.RecordID),
			ID:                             nullStrPtr(row.ID),
			MeasurementLocation:            nullStrPtr(row.MeasurementLocation),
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
			TemperatureCelsius:             nullDecimalStrPtr(row.TemperatureCelsius),
			Kind:                           strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) BodyTemperatureMeasurementsAggregates(ctx context.Context, limit int, offset int) ([]*model.BodyTemperatureMeasurementsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthBodyTemperatureMeasurementsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthBodyTemperatureMeasurementsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.BodyTemperatureMeasurementsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.BodyTemperatureMeasurementsAggregates{
			RecordID:              int64StrPtr(row.RecordID),
			TemperatureCelsiusAvg: nullDecimalStrPtr(row.TemperatureCelsiusAvg),
			TemperatureCelsiusMax: nullDecimalStrPtr(row.TemperatureCelsiusMax),
			TemperatureCelsiusMin: nullDecimalStrPtr(row.TemperatureCelsiusMin),
			Kind:                  strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) HeightMeasurements(ctx context.Context, limit int, offset int) ([]*model.HeightMeasurements, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeightMeasurements.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeightMeasurements.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeightMeasurements, len(rows))
	for i, row := range rows {
		out[i] = &model.HeightMeasurements{
			RecordID:                       int64StrPtr(row.RecordID),
			Meters:                         nullDecimalStrPtr(row.Meters),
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

func (r *Resolver) WeightMeasurements(ctx context.Context, limit int, offset int) ([]*model.WeightMeasurements, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWeightMeasurements.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWeightMeasurements.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WeightMeasurements, len(rows))
	for i, row := range rows {
		out[i] = &model.WeightMeasurements{
			RecordID:                       int64StrPtr(row.RecordID),
			Notes:                          nullStrPtr(row.Notes),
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
			Kilograms:                      nullDecimalStrPtr(row.Kilograms),
			Kind:                           strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) WeightMeasurementsAggregates(ctx context.Context, limit int, offset int) ([]*model.WeightMeasurementsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthWeightMeasurementsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthWeightMeasurementsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.WeightMeasurementsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.WeightMeasurementsAggregates{
			RecordID:       int64StrPtr(row.RecordID),
			WeightGramsAvg: nullDecimalStrPtr(row.WeightGramsAvg),
			Kind:           strPtr(row.Kind),
		}
	}
	return out, nil
}
