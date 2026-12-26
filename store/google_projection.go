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
	"github.com/walnuts1018/health-connect/store/models"
)

func InsertGoogleProjection(ctx context.Context, tx bob.Executor, table string, recordID int64, raw json.RawMessage) error {
	switch table {
	case "weight_measurements":
		var value struct {
			Notes      *string `json:"notes"`
			SampleTime struct {
				CivilTime struct {
					Date struct {
						Day   *int32 `json:"day"`
						Month *int32 `json:"month"`
						Year  *int32 `json:"year"`
					} `json:"date"`
					Time struct {
						Hours   *int32 `json:"hours"`
						Minutes *int32 `json:"minutes"`
						Nanos   *int32 `json:"nanos"`
						Seconds *int32 `json:"seconds"`
					} `json:"time"`
				} `json:"civilTime"`
				PhysicalTime *string `json:"physicalTime"`
				UtcOffset    *string `json:"utcOffset"`
			} `json:"sampleTime"`
			WeightGrams *decimal.Decimal `json:"weightGrams"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return err
		}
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
		var utcOffsetNS omitnull.Val[decimal.Decimal]
		if value.SampleTime.UtcOffset != nil {
			seconds, ok := strings.CutSuffix(*value.SampleTime.UtcOffset, "s")
			if !ok {
				return errors.New("invalid UTC offset")
			}
			offset, err := decimal.NewFromString(seconds)
			if err != nil {
				return err
			}
			utcOffsetNS = omitnull.From(offset.Mul(decimal.NewFromInt(1_000_000_000)))
		} else {
			utcOffsetNS = omitnull.FromPtr((*decimal.Decimal)(nil))
		}
		var kilograms omitnull.Val[decimal.Decimal]
		if value.WeightGrams != nil {
			kilograms = omitnull.From(value.WeightGrams.Div(decimal.NewFromInt(1_000)))
		} else {
			kilograms = omitnull.FromPtr((*decimal.Decimal)(nil))
		}
		_, err := models.HealthWeightMeasurements.Insert(&models.HealthWeightMeasurementSetter{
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
	default:
		return errors.New("unsupported Google projection table: " + strconv.Quote(table))
	}
}
