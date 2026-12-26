package graph

import (
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/aarondl/opt/null"
	"github.com/shopspring/decimal"
)

func validatePage(limit, offset int) error {
	if limit < 1 || limit > 500 || offset < 0 {
		return errors.New("invalid page")
	}
	return nil
}

func strPtr(v string) *string        { return &v }
func intPtr(v int) *int              { return &v }
func int64StrPtr(v int64) *string    { s := strconv.FormatInt(v, 10); return &s }
func boolPtr(v bool) *bool           { return &v }
func timeStrPtr(v time.Time) *string { s := v.UTC().Format(time.RFC3339Nano); return &s }
func bytesHexPtr(v []byte) *string   { s := hex.EncodeToString(v); return &s }

func nullStrPtr(v null.Val[string]) *string {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	return &x
}

func nullInt64StrPtr(v null.Val[int64]) *string {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	s := strconv.FormatInt(x, 10)
	return &s
}

func nullInt64IntPtr(v null.Val[int64]) *int {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	i := int(x)
	return &i
}

func nullInt32Ptr(v null.Val[int32]) *int {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	i := int(x)
	return &i
}

func nullInt16Ptr(v null.Val[int16]) *int {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	i := int(x)
	return &i
}

func nullBoolPtr(v null.Val[bool]) *bool {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	return &x
}

func nullDecimalStrPtr(v null.Val[decimal.Decimal]) *string {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	s := x.String()
	return &s
}

func nullTimeStrPtr(v null.Val[time.Time]) *string {
	x, ok := v.Get()
	if !ok {
		return nil
	}
	s := x.UTC().Format(time.RFC3339Nano)
	return &s
}
