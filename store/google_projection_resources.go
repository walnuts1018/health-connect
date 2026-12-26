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

func insertGoogleGoogleProfile(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.GoogleProfile
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthGoogleProfiles.Insert(&models.HealthGoogleProfileSetter{
		RecordID:                            omit.From(recordID),
		Age:                                 omitnull.FromPtr(v.Age),
		AutoRunningStrideLengthMM:           omitnull.FromPtr(v.AutoRunningStrideLengthMm),
		AutoWalkingStrideLengthMM:           omitnull.FromPtr(v.AutoWalkingStrideLengthMm),
		MembershipStartDateDay:              omitnull.FromPtr(v.MembershipStartDate.Day),
		MembershipStartDateMonth:            omitnull.FromPtr(v.MembershipStartDate.Month),
		MembershipStartDateYear:             omitnull.FromPtr(v.MembershipStartDate.Year),
		Name:                                omitnull.FromPtr(v.Name),
		UserConfiguredRunningStrideLengthMM: omitnull.FromPtr(v.UserConfiguredRunningStrideLengthMm),
		UserConfiguredWalkingStrideLengthMM: omitnull.FromPtr(v.UserConfiguredWalkingStrideLengthMm),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleGoogleIdentity(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.GoogleIdentity
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthGoogleIdentities.Insert(&models.HealthGoogleIdentitySetter{
		RecordID:     omit.From(recordID),
		HealthUserID: omitnull.FromPtr(v.HealthUserId),
		LegacyUserID: omitnull.FromPtr(v.LegacyUserId),
		Name:         omitnull.FromPtr(v.Name),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleGoogleSettings(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.GoogleSettings
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseDurationNS(v.UtcOffset)
	if err != nil {
		return err
	}
	if _, err := models.HealthGoogleSettings.Insert(&models.HealthGoogleSettingSetter{
		RecordID:                omit.From(recordID),
		AutoStrideEnabled:       omitnull.FromPtr(v.AutoStrideEnabled),
		DistanceUnit:            omitnull.FromPtr(v.DistanceUnit),
		FoodLanguageCode:        omitnull.FromPtr(v.FoodLanguageCode),
		GlucoseUnit:             omitnull.FromPtr(v.GlucoseUnit),
		HeightUnit:              omitnull.FromPtr(v.HeightUnit),
		LanguageLocale:          omitnull.FromPtr(v.LanguageLocale),
		Name:                    omitnull.FromPtr(v.Name),
		StrideLengthRunningType: omitnull.FromPtr(v.StrideLengthRunningType),
		StrideLengthWalkingType: omitnull.FromPtr(v.StrideLengthWalkingType),
		SwimUnit:                omitnull.FromPtr(v.SwimUnit),
		TemperatureUnit:         omitnull.FromPtr(v.TemperatureUnit),
		TimeZone:                omitnull.FromPtr(v.TimeZone),
		UtcOffsetNS:             f0,
		WaterUnit:               omitnull.FromPtr(v.WaterUnit),
		WeightUnit:              omitnull.FromPtr(v.WeightUnit),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleGooglePairedDevice(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.GooglePairedDevice
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.LastSyncTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.LastSyncTime)
	if err != nil {
		return err
	}
	if _, err := models.HealthGooglePairedDevices.Insert(&models.HealthGooglePairedDeviceSetter{
		RecordID:       omit.From(recordID),
		BatteryLevel:   omitnull.FromPtr(v.BatteryLevel),
		BatteryStatus:  omitnull.FromPtr(v.BatteryStatus),
		DeviceType:     omitnull.FromPtr(v.DeviceType),
		DeviceVersion:  omitnull.FromPtr(v.DeviceVersion),
		LastSyncTimeNS: f0,
		LastSyncTime:   f1,
		MacAddress:     omitnull.FromPtr(v.MacAddress),
		Name:           omitnull.FromPtr(v.Name),
	}).One(ctx, tx); err != nil {
		return err
	}
	{
		var batch []bob.Mod[*dialect.InsertQuery]
		for i0, e0 := range v.Features {
			batch = append(batch, &models.HealthGooglePairedDeviceFeatureSetter{
				RecordID: omit.From(recordID),
				Ord0:     omit.From(int64(i0)),
				Value:    omitnull.FromPtr(e0),
			})
		}
		if err := insertBatch(ctx, tx, batch, func(ctx context.Context, tx bob.Executor, chunk []bob.Mod[*dialect.InsertQuery]) error {
			_, err := models.HealthGooglePairedDeviceFeatures.Insert(chunk...).Exec(ctx, tx)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertGoogleGoogleIrnProfile(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.GoogleIrnProfile
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	f0, err := parseTimeNS(v.UpdateTime)
	if err != nil {
		return err
	}
	f1, err := parseTime(v.UpdateTime)
	if err != nil {
		return err
	}
	if _, err := models.HealthGoogleIrnProfiles.Insert(&models.HealthGoogleIrnProfileSetter{
		RecordID:         omit.From(recordID),
		EnrollmentStatus: omitnull.FromPtr(v.EnrollmentStatus),
		Name:             omitnull.FromPtr(v.Name),
		OnboardingStatus: omitnull.FromPtr(v.OnboardingStatus),
		UpdateTimeNS:     f0,
		UpdateTime:       f1,
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}

func insertGoogleGoogleDataSource(ctx context.Context, tx bob.Executor, recordID int64, raw json.RawMessage) error {
	var v google.GoogleDataSource
	if err := decodeStrict(raw, &v); err != nil {
		return err
	}
	if _, err := models.HealthGoogleDataSources.Insert(&models.HealthGoogleDataSourceSetter{
		RecordID:                     omit.From(recordID),
		ApplicationGoogleWebClientID: omitnull.FromPtr(v.Application.GoogleWebClientId),
		ApplicationPackageName:       omitnull.FromPtr(v.Application.PackageName),
		ApplicationWebClientID:       omitnull.FromPtr(v.Application.WebClientId),
		DeviceDisplayName:            omitnull.FromPtr(v.Device.DisplayName),
		DeviceFormFactor:             omitnull.FromPtr(v.Device.FormFactor),
		DeviceManufacturer:           omitnull.FromPtr(v.Device.Manufacturer),
		Platform:                     omitnull.FromPtr(v.Platform),
		RecordingMethod:              omitnull.FromPtr(v.RecordingMethod),
	}).One(ctx, tx); err != nil {
		return err
	}
	return nil
}
