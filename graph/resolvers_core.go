package graph

import (
	"context"
	"errors"

	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/graph/model"
	"github.com/walnuts1018/health-connect/store/models"
)

func (r *Resolver) Origins(ctx context.Context, limit int, offset int) ([]*model.Origins, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthOrigins.Query(
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.Origins, len(rows))
	for i, row := range rows {
		out[i] = &model.Origins{
			ID:                 int64StrPtr(row.ID),
			ProviderAccountID:  int64StrPtr(row.ProviderAccountID),
			Platform:           nullStrPtr(row.Platform),
			RecordingMethod:    nullStrPtr(row.RecordingMethod),
			AppIdentifier:      nullStrPtr(row.AppIdentifier),
			DeviceManufacturer: nullStrPtr(row.DeviceManufacturer),
			DeviceDisplayName:  nullStrPtr(row.DeviceDisplayName),
			DeviceFormFactor:   nullStrPtr(row.DeviceFormFactor),
		}
	}
	return out, nil
}

func (r *Resolver) Records(ctx context.Context, limit int, offset int) ([]*model.Records, error) {
	if err := validatePage(limit, offset); err != nil {
		return nil, err
	}
	rows, err := models.HealthRecords.Query(
		sm.InnerJoin(models.IngestRecords.NameAsExpr()).On(models.IngestRecords.Columns.ID.EQ(models.HealthRecords.Columns.ID)),
		sm.Where(models.IngestRecords.Columns.AbsentSince.IsNull()),
		sm.Limit(limit),
		sm.Offset(offset),
	).All(ctx, r.DB)
	if err != nil {
		return nil, errors.New("query failed")
	}
	out := make([]*model.Records, len(rows))
	for i, row := range rows {
		out[i] = &model.Records{
			ID:                         int64StrPtr(row.ID),
			Kind:                       strPtr(row.Kind),
			OriginID:                   nullInt64StrPtr(row.OriginID),
			TemporalKind:               strPtr(row.TemporalKind),
			StartAt:                    nullTimeStrPtr(row.StartAt),
			EndAt:                      nullTimeStrPtr(row.EndAt),
			StartSubmicrosecondNs:      nullInt16Ptr(row.StartSubmicrosecondNS),
			EndSubmicrosecondNs:        nullInt16Ptr(row.EndSubmicrosecondNS),
			StartOffsetNs:              nullInt64StrPtr(row.StartOffsetNS),
			EndOffsetNs:                nullInt64StrPtr(row.EndOffsetNS),
			CivilStartAt:               nullTimeStrPtr(row.CivilStartAt),
			CivilEndAt:                 nullTimeStrPtr(row.CivilEndAt),
			CivilStartSubmicrosecondNs: nullInt16Ptr(row.CivilStartSubmicrosecondNS),
			CivilEndSubmicrosecondNs:   nullInt16Ptr(row.CivilEndSubmicrosecondNS),
			ObservedDate:               nullTimeStrPtr(row.ObservedDate),
		}
	}
	return out, nil
}
