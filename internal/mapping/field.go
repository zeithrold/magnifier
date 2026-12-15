package mapping

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"
)

// Field is one scalar value at a full field path. Arrays repeat the path.
type Field struct {
	Name  string
	Value any
}

type (
	Text    string
	Keyword string
	Long    int64
	Float   float32
	Double  float64
	Boolean bool
	Date    int64 // Milliseconds since the Unix epoch.
)

func parseDate(s string) (Date, bool) {
	for _, layout := range []string{time.DateOnly, time.RFC3339Nano} {
		if t, err := time.Parse(layout, s); err == nil {
			return Date(t.UnixMilli()), true
		}
	}
	return 0, false
}

// parseScalar returns nil for values treated as missing by the field type.
func parseScalar(typ FieldType, value json.RawMessage) (any, error) {
	if typ == TypeLong {
		n, err := ParseLong(value, true)
		if err != nil || n == nil {
			return nil, err
		}
		return Long(*n), nil
	}

	var s string
	if value[0] == '"' {
		if err := json.Unmarshal(value, &s); err != nil {
			return nil, err
		}
	} else {
		s = string(value)
	}

	switch typ {
	case TypeText:
		return Text(s), nil
	case TypeKeyword:
		return Keyword(s), nil
	case TypeBoolean:
		switch s {
		case "true":
			return Boolean(true), nil
		case "false", "":
			return Boolean(false), nil
		}
	case TypeFloat, TypeDouble:
		if s == "" {
			return nil, nil
		}
		bits := 64
		if typ == TypeFloat {
			bits = 32
		}
		n, err := strconv.ParseFloat(s, bits)
		if err == nil && !math.IsInf(n, 0) && !math.IsNaN(n) {
			if typ == TypeFloat {
				return Float(n), nil
			}
			return Double(n), nil
		}
	case TypeDate:
		if value[0] == '"' {
			if d, ok := parseDate(s); ok {
				return d, nil
			}
		} else if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return Date(n), nil
		}
	}
	return nil, fmt.Errorf("invalid value for type %q", typ)
}
