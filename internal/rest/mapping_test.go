package rest

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/zeithrold/magnifier/internal/indices"
	"github.com/zeithrold/magnifier/internal/mapping"
)

func TestMappingIntegration(t *testing.T) {
	es := newTestClient(t)
	names := []string{"books"}
	check := func(res *esapi.Response, err error, status int) []byte {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("want %d, got %d: %s (%v)", status, res.StatusCode, body, err)
		}
		return body
	}
	get := func() *mapping.Mapping {
		t.Helper()
		res, err := es.Indices.GetMapping(es.Indices.GetMapping.WithIndex("books"))
		body := check(res, err, 200)
		var out map[string]struct{ Mappings *mapping.Mapping }
		if err := json.Unmarshal(body, &out); err != nil || out["books"].Mappings == nil {
			t.Fatalf("invalid mapping response: %s (%v)", body, err)
		}
		return out["books"].Mappings
	}

	const update = `{"properties":{"author":{"properties":{"name":{"type":"keyword"}}}}}`
	res, err := es.Indices.PutMapping(names, strings.NewReader(update))
	checkIndexError(t, check(res, err, 404), 404, "index_not_found_exception")
	res, err = es.Indices.GetMapping(es.Indices.GetMapping.WithIndex("books"))
	checkIndexError(t, check(res, err, 404), 404, "index_not_found_exception")

	const config = `{"mappings":{"properties":{"pages":{"type":"long"}}}}`
	res, err = es.Indices.Create("books", es.Indices.Create.WithBody(strings.NewReader(config)))
	check(res, err, 200)
	if pages, ok := get().Lookup("pages"); !ok || pages.Type != mapping.TypeLong {
		t.Fatal("missing initial mapping")
	}
	for range 2 {
		res, err = es.Indices.PutMapping(names, strings.NewReader(update))
		body := check(res, err, 200)
		var ack struct{ Acknowledged bool }
		if err := json.Unmarshal(body, &ack); err != nil || !ack.Acknowledged {
			t.Fatalf("missing acknowledgement: %s", body)
		}
	}
	res, err = es.Index("books", strings.NewReader(`{"pages":"bad"}`))
	checkIndexError(t, check(res, err, 400), 400, "mapper_parsing_exception")
	res, err = es.Index("books", strings.NewReader(`{"pages":"18","author":{"name":"Li","active":true}}`))
	check(res, err, 201)

	const conflict = `{"properties":{"extra":{"type":"float"},"author":{"properties":{"name":{"type":"long"}}}}}`
	res, err = es.Indices.PutMapping(names, strings.NewReader(conflict))
	checkIndexError(t, check(res, err, 400), 400, "illegal_argument_exception")
	m := get()
	if _, ok := m.Lookup("extra"); ok {
		t.Fatal("conflict partially applied")
	}
	for name, want := range map[string]mapping.FieldType{
		"pages": mapping.TypeLong, "author.name": mapping.TypeKeyword, "author.active": mapping.TypeBoolean,
	} {
		if item, ok := m.Lookup(name); !ok || item.Type != want {
			t.Errorf("expected %s at %s", want, name)
		}
	}
}

func TestRejectInvalidMapping(t *testing.T) {
	registry := indices.New()
	if err := registry.CreateIndex(t.Context(), "books"); err != nil {
		t.Fatal(err)
	}
	server := NewServer(registry)
	for _, raw := range []string{
		"", "null", "[]", "{}{}", `{"mappings":{}}`, `{"dynamic":false}`,
		`{"properties":{"n":null}}`, `{"properties":{"n":{}}}`,
		`{"properties":{"n":{"type":"unknown"}}}`,
		`{"properties":{"n":{"type":"keyword","properties":{}}}}`,
		`{"properties":{"n":{"type":"text","analyzer":"other"}}}`,
	} {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest("PUT", "/books/_mapping", strings.NewReader(raw)))
		if rec.Code != 400 {
			t.Fatalf("expected 400 for %q, got %d", raw, rec.Code)
		}
		checkIndexError(t, rec.Body.Bytes(), 400, "mapper_parsing_exception")
	}
}
