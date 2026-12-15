package mapping

import (
	"encoding/json"
	"slices"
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
	doc, err := m.ParseDocument(source)
	if err != nil || doc == nil || doc.MappingUpdate == nil {
		t.Fatalf("expected update, got %v, %v", doc, err)
	}
	update := doc.MappingUpdate
	want := []Field{
		{"user.age", Long(18)}, {"user.name", Text("Alice")},
		{"user.age", Long(19)}, {"user.active", Boolean(true)},
		{"user.city", Text("Tokyo")}, {"score", Float(1.2)}, {"score", Float(3)},
	}
	if !slices.Equal(doc.Fields, want) {
		t.Fatalf("unexpected fields: %#v", doc.Fields)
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
	if next, err := m.ParseDocument(source); err != nil || next == nil || next.MappingUpdate != nil || !slices.Equal(next.Fields, want) {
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
		doc, err := m.ParseDocument(json.RawMessage(raw))
		if err == nil || doc != nil || len(m.Properties) != 1 {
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
	if err := m.Merge(first.MappingUpdate); err != nil {
		t.Fatal(err)
	}
	if err := m.Merge(second.MappingUpdate); err == nil {
		t.Fatal("expected conflicting types")
	}
	age, ok := m.Lookup("user.age")
	if !ok || age.Type != TypeLong || len(m.Properties) != 1 || len(m.Properties["user"].Properties) != 1 {
		t.Fatal("failed merge changed the mapping")
	}
}

func TestTypedFields(t *testing.T) {
	m := Mapping{Properties: map[string]*MappingItem{
		"tag":     {Type: TypeKeyword},
		"price":   {Type: TypeDouble},
		"count":   {Type: TypeLong},
		"enabled": {Type: TypeBoolean},
	}}
	doc, err := m.ParseDocument(json.RawMessage(`{
		"tag":["Go\u0021",1,false,""],
		"price":["",null,"1.234567890123",0],
		"count":["9007199254740993.9","",0],
		"enabled":["true",false,""],
		"event.meta":{"date":["1970-01-01","1970-01-01T01:00:01.234+01:00",-1]},
		"title":"18","title":"another"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Field{
		{"tag", Keyword("Go!")}, {"tag", Keyword("1")}, {"tag", Keyword("false")}, {"tag", Keyword("")},
		{"price", Double(1.234567890123)}, {"price", Double(0)},
		{"count", Long(9007199254740993)}, {"count", Long(0)},
		{"enabled", Boolean(true)}, {"enabled", Boolean(false)}, {"enabled", Boolean(false)},
		{"event.meta.date", Date(0)}, {"event.meta.date", Date(1234)}, {"event.meta.date", Date(-1)},
		{"title", Text("18")}, {"title", Text("another")},
	}
	if !slices.Equal(doc.Fields, want) {
		t.Fatalf("unexpected typed fields: %#v", doc.Fields)
	}
}

func TestEmptyParsedDocument(t *testing.T) {
	var m Mapping
	doc, err := m.ParseDocument(json.RawMessage(`{"empty":[null,[]],"missing":null}`))
	if err != nil || doc == nil || len(doc.Fields) != 0 || doc.MappingUpdate != nil {
		t.Fatalf("expected empty parsed document, got %+v, %v", doc, err)
	}
}
