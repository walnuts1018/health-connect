package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) DailyHeartRateVariability(ctx context.Context, limit int, offset int) ([]*model.DailyHeartRateVariability, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailyHeartRateVariabilities.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailyHeartRateVariabilities.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailyHeartRateVariability, len(rows))
	for i, row := range rows {
		out[i] = &model.DailyHeartRateVariability{
			RecordID:                                int64StrPtr(row.RecordID),
			AverageHeartRateVariabilityMilliseconds: nullDecimalStrPtr(row.AverageHeartRateVariabilityMilliseconds),
			DateDay:                                 nullInt32Ptr(row.DateDay),
			DateMonth:                               nullInt32Ptr(row.DateMonth),
			DateYear:                                nullInt32Ptr(row.DateYear),
			DeepSleepRootMeanSquareOfSuccessiveDifference298f5964c: nullDecimalStrPtr(row.DeepSleepRootMeanSquareOfSuccessiveDifference298F5964C),
			Entropy:                       nullDecimalStrPtr(row.Entropy),
			NonRemHeartRateBeatsPerMinute: nullInt64StrPtr(row.NonRemHeartRateBeatsPerMinute),
			Kind:                          strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) DailyHeartRateZoneSets(ctx context.Context, limit int, offset int) ([]*model.DailyHeartRateZoneSets, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailyHeartRateZoneSets.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailyHeartRateZoneSets.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailyHeartRateZoneSets, len(rows))
	for i, row := range rows {
		out[i] = &model.DailyHeartRateZoneSets{
			RecordID:  int64StrPtr(row.RecordID),
			DateDay:   nullInt32Ptr(row.DateDay),
			DateMonth: nullInt32Ptr(row.DateMonth),
			DateYear:  nullInt32Ptr(row.DateYear),
			Kind:      strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) DailyHeartRateZoneSetsHeartRateZones(ctx context.Context, limit int, offset int) ([]*model.DailyHeartRateZoneSetsHeartRateZones, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailyHeartRateZoneSetsHeartRateZones.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailyHeartRateZoneSetsHeartRateZones.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthDailyHeartRateZoneSetsHeartRateZones.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailyHeartRateZoneSetsHeartRateZones, len(rows))
	for i, row := range rows {
		out[i] = &model.DailyHeartRateZoneSetsHeartRateZones{
			RecordID:          int64StrPtr(row.RecordID),
			Ord0:              int64StrPtr(row.Ord0),
			HeartRateZoneType: nullStrPtr(row.HeartRateZoneType),
			MaxBeatsPerMinute: nullInt64StrPtr(row.MaxBeatsPerMinute),
			MinBeatsPerMinute: nullInt64StrPtr(row.MinBeatsPerMinute),
		}
	}
	return out, nil
}

func (r *Resolver) DailyRestingHeartRates(ctx context.Context, limit int, offset int) ([]*model.DailyRestingHeartRates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailyRestingHeartRates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailyRestingHeartRates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailyRestingHeartRates, len(rows))
	for i, row := range rows {
		out[i] = &model.DailyRestingHeartRates{
			RecordID:       int64StrPtr(row.RecordID),
			BeatsPerMinute: nullInt64StrPtr(row.BeatsPerMinute),
			DailyRestingHeartRateMetadataCalculationMethod: nullStrPtr(row.DailyRestingHeartRateMetadataCalculationMethod),
			DateDay:   nullInt32Ptr(row.DateDay),
			DateMonth: nullInt32Ptr(row.DateMonth),
			DateYear:  nullInt32Ptr(row.DateYear),
			Kind:      strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) Electrocardiograms(ctx context.Context, limit int, offset int) ([]*model.Electrocardiograms, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthElectrocardiograms.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthElectrocardiograms.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.Electrocardiograms, len(rows))
	for i, row := range rows {
		out[i] = &model.Electrocardiograms{
			RecordID:                          int64StrPtr(row.RecordID),
			BeatsPerMinuteAvg:                 nullInt64StrPtr(row.BeatsPerMinuteAvg),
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
			LeadNumber:                        nullInt32Ptr(row.LeadNumber),
			MedicalDeviceInfoAlgorithmVersion: nullStrPtr(row.MedicalDeviceInfoAlgorithmVersion),
			MedicalDeviceInfoDeviceModel:      nullStrPtr(row.MedicalDeviceInfoDeviceModel),
			MedicalDeviceInfoFeatureVersion:   nullStrPtr(row.MedicalDeviceInfoFeatureVersion),
			MedicalDeviceInfoFirmwareVersion:  nullStrPtr(row.MedicalDeviceInfoFirmwareVersion),
			MedicalDeviceInfoServiceVersion:   nullStrPtr(row.MedicalDeviceInfoServiceVersion),
			MillivoltsScalingFactor:           nullInt32Ptr(row.MillivoltsScalingFactor),
			ResultClassification:              nullStrPtr(row.ResultClassification),
			SamplingFrequencyHertz:            nullInt32Ptr(row.SamplingFrequencyHertz),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) ElectrocardiogramsWaveformSamples(ctx context.Context, limit int, offset int) ([]*model.ElectrocardiogramsWaveformSamples, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthElectrocardiogramsWaveformSamples.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthElectrocardiogramsWaveformSamples.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthElectrocardiogramsWaveformSamples.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.ElectrocardiogramsWaveformSamples, len(rows))
	for i, row := range rows {
		out[i] = &model.ElectrocardiogramsWaveformSamples{
			RecordID: int64StrPtr(row.RecordID),
			Ord0:     int64StrPtr(row.Ord0),
			Value:    nullInt32Ptr(row.Value),
		}
	}
	return out, nil
}

func (r *Resolver) HeartRateVariability(ctx context.Context, limit int, offset int) ([]*model.HeartRateVariability, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRateVariabilities.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRateVariabilities.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRateVariability, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRateVariability{
			RecordID:                   int64StrPtr(row.RecordID),
			MetadataHighFrequencyPower: nullDecimalStrPtr(row.MetadataHighFrequencyPower),
			MetadataLowFrequencyPower:  nullDecimalStrPtr(row.MetadataLowFrequencyPower),
			RootMeanSquareOfSuccessiveDifferencesMilliseconds: nullDecimalStrPtr(row.RootMeanSquareOfSuccessiveDifferencesMilliseconds),
			SampleTimeCivilTimeDateDay:                        nullInt32Ptr(row.SampleTimeCivilTimeDateDay),
			SampleTimeCivilTimeDateMonth:                      nullInt32Ptr(row.SampleTimeCivilTimeDateMonth),
			SampleTimeCivilTimeDateYear:                       nullInt32Ptr(row.SampleTimeCivilTimeDateYear),
			SampleTimeCivilTimeTimeHours:                      nullInt32Ptr(row.SampleTimeCivilTimeTimeHours),
			SampleTimeCivilTimeTimeMinutes:                    nullInt32Ptr(row.SampleTimeCivilTimeTimeMinutes),
			SampleTimeCivilTimeTimeNanos:                      nullInt32Ptr(row.SampleTimeCivilTimeTimeNanos),
			SampleTimeCivilTimeTimeSeconds:                    nullInt32Ptr(row.SampleTimeCivilTimeTimeSeconds),
			SampleTimePhysicalTimeNs:                          nullInt16Ptr(row.SampleTimePhysicalTimeNS),
			SampleTimePhysicalTime:                            nullTimeStrPtr(row.SampleTimePhysicalTime),
			SampleTimeUtcOffsetNs:                             nullDecimalStrPtr(row.SampleTimeUtcOffsetNS),
			StandardDeviationMilliseconds:                     nullDecimalStrPtr(row.StandardDeviationMilliseconds),
			Kind:                                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) HeartRateVariabilityPersonalRanges(ctx context.Context, limit int, offset int) ([]*model.HeartRateVariabilityPersonalRanges, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRateVariabilityPersonalRanges.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRateVariabilityPersonalRanges.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRateVariabilityPersonalRanges, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRateVariabilityPersonalRanges{
			RecordID: int64StrPtr(row.RecordID),
			AverageHeartRateVariabilityMillisecondsMax: nullDecimalStrPtr(row.AverageHeartRateVariabilityMillisecondsMax),
			AverageHeartRateVariabilityMillisecondsMin: nullDecimalStrPtr(row.AverageHeartRateVariabilityMillisecondsMin),
			Kind: strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) HeartRateZoneDurations(ctx context.Context, limit int, offset int) ([]*model.HeartRateZoneDurations, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRateZoneDurations.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRateZoneDurations.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRateZoneDurations, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRateZoneDurations{
			RecordID:                          int64StrPtr(row.RecordID),
			HeartRateZoneType:                 nullStrPtr(row.HeartRateZoneType),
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

func (r *Resolver) HeartRateZoneDurationsAggregates(ctx context.Context, limit int, offset int) ([]*model.HeartRateZoneDurationsAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRateZoneDurationsAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRateZoneDurationsAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRateZoneDurationsAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRateZoneDurationsAggregates{
			RecordID: int64StrPtr(row.RecordID),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) HeartRateZoneDurationsAggregatesTimeInHeartRateZones(ctx context.Context, limit int, offset int) ([]*model.HeartRateZoneDurationsAggregatesTimeInHeartRateZones, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRateZoneDurationsAggregatesTimeInHeartRateZones.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRateZoneDurationsAggregatesTimeInHeartRateZones.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthHeartRateZoneDurationsAggregatesTimeInHeartRateZones.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRateZoneDurationsAggregatesTimeInHeartRateZones, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRateZoneDurationsAggregatesTimeInHeartRateZones{
			RecordID:      int64StrPtr(row.RecordID),
			Ord0:          int64StrPtr(row.Ord0),
			DurationNs:    nullDecimalStrPtr(row.DurationNS),
			HeartRateZone: nullStrPtr(row.HeartRateZone),
		}
	}
	return out, nil
}

func (r *Resolver) HeartRateZoneEnergyAggregates(ctx context.Context, limit int, offset int) ([]*model.HeartRateZoneEnergyAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRateZoneEnergyAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRateZoneEnergyAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRateZoneEnergyAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRateZoneEnergyAggregates{
			RecordID: int64StrPtr(row.RecordID),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) HeartRateZoneEnergyAggregatesCaloriesInHeartRateZones(ctx context.Context, limit int, offset int) ([]*model.HeartRateZoneEnergyAggregatesCaloriesInHeartRateZones, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRateZoneEnergyAggregatesCaloriesInHeartRateZones.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRateZoneEnergyAggregatesCaloriesInHeartRateZones.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthHeartRateZoneEnergyAggregatesCaloriesInHeartRateZones.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRateZoneEnergyAggregatesCaloriesInHeartRateZones, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRateZoneEnergyAggregatesCaloriesInHeartRateZones{
			RecordID:      int64StrPtr(row.RecordID),
			Ord0:          int64StrPtr(row.Ord0),
			HeartRateZone: nullStrPtr(row.HeartRateZone),
			Kcal:          nullDecimalStrPtr(row.Kcal),
		}
	}
	return out, nil
}

func (r *Resolver) HeartRates(ctx context.Context, limit int, offset int) ([]*model.HeartRates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRates, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRates{
			RecordID:                       int64StrPtr(row.RecordID),
			BeatsPerMinute:                 nullInt64StrPtr(row.BeatsPerMinute),
			MetadataMotionContext:          nullStrPtr(row.MetadataMotionContext),
			MetadataSensorLocation:         nullStrPtr(row.MetadataSensorLocation),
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

func (r *Resolver) LatestHeartRate(ctx context.Context) (*model.HeartRates, error) {
	rows, err := models.HealthHeartRates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Where(models.HealthHeartRates.Columns.SampleTimePhysicalTime.IsNotNull()),
		sm.Where(models.HealthHeartRates.Columns.BeatsPerMinute.IsNotNull()),
		sm.OrderBy(models.HealthHeartRates.Columns.SampleTimePhysicalTime).Desc().NullsLast(),
		sm.OrderBy(models.HealthHeartRates.Columns.RecordID).Desc(),
		sm.Limit(1),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	if len(rows) == 0 {
		return nil, nil
	}
	row := rows[0]
	return &model.HeartRates{
		RecordID:                       int64StrPtr(row.RecordID),
		BeatsPerMinute:                 nullInt64StrPtr(row.BeatsPerMinute),
		MetadataMotionContext:          nullStrPtr(row.MetadataMotionContext),
		MetadataSensorLocation:         nullStrPtr(row.MetadataSensorLocation),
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
	}, nil
}

func (r *Resolver) HeartRatesAggregates(ctx context.Context, limit int, offset int) ([]*model.HeartRatesAggregates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthHeartRatesAggregates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthHeartRatesAggregates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.HeartRatesAggregates, len(rows))
	for i, row := range rows {
		out[i] = &model.HeartRatesAggregates{
			RecordID:          int64StrPtr(row.RecordID),
			BeatsPerMinuteAvg: nullDecimalStrPtr(row.BeatsPerMinuteAvg),
			BeatsPerMinuteMax: nullDecimalStrPtr(row.BeatsPerMinuteMax),
			BeatsPerMinuteMin: nullDecimalStrPtr(row.BeatsPerMinuteMin),
			Kind:              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) IrregularRhythmNotifications(ctx context.Context, limit int, offset int) ([]*model.IrregularRhythmNotifications, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthIrregularRhythmNotifications.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthIrregularRhythmNotifications.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.IrregularRhythmNotifications, len(rows))
	for i, row := range rows {
		out[i] = &model.IrregularRhythmNotifications{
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
			MedicalDeviceInfoAlgorithmVersion: nullStrPtr(row.MedicalDeviceInfoAlgorithmVersion),
			MedicalDeviceInfoDeviceModel:      nullStrPtr(row.MedicalDeviceInfoDeviceModel),
			MedicalDeviceInfoFeatureVersion:   nullStrPtr(row.MedicalDeviceInfoFeatureVersion),
			MedicalDeviceInfoFirmwareVersion:  nullStrPtr(row.MedicalDeviceInfoFirmwareVersion),
			MedicalDeviceInfoServiceVersion:   nullStrPtr(row.MedicalDeviceInfoServiceVersion),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) IrregularRhythmNotificationsAlertWindowsHeartBeats(ctx context.Context, limit int, offset int) ([]*model.IrregularRhythmNotificationsAlertWindowsHeartBeats, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthIrregularRhythmNotificationsAlertWindowsHeartBeats.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthIrregularRhythmNotificationsAlertWindowsHeartBeats.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthIrregularRhythmNotificationsAlertWindowsHeartBeats.Columns.RecordID).Asc(),
		sm.OrderBy(models.HealthIrregularRhythmNotificationsAlertWindowsHeartBeats.Columns.Ord0).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.IrregularRhythmNotificationsAlertWindowsHeartBeats, len(rows))
	for i, row := range rows {
		out[i] = &model.IrregularRhythmNotificationsAlertWindowsHeartBeats{
			RecordID:             int64StrPtr(row.RecordID),
			Ord0:                 int64StrPtr(row.Ord0),
			Ord1:                 int64StrPtr(row.Ord1),
			BeatsPerMinute:       nullInt32Ptr(row.BeatsPerMinute),
			CivilTimeDateDay:     nullInt32Ptr(row.CivilTimeDateDay),
			CivilTimeDateMonth:   nullInt32Ptr(row.CivilTimeDateMonth),
			CivilTimeDateYear:    nullInt32Ptr(row.CivilTimeDateYear),
			CivilTimeTimeHours:   nullInt32Ptr(row.CivilTimeTimeHours),
			CivilTimeTimeMinutes: nullInt32Ptr(row.CivilTimeTimeMinutes),
			CivilTimeTimeNanos:   nullInt32Ptr(row.CivilTimeTimeNanos),
			CivilTimeTimeSeconds: nullInt32Ptr(row.CivilTimeTimeSeconds),
			PhysicalTimeNs:       nullInt16Ptr(row.PhysicalTimeNS),
			PhysicalTime:         nullTimeStrPtr(row.PhysicalTime),
			UtcOffsetNs:          nullDecimalStrPtr(row.UtcOffsetNS),
		}
	}
	return out, nil
}

func (r *Resolver) IrregularRhythmNotificationsAlertWindowsModel(ctx context.Context, limit int, offset int) ([]*model.IrregularRhythmNotificationsAlertWindowsModel, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthIrregularRhythmNotificationsAlertWindows.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthIrregularRhythmNotificationsAlertWindows.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthIrregularRhythmNotificationsAlertWindows.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.IrregularRhythmNotificationsAlertWindowsModel, len(rows))
	for i, row := range rows {
		out[i] = &model.IrregularRhythmNotificationsAlertWindowsModel{
			RecordID:                  int64StrPtr(row.RecordID),
			Ord0:                      int64StrPtr(row.Ord0),
			CivilEndTimeDateDay:       nullInt32Ptr(row.CivilEndTimeDateDay),
			CivilEndTimeDateMonth:     nullInt32Ptr(row.CivilEndTimeDateMonth),
			CivilEndTimeDateYear:      nullInt32Ptr(row.CivilEndTimeDateYear),
			CivilEndTimeTimeHours:     nullInt32Ptr(row.CivilEndTimeTimeHours),
			CivilEndTimeTimeMinutes:   nullInt32Ptr(row.CivilEndTimeTimeMinutes),
			CivilEndTimeTimeNanos:     nullInt32Ptr(row.CivilEndTimeTimeNanos),
			CivilEndTimeTimeSeconds:   nullInt32Ptr(row.CivilEndTimeTimeSeconds),
			CivilStartTimeDateDay:     nullInt32Ptr(row.CivilStartTimeDateDay),
			CivilStartTimeDateMonth:   nullInt32Ptr(row.CivilStartTimeDateMonth),
			CivilStartTimeDateYear:    nullInt32Ptr(row.CivilStartTimeDateYear),
			CivilStartTimeTimeHours:   nullInt32Ptr(row.CivilStartTimeTimeHours),
			CivilStartTimeTimeMinutes: nullInt32Ptr(row.CivilStartTimeTimeMinutes),
			CivilStartTimeTimeNanos:   nullInt32Ptr(row.CivilStartTimeTimeNanos),
			CivilStartTimeTimeSeconds: nullInt32Ptr(row.CivilStartTimeTimeSeconds),
			EndTimeNs:                 nullInt16Ptr(row.EndTimeNS),
			EndTime:                   nullTimeStrPtr(row.EndTime),
			EndUtcOffsetNs:            nullDecimalStrPtr(row.EndUtcOffsetNS),
			Positive:                  nullBoolPtr(row.Positive),
			StartTimeNs:               nullInt16Ptr(row.StartTimeNS),
			StartTime:                 nullTimeStrPtr(row.StartTime),
			StartUtcOffsetNs:          nullDecimalStrPtr(row.StartUtcOffsetNS),
		}
	}
	return out, nil
}

func (r *Resolver) RestingHeartRatePersonalRanges(ctx context.Context, limit int, offset int) ([]*model.RestingHeartRatePersonalRanges, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthRestingHeartRatePersonalRanges.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthRestingHeartRatePersonalRanges.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.RestingHeartRatePersonalRanges, len(rows))
	for i, row := range rows {
		out[i] = &model.RestingHeartRatePersonalRanges{
			RecordID:          int64StrPtr(row.RecordID),
			BeatsPerMinuteMax: nullDecimalStrPtr(row.BeatsPerMinuteMax),
			BeatsPerMinuteMin: nullDecimalStrPtr(row.BeatsPerMinuteMin),
			Kind:              strPtr(row.Kind),
		}
	}
	return out, nil
}
