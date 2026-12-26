package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/aarondl/opt/omitnull"
	"github.com/shopspring/decimal"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql/dialect"
)

const insertBatchSize = 500

func decodeStrict(raw json.RawMessage, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func parseTime(value *string) (omitnull.Val[time.Time], error) {
	if value == nil {
		return omitnull.Val[time.Time]{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *value)
	if err != nil {
		return omitnull.Val[time.Time]{}, err
	}
	return omitnull.From(parsed.Truncate(time.Microsecond)), nil
}

func parseTimeNS(value *string) (omitnull.Val[int16], error) {
	if value == nil {
		return omitnull.Val[int16]{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *value)
	if err != nil {
		return omitnull.Val[int16]{}, err
	}
	return omitnull.From(int16(parsed.Nanosecond() % 1_000)), nil
}

func parseDurationNS(value *string) (omitnull.Val[decimal.Decimal], error) {
	if value == nil {
		return omitnull.Val[decimal.Decimal]{}, nil
	}
	seconds, ok := strings.CutSuffix(*value, "s")
	if !ok {
		return omitnull.Val[decimal.Decimal]{}, errors.New("invalid duration")
	}
	parsed, err := decimal.NewFromString(seconds)
	if err != nil {
		return omitnull.Val[decimal.Decimal]{}, err
	}
	return omitnull.From(parsed.Mul(decimal.NewFromInt(1_000_000_000))), nil
}

func parseInt32(value *json.Number) (omitnull.Val[int32], error) {
	if value == nil {
		return omitnull.Val[int32]{}, nil
	}
	parsed, err := strconv.ParseInt(value.String(), 10, 32)
	if err != nil {
		return omitnull.Val[int32]{}, err
	}
	return omitnull.From(int32(parsed)), nil
}

func parseInt64(value *json.Number) (omitnull.Val[int64], error) {
	if value == nil {
		return omitnull.Val[int64]{}, nil
	}
	parsed, err := strconv.ParseInt(value.String(), 10, 64)
	if err != nil {
		return omitnull.Val[int64]{}, err
	}
	return omitnull.From(parsed), nil
}

func parseDecimal(value *json.Number) (omitnull.Val[decimal.Decimal], error) {
	if value == nil {
		return omitnull.Val[decimal.Decimal]{}, nil
	}
	parsed, err := decimal.NewFromString(value.String())
	if err != nil {
		return omitnull.Val[decimal.Decimal]{}, err
	}
	return omitnull.From(parsed), nil
}

func div1000Decimal(value *decimal.Decimal) omitnull.Val[decimal.Decimal] {
	if value == nil {
		return omitnull.Val[decimal.Decimal]{}
	}
	return omitnull.From(value.Div(decimal.NewFromInt(1_000)))
}

func div1000Number(value *json.Number) (omitnull.Val[decimal.Decimal], error) {
	if value == nil {
		return omitnull.Val[decimal.Decimal]{}, nil
	}
	parsed, err := decimal.NewFromString(value.String())
	if err != nil {
		return omitnull.Val[decimal.Decimal]{}, err
	}
	return omitnull.From(parsed.Div(decimal.NewFromInt(1_000))), nil
}

func insertBatch(
	ctx context.Context,
	tx bob.Executor,
	mods []bob.Mod[*dialect.InsertQuery],
	exec func(context.Context, bob.Executor, []bob.Mod[*dialect.InsertQuery]) error,
) error {
	for start := 0; start < len(mods); start += insertBatchSize {
		end := min(start+insertBatchSize, len(mods))
		if err := exec(ctx, tx, mods[start:end]); err != nil {
			return err
		}
	}
	return nil
}
