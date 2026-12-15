package rest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zeithrold/magnifier/internal/indices"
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
	NewServer(indices.New()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing/route", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	checkProductHeaders(t, rec.Result().Header)
}

func TestInfo(t *testing.T) {
	rec := httptest.NewRecorder()
	NewServer(indices.New()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	checkInfoResponse(t, rec.Code, rec.Result().Header, rec.Body)
}

func checkInfoResponse(t *testing.T, status int, header http.Header, body io.Reader) {
	t.Helper()
	if status != http.StatusOK {
		t.Fatalf("GET / returned %d", status)
	}
	checkProductHeaders(t, header)

	var info struct {
		Name        string
		ClusterName string `json:"cluster_name"`
		Version     struct{ Number string }
		Tagline     string
	}
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &info); err != nil {
		t.Fatal(err)
	}
	if info.Name != "magnifier" || info.ClusterName != "magnifier" ||
		info.Version.Number != "8.0.0" || info.Tagline != "You Know, for Search" {
		t.Errorf("unexpected info: %+v", info)
	}
}
