package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func checkProductHeaders(t *testing.T, headers http.Header) {
	t.Helper()
	if got := headers.Get("X-Elastic-Product"); got != "Elasticsearch" {
		t.Errorf("X-Elastic-Product = %q", got)
	}
	if got := headers.Get("X-Magnifier-Version"); got != "0.1.0" {
		t.Errorf("X-Magnifier-Version = %q", got)
	}
}

func TestProductHeadersOnNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	newServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing/route", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	checkProductHeaders(t, rec.Result().Header)
}

func TestInfo(t *testing.T) {
	rec := httptest.NewRecorder()
	newServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / returned %d: %s", rec.Code, rec.Body)
	}
	checkProductHeaders(t, rec.Result().Header)

	var info struct {
		Name        string
		ClusterName string `json:"cluster_name"`
		Version     struct{ Number string }
		Tagline     string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if info.Name != "magnifier" || info.ClusterName != "magnifier" ||
		info.Version.Number != "8.0.0" || info.Tagline != "You Know, for Search" {
		t.Errorf("unexpected info: %+v", info)
	}
}
