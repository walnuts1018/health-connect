package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) GoogleDataSource(ctx context.Context, limit int, offset int) ([]*model.GoogleDataSource, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthGoogleDataSources.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthGoogleDataSources.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.GoogleDataSource, len(rows))
	for i, row := range rows {
		out[i] = &model.GoogleDataSource{
			RecordID:                     int64StrPtr(row.RecordID),
			ApplicationGoogleWebClientID: nullStrPtr(row.ApplicationGoogleWebClientID),
			ApplicationPackageName:       nullStrPtr(row.ApplicationPackageName),
			ApplicationWebClientID:       nullStrPtr(row.ApplicationWebClientID),
			DeviceDisplayName:            nullStrPtr(row.DeviceDisplayName),
			DeviceFormFactor:             nullStrPtr(row.DeviceFormFactor),
			DeviceManufacturer:           nullStrPtr(row.DeviceManufacturer),
			Platform:                     nullStrPtr(row.Platform),
			RecordingMethod:              nullStrPtr(row.RecordingMethod),
			Kind:                         strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) GoogleIdentity(ctx context.Context, limit int, offset int) ([]*model.GoogleIdentity, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthGoogleIdentities.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthGoogleIdentities.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.GoogleIdentity, len(rows))
	for i, row := range rows {
		out[i] = &model.GoogleIdentity{
			RecordID: int64StrPtr(row.RecordID),
			Name:     nullStrPtr(row.Name),
			Kind:     strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) GoogleIrnProfile(ctx context.Context, limit int, offset int) ([]*model.GoogleIrnProfile, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthGoogleIrnProfiles.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthGoogleIrnProfiles.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.GoogleIrnProfile, len(rows))
	for i, row := range rows {
		out[i] = &model.GoogleIrnProfile{
			RecordID:         int64StrPtr(row.RecordID),
			EnrollmentStatus: nullBoolPtr(row.EnrollmentStatus),
			Name:             nullStrPtr(row.Name),
			OnboardingStatus: nullBoolPtr(row.OnboardingStatus),
			UpdateTimeNs:     nullInt16Ptr(row.UpdateTimeNS),
			UpdateTime:       nullTimeStrPtr(row.UpdateTime),
			Kind:             strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) GooglePairedDevice(ctx context.Context, limit int, offset int) ([]*model.GooglePairedDevice, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthGooglePairedDevices.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthGooglePairedDevices.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.GooglePairedDevice, len(rows))
	for i, row := range rows {
		out[i] = &model.GooglePairedDevice{
			RecordID:       int64StrPtr(row.RecordID),
			BatteryLevel:   nullInt32Ptr(row.BatteryLevel),
			BatteryStatus:  nullStrPtr(row.BatteryStatus),
			DeviceType:     nullStrPtr(row.DeviceType),
			DeviceVersion:  nullStrPtr(row.DeviceVersion),
			LastSyncTimeNs: nullInt16Ptr(row.LastSyncTimeNS),
			LastSyncTime:   nullTimeStrPtr(row.LastSyncTime),
			Name:           nullStrPtr(row.Name),
			Kind:           strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) GooglePairedDeviceFeatures(ctx context.Context, limit int, offset int) ([]*model.GooglePairedDeviceFeatures, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthGooglePairedDeviceFeatures.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthGooglePairedDeviceFeatures.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.OrderBy(models.HealthGooglePairedDeviceFeatures.Columns.RecordID).Asc(),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.GooglePairedDeviceFeatures, len(rows))
	for i, row := range rows {
		out[i] = &model.GooglePairedDeviceFeatures{
			RecordID: int64StrPtr(row.RecordID),
			Ord0:     int64StrPtr(row.Ord0),
			Value:    nullStrPtr(row.Value),
		}
	}
	return out, nil
}

func (r *Resolver) GoogleProfile(ctx context.Context, limit int, offset int) ([]*model.GoogleProfile, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthGoogleProfiles.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthGoogleProfiles.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.GoogleProfile, len(rows))
	for i, row := range rows {
		out[i] = &model.GoogleProfile{
			RecordID:                            int64StrPtr(row.RecordID),
			Age:                                 nullInt32Ptr(row.Age),
			AutoRunningStrideLengthMm:           nullInt32Ptr(row.AutoRunningStrideLengthMM),
			AutoWalkingStrideLengthMm:           nullInt32Ptr(row.AutoWalkingStrideLengthMM),
			MembershipStartDateDay:              nullInt32Ptr(row.MembershipStartDateDay),
			MembershipStartDateMonth:            nullInt32Ptr(row.MembershipStartDateMonth),
			MembershipStartDateYear:             nullInt32Ptr(row.MembershipStartDateYear),
			Name:                                nullStrPtr(row.Name),
			UserConfiguredRunningStrideLengthMm: nullInt32Ptr(row.UserConfiguredRunningStrideLengthMM),
			UserConfiguredWalkingStrideLengthMm: nullInt32Ptr(row.UserConfiguredWalkingStrideLengthMM),
			Kind:                                strPtr(row.Kind),
		}
	}
	return out, nil
}

func (r *Resolver) GoogleSettings(ctx context.Context, limit int, offset int) ([]*model.GoogleSettings, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthGoogleSettings.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthGoogleSettings.Columns.RecordID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.GoogleSettings, len(rows))
	for i, row := range rows {
		out[i] = &model.GoogleSettings{
			RecordID:                int64StrPtr(row.RecordID),
			AutoStrideEnabled:       nullBoolPtr(row.AutoStrideEnabled),
			DistanceUnit:            nullStrPtr(row.DistanceUnit),
			FoodLanguageCode:        nullStrPtr(row.FoodLanguageCode),
			GlucoseUnit:             nullStrPtr(row.GlucoseUnit),
			HeightUnit:              nullStrPtr(row.HeightUnit),
			LanguageLocale:          nullStrPtr(row.LanguageLocale),
			Name:                    nullStrPtr(row.Name),
			StrideLengthRunningType: nullStrPtr(row.StrideLengthRunningType),
			StrideLengthWalkingType: nullStrPtr(row.StrideLengthWalkingType),
			SwimUnit:                nullStrPtr(row.SwimUnit),
			TemperatureUnit:         nullStrPtr(row.TemperatureUnit),
			TimeZone:                nullStrPtr(row.TimeZone),
			UtcOffsetNs:             nullDecimalStrPtr(row.UtcOffsetNS),
			WaterUnit:               nullStrPtr(row.WaterUnit),
			WeightUnit:              nullStrPtr(row.WeightUnit),
			Kind:                    strPtr(row.Kind),
		}
	}
	return out, nil
}
