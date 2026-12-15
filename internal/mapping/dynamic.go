package mapping

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// InferType returns the empty type when null or an array supplies no value.
// Arrays inherit the type of their first non-null scalar or object.
func InferType(value json.RawMessage) (FieldType, error) {
	if !json.Valid(value) {
		return "", errors.New("invalid JSON field value")
	}
	dec := json.NewDecoder(bytes.NewReader(value))
	dec.UseNumber()
	for {
		token, err := dec.Token()
		if err == io.EOF {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		switch v := token.(type) {
		case json.Delim:
			if v == '{' {
				return TypeObject, nil
			}
		case bool:
			return TypeBoolean, nil
		case json.Number:
			if strings.ContainsAny(v.String(), ".eE") {
				return TypeFloat, nil
			}
			if _, err := v.Int64(); err != nil {
				return "", err
			}
			return TypeLong, nil
		case string:
			for _, layout := range []string{time.DateOnly, time.RFC3339Nano} {
				if _, err := time.Parse(layout, v); err == nil {
					return TypeDate, nil
				}
			}
			return TypeText, nil
		}
	}
}

// ParseLong returns nil for null. Coercion accepts numeric strings and
// truncates fractional values toward zero.
func ParseLong(value json.RawMessage, coerce bool) (*int64, error) {
	if !json.Valid(value) {
		return nil, errors.New("invalid JSON field value")
	}
	value = bytes.TrimSpace(value)
	if bytes.Equal(value, []byte("null")) {
		return nil, nil
	}
	s := string(value)
	if coerce && value[0] == '"' {
		if err := json.Unmarshal(value, &s); err != nil {
			return nil, err
		}
		if s == "" {
			return nil, nil
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err == nil {
		return &n, nil
	}
	if !coerce || !strings.ContainsAny(s, ".eE") || strings.Trim(s, "0123456789.eE+-") != "" {
		return nil, err
	}
	// Avoid rounding large integers through float64 before truncation.
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, err
	}
	i := new(big.Int).Quo(r.Num(), r.Denom())
	if !i.IsInt64() {
		return nil, strconv.ErrRange
	}
	n = i.Int64()
	return &n, nil
}
