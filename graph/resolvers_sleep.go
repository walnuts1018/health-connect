package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) DailyOxygenSaturation(ctx context.Context, limit int, offset int) ([]*model.DailyOxygenSaturation, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailyOxygenSaturations.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailyOxygenSaturations.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailyOxygenSaturation, len(rows))
	for i, row := range rows {
		out[i] = &model.DailyOxygenSaturation{
			RecordID:                    int64StrPtr(row.RecordID),
			AveragePercentage:           nullDecimalStrPtr(row.AveragePercentage),
			DateDay:                     nullInt32Ptr(row.DateDay),
			DateMonth:                   nullInt32Ptr(row.DateMonth),
			DateYear:                    nullInt32Ptr(row.DateYear),
			LowerBoundPercentage:        nullDecimalStrPtr(row.LowerBoundPercentage),
			StandardDeviationPercentage: nullDecimalStrPtr(row.StandardDeviationPercentage),
			UpperBoundPercentage:        nullDecimalStrPtr(row.UpperBoundPercentage),
			Kind:                        strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) DailyRespiratoryRates(ctx context.Context, limit int, offset int) ([]*model.DailyRespiratoryRates, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailyRespiratoryRates.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailyRespiratoryRates.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailyRespiratoryRates, len(rows))
	for i, row := range rows {
		out[i] = &model.DailyRespiratoryRates{
			RecordID:         int64StrPtr(row.RecordID),
			BreathsPerMinute: nullDecimalStrPtr(row.BreathsPerMinute),
			DateDay:          nullInt32Ptr(row.DateDay),
			DateMonth:        nullInt32Ptr(row.DateMonth),
			DateYear:         nullInt32Ptr(row.DateYear),
			Kind:             strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) DailySleepTemperatures(ctx context.Context, limit int, offset int) ([]*model.DailySleepTemperatures, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthDailySleepTemperatures.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthDailySleepTemperatures.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.DailySleepTemperatures, len(rows))
	for i, row := range rows {
		out[i] = &model.DailySleepTemperatures{
			RecordID:                        int64StrPtr(row.RecordID),
			BaselineTemperatureCelsius:      nullDecimalStrPtr(row.BaselineTemperatureCelsius),
			DateDay:                         nullInt32Ptr(row.DateDay),
			DateMonth:                       nullInt32Ptr(row.DateMonth),
			DateYear:                        nullInt32Ptr(row.DateYear),
			NightlyTemperatureCelsius:       nullDecimalStrPtr(row.NightlyTemperatureCelsius),
			RelativeNightlyStddev30dCelsius: nullDecimalStrPtr(row.RelativeNightlyStddev30dCelsius),
			Kind:                            strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) OxygenSaturationMeasurements(ctx context.Context, limit int, offset int) ([]*model.OxygenSaturationMeasurements, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthOxygenSaturationMeasurements.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthOxygenSaturationMeasurements.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.OxygenSaturationMeasurements, len(rows))
	for i, row := range rows {
		out[i] = &model.OxygenSaturationMeasurements{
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

func (r *Resolver) SkinTemperatureSamples(ctx context.Context, limit int, offset int) ([]*model.SkinTemperatureSamples, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSkinTemperatureSamples.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSkinTemperatureSamples.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SkinTemperatureSamples, len(rows))
	for i, row := range rows {
		out[i] = &model.SkinTemperatureSamples{
			RecordID:                       int64StrPtr(row.RecordID),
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

func (r *Resolver) SkinTemperatureSamplesSensorData(ctx context.Context, limit int, offset int) ([]*model.SkinTemperatureSamplesSensorData, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSkinTemperatureSamplesSensorData.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSkinTemperatureSamplesSensorData.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthSkinTemperatureSamplesSensorData.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SkinTemperatureSamplesSensorData, len(rows))
	for i, row := range rows {
		out[i] = &model.SkinTemperatureSamplesSensorData{
			RecordID:                    int64StrPtr(row.RecordID),
			Ord0:                        int64StrPtr(row.Ord0),
			MetadataMeasurementLocation: nullStrPtr(row.MetadataMeasurementLocation),
			MetadataMeasurementState:    nullStrPtr(row.MetadataMeasurementState),
			MetadataSensorType:          nullStrPtr(row.MetadataSensorType),
			TemperatureCelsius:          nullDecimalStrPtr(row.TemperatureCelsius),
		}
	}
	return out, nil
}

func (r *Resolver) SleepRespiratoryRateSummaries(ctx context.Context, limit int, offset int) ([]*model.SleepRespiratoryRateSummaries, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSleepRespiratoryRateSummaries.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSleepRespiratoryRateSummaries.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SleepRespiratoryRateSummaries, len(rows))
	for i, row := range rows {
		out[i] = &model.SleepRespiratoryRateSummaries{
			RecordID:                         int64StrPtr(row.RecordID),
			DeepSleepStatsBreathsPerMinute:   nullDecimalStrPtr(row.DeepSleepStatsBreathsPerMinute),
			DeepSleepStatsSignalToNoise:      nullDecimalStrPtr(row.DeepSleepStatsSignalToNoise),
			DeepSleepStatsStandardDeviation:  nullDecimalStrPtr(row.DeepSleepStatsStandardDeviation),
			FullSleepStatsBreathsPerMinute:   nullDecimalStrPtr(row.FullSleepStatsBreathsPerMinute),
			FullSleepStatsSignalToNoise:      nullDecimalStrPtr(row.FullSleepStatsSignalToNoise),
			FullSleepStatsStandardDeviation:  nullDecimalStrPtr(row.FullSleepStatsStandardDeviation),
			LightSleepStatsBreathsPerMinute:  nullDecimalStrPtr(row.LightSleepStatsBreathsPerMinute),
			LightSleepStatsSignalToNoise:     nullDecimalStrPtr(row.LightSleepStatsSignalToNoise),
			LightSleepStatsStandardDeviation: nullDecimalStrPtr(row.LightSleepStatsStandardDeviation),
			RemSleepStatsBreathsPerMinute:    nullDecimalStrPtr(row.RemSleepStatsBreathsPerMinute),
			RemSleepStatsSignalToNoise:       nullDecimalStrPtr(row.RemSleepStatsSignalToNoise),
			RemSleepStatsStandardDeviation:   nullDecimalStrPtr(row.RemSleepStatsStandardDeviation),
			SampleTimeCivilTimeDateDay:       nullInt32Ptr(row.SampleTimeCivilTimeDateDay),
			SampleTimeCivilTimeDateMonth:     nullInt32Ptr(row.SampleTimeCivilTimeDateMonth),
			SampleTimeCivilTimeDateYear:      nullInt32Ptr(row.SampleTimeCivilTimeDateYear),
			SampleTimeCivilTimeTimeHours:     nullInt32Ptr(row.SampleTimeCivilTimeTimeHours),
			SampleTimeCivilTimeTimeMinutes:   nullInt32Ptr(row.SampleTimeCivilTimeTimeMinutes),
			SampleTimeCivilTimeTimeNanos:     nullInt32Ptr(row.SampleTimeCivilTimeTimeNanos),
			SampleTimeCivilTimeTimeSeconds:   nullInt32Ptr(row.SampleTimeCivilTimeTimeSeconds),
			SampleTimePhysicalTimeNs:         nullInt16Ptr(row.SampleTimePhysicalTimeNS),
			SampleTimePhysicalTime:           nullTimeStrPtr(row.SampleTimePhysicalTime),
			SampleTimeUtcOffsetNs:            nullDecimalStrPtr(row.SampleTimeUtcOffsetNS),
			Kind:                             strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) SleepSessions(ctx context.Context, limit int, offset int) ([]*model.SleepSessions, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSleepSessions.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSleepSessions.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SleepSessions, len(rows))
	for i, row := range rows {
		out[i] = &model.SleepSessions{
			RecordID:                          int64StrPtr(row.RecordID),
			CreateTimeNs:                      nullInt16Ptr(row.CreateTimeNS),
			CreateTime:                        nullTimeStrPtr(row.CreateTime),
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
			MetadataExternalID:                nullStrPtr(row.MetadataExternalID),
			MetadataMainSleep:                 nullBoolPtr(row.MetadataMainSleep),
			MetadataManuallyEdited:            nullBoolPtr(row.MetadataManuallyEdited),
			MetadataNap:                       nullBoolPtr(row.MetadataNap),
			MetadataProcessed:                 nullBoolPtr(row.MetadataProcessed),
			MetadataStagesStatus:              nullStrPtr(row.MetadataStagesStatus),
			SummaryMinutesAfterWakeUp:         nullInt64StrPtr(row.SummaryMinutesAfterWakeUp),
			SummaryMinutesAsleep:              nullInt64StrPtr(row.SummaryMinutesAsleep),
			SummaryMinutesAwake:               nullInt64StrPtr(row.SummaryMinutesAwake),
			SummaryMinutesInSleepPeriod:       nullInt64StrPtr(row.SummaryMinutesInSleepPeriod),
			SummaryMinutesToFallAsleep:        nullInt64StrPtr(row.SummaryMinutesToFallAsleep),
			Type:                              nullStrPtr(row.Type),
			UpdateTimeNs:                      nullInt16Ptr(row.UpdateTimeNS),
			UpdateTime:                        nullTimeStrPtr(row.UpdateTime),
			Kind:                              strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) SleepSessionsOutOfBedSegments(ctx context.Context, limit int, offset int) ([]*model.SleepSessionsOutOfBedSegments, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSleepSessionsOutOfBedSegments.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSleepSessionsOutOfBedSegments.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthSleepSessionsOutOfBedSegments.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SleepSessionsOutOfBedSegments, len(rows))
	for i, row := range rows {
		out[i] = &model.SleepSessionsOutOfBedSegments{
			RecordID:         int64StrPtr(row.RecordID),
			Ord0:             int64StrPtr(row.Ord0),
			EndTimeNs:        nullInt16Ptr(row.EndTimeNS),
			EndTime:          nullTimeStrPtr(row.EndTime),
			EndUtcOffsetNs:   nullDecimalStrPtr(row.EndUtcOffsetNS),
			StartTimeNs:      nullInt16Ptr(row.StartTimeNS),
			StartTime:        nullTimeStrPtr(row.StartTime),
			StartUtcOffsetNs: nullDecimalStrPtr(row.StartUtcOffsetNS),
		}
	}
	return out, nil
}

func (r *Resolver) SleepSessionsShortAwakenings(ctx context.Context, limit int, offset int) ([]*model.SleepSessionsShortAwakenings, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSleepSessionsShortAwakenings.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSleepSessionsShortAwakenings.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthSleepSessionsShortAwakenings.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SleepSessionsShortAwakenings, len(rows))
	for i, row := range rows {
		out[i] = &model.SleepSessionsShortAwakenings{
			RecordID:         int64StrPtr(row.RecordID),
			Ord0:             int64StrPtr(row.Ord0),
			CreateTimeNs:     nullInt16Ptr(row.CreateTimeNS),
			CreateTime:       nullTimeStrPtr(row.CreateTime),
			EndTimeNs:        nullInt16Ptr(row.EndTimeNS),
			EndTime:          nullTimeStrPtr(row.EndTime),
			EndUtcOffsetNs:   nullDecimalStrPtr(row.EndUtcOffsetNS),
			StartTimeNs:      nullInt16Ptr(row.StartTimeNS),
			StartTime:        nullTimeStrPtr(row.StartTime),
			StartUtcOffsetNs: nullDecimalStrPtr(row.StartUtcOffsetNS),
			Type:             nullStrPtr(row.Type),
			UpdateTimeNs:     nullInt16Ptr(row.UpdateTimeNS),
			UpdateTime:       nullTimeStrPtr(row.UpdateTime),
		}
	}
	return out, nil
}

func (r *Resolver) SleepSessionsStages(ctx context.Context, limit int, offset int) ([]*model.SleepSessionsStages, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSleepSessionsStages.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSleepSessionsStages.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthSleepSessionsStages.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SleepSessionsStages, len(rows))
	for i, row := range rows {
		out[i] = &model.SleepSessionsStages{
			RecordID:         int64StrPtr(row.RecordID),
			Ord0:             int64StrPtr(row.Ord0),
			CreateTimeNs:     nullInt16Ptr(row.CreateTimeNS),
			CreateTime:       nullTimeStrPtr(row.CreateTime),
			EndTimeNs:        nullInt16Ptr(row.EndTimeNS),
			EndTime:          nullTimeStrPtr(row.EndTime),
			EndUtcOffsetNs:   nullDecimalStrPtr(row.EndUtcOffsetNS),
			StartTimeNs:      nullInt16Ptr(row.StartTimeNS),
			StartTime:        nullTimeStrPtr(row.StartTime),
			StartUtcOffsetNs: nullDecimalStrPtr(row.StartUtcOffsetNS),
			Type:             nullStrPtr(row.Type),
			UpdateTimeNs:     nullInt16Ptr(row.UpdateTimeNS),
			UpdateTime:       nullTimeStrPtr(row.UpdateTime),
		}
	}
	return out, nil
}

func (r *Resolver) SleepSessionsSummaryStagesSummary(ctx context.Context, limit int, offset int) ([]*model.SleepSessionsSummaryStagesSummary, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthSleepSessionsSummaryStagesSummaries.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthSleepSessionsSummaryStagesSummaries.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthSleepSessionsSummaryStagesSummaries.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.SleepSessionsSummaryStagesSummary, len(rows))
	for i, row := range rows {
		out[i] = &model.SleepSessionsSummaryStagesSummary{
			RecordID: int64StrPtr(row.RecordID),
			Ord0:     int64StrPtr(row.Ord0),
			Count:    nullInt64StrPtr(row.Count),
			Minutes:  nullInt64StrPtr(row.Minutes),
			Type:     nullStrPtr(row.Type),
		}
	}
	return out, nil
}
