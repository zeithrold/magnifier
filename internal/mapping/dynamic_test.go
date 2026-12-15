package mapping

import (
	"encoding/json"
	"math"
	"testing"
)

func TestInferType(t *testing.T) {
	for raw, want := range map[string]FieldType{
		"null": "", "[]": "", "[null, [null]]": "",
		"18": TypeLong, "18.0": TypeFloat, "1e3": TypeFloat,
		`"18"`: TypeText, `"hello"`: TypeText, "false": TypeBoolean,
		`"2026-12-15"`: TypeDate, `"2026-12-15T12:00:00Z"`: TypeDate,
		`"2026-02-30"`: TypeText, `{"age":18}`: TypeObject,
		`[null, [], [18], "x"]`: TypeLong, `[null, {}]`: TypeObject,
	} {
		got, err := InferType(json.RawMessage(raw))
		if err != nil || got != want {
			t.Errorf("InferType(%s) = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "[1,]", "true false", "9223372036854775808"} {
		if _, err := InferType(json.RawMessage(raw)); err == nil {
			t.Errorf("unexpected success for %q", raw)
		}
	}
}

func TestParseLong(t *testing.T) {
	for raw, want := range map[string]int64{
		"18": 18, "18.9": 18, "-18.9": -18, `"18"`: 18, `"1.8e1"`: 18,
		"9007199254740993.9":   9007199254740993,
		"-9223372036854775808": math.MinInt64, "9223372036854775807": math.MaxInt64,
	} {
		got, err := ParseLong(json.RawMessage(raw), true)
		if err != nil || got == nil || *got != want {
			t.Errorf("failed to parse %s as %d: %v", raw, want, err)
		}
	}
	for _, raw := range []string{"null", `""`} {
		if got, err := ParseLong(json.RawMessage(raw), true); got != nil || err != nil {
			t.Errorf("expected no value for %s", raw)
		}
	}
	if got, err := ParseLong(json.RawMessage("0"), false); err != nil || got == nil || *got != 0 {
		t.Error("strict parsing should preserve zero")
	}
	for _, raw := range []string{"18.9", `"18"`, "18.0"} {
		if _, err := ParseLong(json.RawMessage(raw), false); err == nil {
			t.Errorf("unexpected coercion of %s", raw)
		}
	}
	for _, raw := range []string{"", "true", "{}", "[]", `"hi"`, `"1/2"`, "9223372036854775808", "1e20"} {
		if _, err := ParseLong(json.RawMessage(raw), true); err == nil {
			t.Errorf("unexpected success for %q", raw)
		}
	}
}
