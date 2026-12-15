package mapping

import (
	"encoding/json"
	"testing"
)

func TestMappingLookup(t *testing.T) {
	const source = `{"properties":{"address":{"properties":{"city":{"type":"keyword"}}}}}`
	var m Mapping
	if err := json.Unmarshal([]byte(source), &m); err != nil {
		t.Fatal(err)
	}

	address, ok := m.Lookup("address")
	if !ok || address != m.Properties["address"] {
		t.Fatal("expected address object")
	}
	city, ok := m.Lookup("address.city")
	if !ok || city.Type != TypeKeyword {
		t.Fatal("expected keyword field address.city")
	}
	for _, path := range []string{"", ".address", "address.", "address..city", "missing", "address.zip", "address.city.name"} {
		if item, ok := m.Lookup(path); ok || item != nil {
			t.Errorf("unexpected match for %q", path)
		}
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != source {
		t.Errorf("unexpected mapping JSON: %s", data)
	}
}

func TestFieldTypeValid(t *testing.T) {
	for _, typ := range []FieldType{TypeObject, TypeText, TypeKeyword, TypeLong, TypeFloat, TypeDouble, TypeBoolean, TypeDate} {
		if !typ.Valid() {
			t.Errorf("expected valid field type %q", typ)
		}
	}
	for _, typ := range []FieldType{"", "unknown"} {
		if typ.Valid() {
			t.Errorf("unexpected valid field type %q", typ)
		}
	}
}
