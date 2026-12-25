package google

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// CanonicalRecord preserves JSON types, array order and integer precision.
// Equivalent base-10 numbers have one scientific representation.
func CanonicalRecord(raw []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	normalized, err := normalizeNumbers(value)
	if err != nil {
		return nil, err
	}
	return json.Marshal(normalized)
}

func normalizeNumbers(value any) (any, error) {
	switch v := value.(type) {
	case json.Number:
		d, err := decimal.NewFromString(v.String())
		if err != nil {
			return nil, err
		}
		if d.IsZero() {
			return json.Number("0"), nil
		}
		coefficient := d.Coefficient().String()
		trimmed := strings.TrimRight(coefficient, "0")
		exponent := int64(d.Exponent()) + int64(len(coefficient)-len(trimmed))
		return json.Number(fmt.Sprintf("%se%d", trimmed, exponent)), nil
	case []any:
		for index, child := range v {
			normalized, err := normalizeNumbers(child)
			if err != nil {
				return nil, err
			}
			v[index] = normalized
		}
	case map[string]any:
		for key, child := range v {
			normalized, err := normalizeNumbers(child)
			if err != nil {
				return nil, err
			}
			v[key] = normalized
		}
	}
	return value, nil
}
