package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/zeithrold/magnifier/internal/indices"
)

func TestDocumentIntegration(t *testing.T) {
	es := newTestClient(t)
	const index = "articles"
	type response struct {
		Index   string                                  `json:"_index"`
		ID      string                                  `json:"_id"`
		Version int64                                   `json:"_version"`
		SeqNo   *int64                                  `json:"_seq_no"`
		Term    int64                                   `json:"_primary_term"`
		Shards  struct{ Total, Successful, Failed int } `json:"_shards"`
		Result  string
		Found   *bool
		Source  json.RawMessage `json:"_source"`
	}
	read := func(res *esapi.Response, err error, status int) response {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("want %d, got %d: %s (%v)", status, res.StatusCode, body, err)
		}
		var got response
		if err := json.Unmarshal(body, &got); err != nil || got.Index != index || got.ID == "" {
			t.Fatalf("invalid document response: %s (%v)", body, err)
		}
		return got
	}
	write := func(got response, id, result string, version, seq int64) {
		t.Helper()
		if got.ID != id || got.Result != result || got.Version != version || got.SeqNo == nil ||
			*got.SeqNo != seq || got.Term != 1 || got.Shards.Total != 1 ||
			got.Shards.Successful != 1 || got.Shards.Failed != 0 {
			t.Fatalf("unexpected write response: %+v", got)
		}
	}
	exists := func(status int) {
		t.Helper()
		res, err := es.Exists(index, "a")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status || len(body) != 0 {
			t.Fatalf("HEAD: want %d, got %d: %s (%v)", status, res.StatusCode, body, err)
		}
	}

	exists(404)
	res, err := es.Index(index, strings.NewReader(`{"views":100}`), es.Index.WithDocumentID("a"))
	write(read(res, err, 201), "a", "created", 1, 0)
	exists(200)

	res, err = es.Index(index, strings.NewReader("{}"))
	auto := read(res, err, 201)
	if len(auto.ID) != 20 {
		t.Fatalf("generated ID: %q", auto.ID)
	}
	write(auto, auto.ID, "created", 1, 1)
	const replacement = `{"value":9007199254740993,"tags":[null,"Go"]}`
	res, err = es.Index(index, strings.NewReader(replacement), es.Index.WithDocumentID("a"))
	write(read(res, err, 200), "a", "updated", 2, 2)

	res, err = es.Get(index, "a")
	got := read(res, err, 200)
	if got.Found == nil || !*got.Found || got.ID != "a" || got.Version != 2 || got.Term != 1 ||
		got.SeqNo == nil || *got.SeqNo != 2 || string(got.Source) != replacement {
		t.Fatalf("unexpected GET: %+v", got)
	}

	res, err = es.Delete(index, "a")
	write(read(res, err, 200), "a", "deleted", 3, 3)
	exists(404)
	res, err = es.Get(index, "a")
	missing := read(res, err, 404)
	if missing.Found == nil || *missing.Found || missing.Source != nil {
		t.Fatalf("unexpected missing document: %+v", missing)
	}
	res, err = es.Delete(index, "a")
	write(read(res, err, 404), "a", "not_found", 1, 4)
	res, err = es.Get(index, auto.ID)
	if got := read(res, err, 200); got.ID != auto.ID || string(got.Source) != "{}" {
		t.Fatalf("unexpected generated document: %+v", got)
	}
}

func TestDocumentValidationBeforeIndexCreation(t *testing.T) {
	registry := indices.New()
	server := NewServer(registry)
	for _, body := range []string{"", " ", "[]", "null", "123", "true", `"string"`, "{", "{}{}", "{\"a\":\"\xff\"}"} {
		req := httptest.NewRequest("POST", "/articles/_doc", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != 400 {
			t.Fatalf("body %q: got %d", body, rec.Code)
		}
		checkIndexError(t, rec.Body.Bytes(), 400, "mapper_parsing_exception")
	}
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"PUT", "/articles/_doc/1", 415},
		{"PUT", "/articles/_doc/1?if_seq_no=1&if_primary_term=1", 400},
		{"DELETE", "/articles/_doc/1", 404},
		{"GET", "/articles/_doc/1", 404},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "text/plain")
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%s %s: got %d", tc.method, tc.path, rec.Code)
		}
	}
	if _, err := registry.GetIndex(t.Context(), "articles"); !errors.Is(err, indices.ErrIndexNotFound) {
		t.Fatal("unexpected automatic index creation")
	}
}

func TestDynamicMappingIntegration(t *testing.T) {
	es := newTestClient(t)
	res, err := es.Index("books", strings.NewReader(`{"pages":42}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("first write: %d", res.StatusCode)
	}
	res, err = es.Index("books", strings.NewReader(`{"title":"Go","pages":"bad"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 400 {
		t.Fatalf("conflict: %s, %v", body, err)
	}
	checkIndexError(t, body, 400, "mapper_parsing_exception")

	res, err = es.Indices.Get([]string{"books"})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var result map[string]struct {
		Mappings struct {
			Properties map[string]struct{ Type string }
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	props := result["books"].Mappings.Properties
	if len(props) != 1 || props["pages"].Type != "long" {
		t.Fatalf("unexpected mapping: %+v", props)
	}
}
