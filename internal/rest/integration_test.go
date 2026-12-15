package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/zeithrold/magnifier/internal/indices"
)

func newTestClient(t *testing.T) *elasticsearch.Client {
	t.Helper()
	server := httptest.NewServer(NewServer(indices.New()))
	t.Cleanup(server.Close)

	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{server.URL},
	})
	if err != nil {
		t.Fatal(err)
	}

	return es
}

func TestInfoIntegration(t *testing.T) {
	es := newTestClient(t)
	res, err := es.Info(es.Info.WithContext(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	checkInfoResponse(t, res.StatusCode, res.Header, res.Body)
}

func TestIndexIntegration(t *testing.T) {
	es := newTestClient(t)
	names := []string{"articles"}

	check := func(res *esapi.Response, err error, status int) []byte {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("want %d, got %d: %s", status, res.StatusCode, body)
		}
		return body
	}
	exists := func(status int) {
		t.Helper()
		res, err := es.Indices.Exists(names)
		if body := check(res, err, status); len(body) != 0 {
			t.Fatalf("unexpected HEAD body: %s", body)
		}
	}
	create := func() {
		t.Helper()
		res, err := es.Indices.Create("articles")
		body := check(res, err, 200)
		var ack struct {
			Acknowledged       bool
			ShardsAcknowledged bool `json:"shards_acknowledged"`
			Index              string
		}
		if err := json.Unmarshal(body, &ack); err != nil || !ack.Acknowledged || !ack.ShardsAcknowledged || ack.Index != "articles" {
			t.Fatalf("unexpected create response: %s", body)
		}
	}
	getUUID := func() string {
		t.Helper()
		res, err := es.Indices.Get(names)
		body := check(res, err, 200)
		var indices map[string]struct {
			Aliases  map[string]any
			Mappings map[string]any
			Settings struct{ Index map[string]string }
		}
		if err := json.Unmarshal(body, &indices); err != nil {
			t.Fatal(err)
		}
		idx := indices["articles"]
		settings := idx.Settings.Index
		created, err := strconv.ParseInt(settings["creation_date"], 10, 64)
		if err != nil || created <= 0 || idx.Aliases == nil || idx.Mappings == nil ||
			settings["provided_name"] != "articles" || settings["uuid"] == "" ||
			settings["number_of_shards"] != "1" || settings["number_of_replicas"] != "0" {
			t.Fatalf("unexpected metadata: %s", body)
		}
		return settings["uuid"]
	}

	exists(404)
	create()
	exists(200)
	id := getUUID()
	res, err := es.Indices.Create("articles")
	checkIndexError(t, check(res, err, 400), 400, "resource_already_exists_exception")
	if getUUID() != id {
		t.Fatal("duplicate creation replaced the index")
	}

	res, err = es.Indices.Delete(names)
	body := check(res, err, 200)
	var ack struct{ Acknowledged bool }
	if err := json.Unmarshal(body, &ack); err != nil || !ack.Acknowledged {
		t.Fatalf("unexpected delete response: %s", body)
	}
	exists(404)
	res, err = es.Indices.Get(names)
	checkIndexError(t, check(res, err, 404), 404, "index_not_found_exception")
	res, err = es.Indices.Delete(names)
	checkIndexError(t, check(res, err, 404), 404, "index_not_found_exception")
	create()
	if getUUID() == id {
		t.Fatal("recreated index reused its UUID")
	}
}

func checkIndexError(t *testing.T, body []byte, status int, kind string) {
	t.Helper()
	var result struct {
		Status int
		Error  struct {
			Type, Reason, Index string
			RootCause           []struct{ Type string } `json:"root_cause"`
		}
	}
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	e := result.Error
	if result.Status != status || e.Type != kind || e.Reason == "" || e.Index == "" ||
		len(e.RootCause) != 1 || e.RootCause[0].Type != kind {
		t.Fatalf("unexpected error response: %s", body)
	}
}

func TestCreateIndexRequest(t *testing.T) {
	for _, tc := range []struct {
		name, body, kind string
	}{
		{"articles", "{}", ""},
		{"articles", `{"mappings":{},"aliases":{},"settings":{}}`, ""},
		{"articles", `{"mappings":{"properties":{"n":{"type":"unknown"}}}}`, "mapper_parsing_exception"},
		{"articles", `{"mappings":null}`, "mapper_parsing_exception"},
		{"Articles", "", "invalid_index_name_exception"},
		{"articles", `{"settings":{"number_of_shards":2}}`, "illegal_argument_exception"},
		{"articles", `{"unknown":{}}`, "illegal_argument_exception"},
		{"articles", "null", "illegal_argument_exception"},
		{"articles", "{", "illegal_argument_exception"},
		{"articles", "{}{}", "illegal_argument_exception"},
	} {
		t.Run(tc.name+tc.body, func(t *testing.T) {
			registry := indices.New()
			rec := httptest.NewRecorder()
			NewServer(registry).ServeHTTP(rec, httptest.NewRequest("PUT", "/"+tc.name, strings.NewReader(tc.body)))
			if tc.kind == "" {
				if rec.Code != 200 {
					t.Fatalf("unexpected status %d: %s", rec.Code, rec.Body)
				}
				return
			}
			if rec.Code != 400 {
				t.Fatalf("unexpected status %d: %s", rec.Code, rec.Body)
			}
			checkIndexError(t, rec.Body.Bytes(), 400, tc.kind)
			if _, err := registry.GetIndex(t.Context(), tc.name); !errors.Is(err, indices.ErrIndexNotFound) {
				t.Fatal("invalid request created an index")
			}
		})
	}
}
