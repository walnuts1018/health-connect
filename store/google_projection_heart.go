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

func insertGoogleHeartRateZoneEnergyAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeartRateZoneEnergyAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthHeartRateZoneEnergyAggregates.Insert(&models.HealthHeartRateZoneEnergyAggregateSetter{
		RecordID: omit.From(recordID),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.CaloriesInHeartRateZones {
			batch = append(batch, &models.HealthHeartRateZoneEnergyAggregatesCaloriesInHeartRateZoneSetter{
				RecordID:      omit.From(recordID),
				Ord0:          omit.From(int64(i0)),
				HeartRateZone: omitnull.FromPtr(e0.HeartRateZone),
				Kcal:          omitnull.FromPtr(e0.Kcal),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthHeartRateZoneEnergyAggregatesCaloriesInHeartRateZones.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleDailyHeartRateVariability(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DailyHeartRateVariability
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.NonRemHeartRateBeatsPerMinute)
	if err != nil {
		return err
	}
	if _, err := models.HealthDailyHeartRateVariabilities.Insert(&models.HealthDailyHeartRateVariabilitySetter{
		RecordID:                                omit.From(recordID),
		AverageHeartRateVariabilityMilliseconds: omitnull.FromPtr(v.AverageHeartRateVariabilityMilliseconds),
		DateDay:                                 omitnull.FromPtr(v.Date.Day),
		DateMonth:                               omitnull.FromPtr(v.Date.Month),
		DateYear:                                omitnull.FromPtr(v.Date.Year),
		DeepSleepRootMeanSquareOfSuccessiveDifference298F5964C: omitnull.FromPtr(v.DeepSleepRootMeanSquareOfSuccessiveDifferencesMilliseconds),
		Entropy:                       omitnull.FromPtr(v.Entropy),
		NonRemHeartRateBeatsPerMinute: f0,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleDailyHeartRateZoneSets(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DailyHeartRateZoneSets
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthDailyHeartRateZoneSets.Insert(&models.HealthDailyHeartRateZoneSetSetter{
		RecordID:  omit.From(recordID),
		DateDay:   omitnull.FromPtr(v.Date.Day),
		DateMonth: omitnull.FromPtr(v.Date.Month),
		DateYear:  omitnull.FromPtr(v.Date.Year),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.HeartRateZones {
			f0, err := parseInt64(e0.MaxBeatsPerMinute)
			if err != nil {
				return err
			}
			f1, err := parseInt64(e0.MinBeatsPerMinute)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthDailyHeartRateZoneSetsHeartRateZoneSetter{
				RecordID:          omit.From(recordID),
				Ord0:              omit.From(int64(i0)),
				HeartRateZoneType: omitnull.FromPtr(e0.HeartRateZoneType),
				MaxBeatsPerMinute: f0,
				MinBeatsPerMinute: f1,
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthDailyHeartRateZoneSetsHeartRateZones.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleDailyRestingHeartRates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.DailyRestingHeartRates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.BeatsPerMinute)
	if err != nil {
		return err
	}
	if _, err := models.HealthDailyRestingHeartRates.Insert(&models.HealthDailyRestingHeartRateSetter{
		RecordID:       omit.From(recordID),
		BeatsPerMinute: f0,
		DailyRestingHeartRateMetadataCalculationMethod: omitnull.FromPtr(v.DailyRestingHeartRateMetadata.CalculationMethod),
		DateDay:   omitnull.FromPtr(v.Date.Day),
		DateMonth: omitnull.FromPtr(v.Date.Month),
		DateYear:  omitnull.FromPtr(v.Date.Year),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleElectrocardiograms(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.Electrocardiograms
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.BeatsPerMinuteAvg)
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
	if _, err := models.HealthElectrocardiograms.Insert(&models.HealthElectrocardiogramSetter{
		RecordID:                          omit.From(recordID),
		BeatsPerMinuteAvg:                 f0,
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
		LeadNumber:                        omitnull.FromPtr(v.LeadNumber),
		MedicalDeviceInfoAlgorithmVersion: omitnull.FromPtr(v.MedicalDeviceInfo.AlgorithmVersion),
		MedicalDeviceInfoDeviceModel:      omitnull.FromPtr(v.MedicalDeviceInfo.DeviceModel),
		MedicalDeviceInfoFeatureVersion:   omitnull.FromPtr(v.MedicalDeviceInfo.FeatureVersion),
		MedicalDeviceInfoFirmwareVersion:  omitnull.FromPtr(v.MedicalDeviceInfo.FirmwareVersion),
		MedicalDeviceInfoServiceVersion:   omitnull.FromPtr(v.MedicalDeviceInfo.ServiceVersion),
		MillivoltsScalingFactor:           omitnull.FromPtr(v.MillivoltsScalingFactor),
		ResultClassification:              omitnull.FromPtr(v.ResultClassification),
		SamplingFrequencyHertz:            omitnull.FromPtr(v.SamplingFrequencyHertz),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.WaveformSamples {
			batch = append(batch, &models.HealthElectrocardiogramsWaveformSampleSetter{
				RecordID: omit.From(recordID),
				Ord0:     omit.From(int64(i0)),
				Value:    omitnull.FromPtr(e0),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthElectrocardiogramsWaveformSamples.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleHeartRates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeartRates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseInt64(v.BeatsPerMinute)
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
	if _, err := models.HealthHeartRates.Insert(&models.HealthHeartRateSetter{
		RecordID:                       omit.From(recordID),
		BeatsPerMinute:                 f0,
		MetadataMotionContext:          omitnull.FromPtr(v.Metadata.MotionContext),
		MetadataSensorLocation:         omitnull.FromPtr(v.Metadata.SensorLocation),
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

func insertGoogleHeartRatesAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeartRatesAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthHeartRatesAggregates.Insert(&models.HealthHeartRatesAggregateSetter{
		RecordID:          omit.From(recordID),
		BeatsPerMinuteAvg: omitnull.FromPtr(v.BeatsPerMinuteAvg),
		BeatsPerMinuteMax: omitnull.FromPtr(v.BeatsPerMinuteMax),
		BeatsPerMinuteMin: omitnull.FromPtr(v.BeatsPerMinuteMin),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleHeartRateVariability(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeartRateVariability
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
	if _, err := models.HealthHeartRateVariabilities.Insert(&models.HealthHeartRateVariabilitySetter{
		RecordID:                   omit.From(recordID),
		MetadataHighFrequencyPower: omitnull.FromPtr(v.Metadata.HighFrequencyPower),
		MetadataLowFrequencyPower:  omitnull.FromPtr(v.Metadata.LowFrequencyPower),
		RootMeanSquareOfSuccessiveDifferencesMilliseconds: omitnull.FromPtr(v.RootMeanSquareOfSuccessiveDifferencesMilliseconds),
		SampleTimeCivilTimeDateDay:                        omitnull.FromPtr(v.SampleTime.CivilTime.Date.Day),
		SampleTimeCivilTimeDateMonth:                      omitnull.FromPtr(v.SampleTime.CivilTime.Date.Month),
		SampleTimeCivilTimeDateYear:                       omitnull.FromPtr(v.SampleTime.CivilTime.Date.Year),
		SampleTimeCivilTimeTimeHours:                      omitnull.FromPtr(v.SampleTime.CivilTime.Time.Hours),
		SampleTimeCivilTimeTimeMinutes:                    omitnull.FromPtr(v.SampleTime.CivilTime.Time.Minutes),
		SampleTimeCivilTimeTimeNanos:                      omitnull.FromPtr(v.SampleTime.CivilTime.Time.Nanos),
		SampleTimeCivilTimeTimeSeconds:                    omitnull.FromPtr(v.SampleTime.CivilTime.Time.Seconds),
		SampleTimePhysicalTimeNS:                          f0,
		SampleTimePhysicalTime:                            f1,
		SampleTimeUtcOffsetNS:                             f2,
		StandardDeviationMilliseconds:                     omitnull.FromPtr(v.StandardDeviationMilliseconds),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleIrregularRhythmNotifications(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.IrregularRhythmNotifications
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
	if _, err := models.HealthIrregularRhythmNotifications.Insert(&models.HealthIrregularRhythmNotificationSetter{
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
		MedicalDeviceInfoAlgorithmVersion: omitnull.FromPtr(v.MedicalDeviceInfo.AlgorithmVersion),
		MedicalDeviceInfoDeviceModel:      omitnull.FromPtr(v.MedicalDeviceInfo.DeviceModel),
		MedicalDeviceInfoFeatureVersion:   omitnull.FromPtr(v.MedicalDeviceInfo.FeatureVersion),
		MedicalDeviceInfoFirmwareVersion:  omitnull.FromPtr(v.MedicalDeviceInfo.FirmwareVersion),
		MedicalDeviceInfoServiceVersion:   omitnull.FromPtr(v.MedicalDeviceInfo.ServiceVersion),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.AlertWindows {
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
			batch = append(batch, &models.HealthIrregularRhythmNotificationsAlertWindowSetter{
				RecordID:                  omit.From(recordID),
				Ord0:                      omit.From(int64(i0)),
				CivilEndTimeDateDay:       omitnull.FromPtr(e0.CivilEndTime.Date.Day),
				CivilEndTimeDateMonth:     omitnull.FromPtr(e0.CivilEndTime.Date.Month),
				CivilEndTimeDateYear:      omitnull.FromPtr(e0.CivilEndTime.Date.Year),
				CivilEndTimeTimeHours:     omitnull.FromPtr(e0.CivilEndTime.Time.Hours),
				CivilEndTimeTimeMinutes:   omitnull.FromPtr(e0.CivilEndTime.Time.Minutes),
				CivilEndTimeTimeNanos:     omitnull.FromPtr(e0.CivilEndTime.Time.Nanos),
				CivilEndTimeTimeSeconds:   omitnull.FromPtr(e0.CivilEndTime.Time.Seconds),
				CivilStartTimeDateDay:     omitnull.FromPtr(e0.CivilStartTime.Date.Day),
				CivilStartTimeDateMonth:   omitnull.FromPtr(e0.CivilStartTime.Date.Month),
				CivilStartTimeDateYear:    omitnull.FromPtr(e0.CivilStartTime.Date.Year),
				CivilStartTimeTimeHours:   omitnull.FromPtr(e0.CivilStartTime.Time.Hours),
				CivilStartTimeTimeMinutes: omitnull.FromPtr(e0.CivilStartTime.Time.Minutes),
				CivilStartTimeTimeNanos:   omitnull.FromPtr(e0.CivilStartTime.Time.Nanos),
				CivilStartTimeTimeSeconds: omitnull.FromPtr(e0.CivilStartTime.Time.Seconds),
				EndTimeNS:                 f0,
				EndTime:                   f1,
				EndUtcOffsetNS:            f2,
				Positive:                  omitnull.FromPtr(e0.Positive),
				StartTimeNS:               f3,
				StartTime:                 f4,
				StartUtcOffsetNS:          f5,
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthIrregularRhythmNotificationsAlertWindows.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.AlertWindows {
			for i1, e1 := range e0.HeartBeats {
				f0, err := parseTimeNS(e1.PhysicalTime)
				if err != nil {
					return err
				}
				f1, err := parseTime(e1.PhysicalTime)
				if err != nil {
					return err
				}
				f2, err := parseDurationNS(e1.UtcOffset)
				if err != nil {
					return err
				}
				batch = append(batch, &models.HealthIrregularRhythmNotificationsAlertWindowsHeartBeatSetter{
					RecordID:             omit.From(recordID),
					Ord0:                 omit.From(int64(i0)),
					Ord1:                 omit.From(int64(i1)),
					BeatsPerMinute:       omitnull.FromPtr(e1.BeatsPerMinute),
					CivilTimeDateDay:     omitnull.FromPtr(e1.CivilTime.Date.Day),
					CivilTimeDateMonth:   omitnull.FromPtr(e1.CivilTime.Date.Month),
					CivilTimeDateYear:    omitnull.FromPtr(e1.CivilTime.Date.Year),
					CivilTimeTimeHours:   omitnull.FromPtr(e1.CivilTime.Time.Hours),
					CivilTimeTimeMinutes: omitnull.FromPtr(e1.CivilTime.Time.Minutes),
					CivilTimeTimeNanos:   omitnull.FromPtr(e1.CivilTime.Time.Nanos),
					CivilTimeTimeSeconds: omitnull.FromPtr(e1.CivilTime.Time.Seconds),
					PhysicalTimeNS:       f0,
					PhysicalTime:         f1,
					UtcOffsetNS:          f2,
				})
			}
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthIrregularRhythmNotificationsAlertWindowsHeartBeats.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleHeartRateZoneDurations(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeartRateZoneDurations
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
	if _, err := models.HealthHeartRateZoneDurations.Insert(&models.HealthHeartRateZoneDurationSetter{
		RecordID:                          omit.From(recordID),
		HeartRateZoneType:                 omitnull.FromPtr(v.HeartRateZoneType),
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

func insertGoogleHeartRateZoneDurationsAggregates(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeartRateZoneDurationsAggregates
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthHeartRateZoneDurationsAggregates.Insert(&models.HealthHeartRateZoneDurationsAggregateSetter{
		RecordID: omit.From(recordID),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.TimeInHeartRateZones {
			f0, err := parseDurationNS(e0.Duration)
			if err != nil {
				return err
			}
			batch = append(batch, &models.HealthHeartRateZoneDurationsAggregatesTimeInHeartRateZoneSetter{
				RecordID:      omit.From(recordID),
				Ord0:          omit.From(int64(i0)),
				DurationNS:    f0,
				HeartRateZone: omitnull.FromPtr(e0.HeartRateZone),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthHeartRateZoneDurationsAggregatesTimeInHeartRateZones.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleHeartRateVariabilityPersonalRanges(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.HeartRateVariabilityPersonalRanges
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthHeartRateVariabilityPersonalRanges.Insert(&models.HealthHeartRateVariabilityPersonalRangeSetter{
		RecordID: omit.From(recordID),
		AverageHeartRateVariabilityMillisecondsMax: omitnull.FromPtr(v.AverageHeartRateVariabilityMillisecondsMax),
		AverageHeartRateVariabilityMillisecondsMin: omitnull.FromPtr(v.AverageHeartRateVariabilityMillisecondsMin),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleRestingHeartRatePersonalRanges(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.RestingHeartRatePersonalRanges
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthRestingHeartRatePersonalRanges.Insert(&models.HealthRestingHeartRatePersonalRangeSetter{
		RecordID:          omit.From(recordID),
		BeatsPerMinuteMax: omitnull.FromPtr(v.BeatsPerMinuteMax),
		BeatsPerMinuteMin: omitnull.FromPtr(v.BeatsPerMinuteMin),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}
