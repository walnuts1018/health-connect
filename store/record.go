package store

import (
	"context"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/domain"
	"github.com/walnuts1018/health-connect/store/models"
)

func split(t *time.Time) (omitnull.Val[time.Time], omitnull.Val[int16]) {
	if t == nil {
		return omitnull.Val[time.Time]{}, omitnull.Val[int16]{}
	}
	return omitnull.From(t.Truncate(time.Microsecond)), omitnull.From(int16(t.Nanosecond() % 1000))
}
func InsertRecord(ctx context.Context, tx bob.Executor, r domain.Record) error {
	s := &models.HealthRecordSetter{ID: omit.From(r.ID), Kind: omit.From(r.Kind), TemporalKind: omit.From(r.TemporalKind), OriginID: omitnull.FromPtr(r.OriginID), ObservedDate: omitnull.FromPtr(r.ObservedDate), StartOffsetNS: omitnull.FromPtr(r.Start.OffsetNS), EndOffsetNS: omitnull.FromPtr(r.End.OffsetNS)}
	s.StartAt, s.StartSubmicrosecondNS = split(r.Start.Physical)
	s.EndAt, s.EndSubmicrosecondNS = split(r.End.Physical)
	s.CivilStartAt, s.CivilStartSubmicrosecondNS = split(r.Start.Civil)
	s.CivilEndAt, s.CivilEndSubmicrosecondNS = split(r.End.Civil)
	_, err := models.HealthRecords.Insert(s).One(ctx, tx)
	return err
}
