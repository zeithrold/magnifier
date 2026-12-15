package mapping

import (
	"encoding/json"
	"testing"
)

func TestDocumentUpdate(t *testing.T) {
	var m Mapping
	if err := json.Unmarshal([]byte(`{"properties":{"user":{"properties":{"age":{"type":"long"}}}}}`), &m); err != nil {
		t.Fatal(err)
	}
	source := json.RawMessage(`{
		"user":[{"age":"18","name":"Alice"},{"age":19,"active":true}],
		"user.city":"Tokyo","score":[null,1.2,3],"empty":[null,[]],"missing":null
	}`)
	update, err := m.ParseDocument(source)
	if err != nil || update == nil {
		t.Fatalf("expected update, got %v, %v", update, err)
	}
	if _, ok := m.Lookup("user.name"); ok {
		t.Fatal("parse changed the original mapping")
	}
	for _, path := range []string{"user.age", "empty", "missing"} {
		if _, ok := update.Lookup(path); ok {
			t.Errorf("unexpected update for %s", path)
		}
	}
	if err := m.Merge(update); err != nil {
		t.Fatal(err)
	}
	for path, typ := range map[string]FieldType{
		"user.age": TypeLong, "user.name": TypeText, "user.city": TypeText,
		"user.active": TypeBoolean, "score": TypeFloat,
	} {
		if item, ok := m.Lookup(path); !ok || item.Type != typ {
			t.Errorf("expected %s at %s", typ, path)
		}
	}
	if next, err := m.ParseDocument(source); err != nil || next != nil {
		t.Fatalf("unexpected second update: %v, %v", next, err)
	}
}

func TestParseDocumentConflict(t *testing.T) {
	m := Mapping{Properties: map[string]*MappingItem{"age": {Type: TypeLong}}}
	for _, raw := range []string{
		`{"name":"Alice","age":"hello"}`, `{"age":{}}`, `{"age.value":1}`,
		`{"n":[1,"bad"]}`, `{"n":true,"n":42}`, `{"n":{},"n":"text"}`,
		`{"user":[{"age":1},{"age":false}]}`, `{"n":1.5,"n":"bad"}`,
		`{"date":"2026-12-15","date":"bad"}`, `[]`, `null`, `{}{}`,
	} {
		update, err := m.ParseDocument(json.RawMessage(raw))
		if err == nil || update != nil || len(m.Properties) != 1 {
			t.Errorf("expected rejection without changes for %s", raw)
		}
	}
}

func TestMergeConflict(t *testing.T) {
	var m Mapping
	first, err := m.ParseDocument(json.RawMessage(`{"user":{"age":18}}`))
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.ParseDocument(json.RawMessage(`{"city":"Tokyo","user":{"name":"Alice","age":"unknown"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Merge(first); err != nil {
		t.Fatal(err)
	}
	if err := m.Merge(second); err == nil {
		t.Fatal("expected conflicting types")
	}
	age, ok := m.Lookup("user.age")
	if !ok || age.Type != TypeLong || len(m.Properties) != 1 || len(m.Properties["user"].Properties) != 1 {
		t.Fatal("failed merge changed the mapping")
	}
}
