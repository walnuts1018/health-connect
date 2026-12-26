package store

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/shopspring/decimal"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
)

func InsertGoogleProjection(ctx context.Context, tx bob.Executor, table string, recordID int64, raw json.RawMessage) error {
	switch table {
	case "weight_measurements":
		var value google.WeightMeasurements
		if err := json.Unmarshal(raw, &value); err != nil {
			return err
		}
		return insertWeightMeasurement(ctx, tx, recordID, value)
	default:
		return errors.New("unsupported Google projection table: " + strconv.Quote(table))
	}
}

func insertWeightMeasurement(ctx context.Context, tx bob.Executor, recordID int64, value google.WeightMeasurements) error {
	physicalTime := omitnull.FromPtr((*time.Time)(nil))
	physicalTimeNS := omitnull.FromPtr((*int16)(nil))
	if value.SampleTime.PhysicalTime != nil {
		parsed, err := time.Parse(time.RFC3339Nano, *value.SampleTime.PhysicalTime)
		if err != nil {
			return err
		}
		physicalTime = omitnull.From(parsed.Truncate(time.Microsecond))
		remainder := int16(parsed.Nanosecond() % 1_000)
		physicalTimeNS = omitnull.From(remainder)
	}
	utcOffsetNS, err := utcOffsetNanoseconds(value.SampleTime.UtcOffset)
	if err != nil {
		return err
	}
	kilograms := omitnull.FromPtr((*decimal.Decimal)(nil))
	if value.WeightGrams != nil {
		kilograms = omitnull.From(value.WeightGrams.Div(decimal.NewFromInt(1_000)))
	}
	_, err = models.HealthWeightMeasurements.Insert(&models.HealthWeightMeasurementSetter{
		RecordID:                       omit.From(recordID),
		Notes:                          omitnull.FromPtr(value.Notes),
		SampleTimeCivilTimeDateDay:     omitnull.FromPtr(value.SampleTime.CivilTime.Date.Day),
		SampleTimeCivilTimeDateMonth:   omitnull.FromPtr(value.SampleTime.CivilTime.Date.Month),
		SampleTimeCivilTimeDateYear:    omitnull.FromPtr(value.SampleTime.CivilTime.Date.Year),
		SampleTimeCivilTimeTimeHours:   omitnull.FromPtr(value.SampleTime.CivilTime.Time.Hours),
		SampleTimeCivilTimeTimeMinutes: omitnull.FromPtr(value.SampleTime.CivilTime.Time.Minutes),
		SampleTimeCivilTimeTimeNanos:   omitnull.FromPtr(value.SampleTime.CivilTime.Time.Nanos),
		SampleTimeCivilTimeTimeSeconds: omitnull.FromPtr(value.SampleTime.CivilTime.Time.Seconds),
		SampleTimePhysicalTimeNS:       physicalTimeNS,
		SampleTimePhysicalTime:         physicalTime,
		SampleTimeUtcOffsetNS:          utcOffsetNS,
		Kilograms:                      kilograms,
	}).One(ctx, tx)
	return err
}

func utcOffsetNanoseconds(value *string) (omitnull.Val[decimal.Decimal], error) {
	if value == nil {
		return omitnull.FromPtr((*decimal.Decimal)(nil)), nil
	}
	seconds, ok := strings.CutSuffix(*value, "s")
	if !ok {
		return omitnull.Val[decimal.Decimal]{}, errors.New("invalid UTC offset")
	}
	offset, err := decimal.NewFromString(seconds)
	if err != nil {
		return omitnull.Val[decimal.Decimal]{}, err
	}
	return omitnull.From(offset.Mul(decimal.NewFromInt(1_000_000_000))), nil
}
