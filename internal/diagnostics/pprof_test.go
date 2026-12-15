package diagnostics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPprofServer(t *testing.T) {
	server := NewPprofServer()
	if server.Addr != "127.0.0.1:6060" {
		t.Fatalf("unexpected diagnostics address %q", server.Addr)
	}

	for _, tc := range []struct {
		path     string
		status   int
		contains string
	}{
		{"/debug/pprof/", http.StatusOK, "goroutine"},
		{"/debug/pprof/goroutine?debug=1", http.StatusOK, "goroutine profile"},
		{"/debug/pprof/symbol", http.StatusOK, "num_symbols"},
		{"/", http.StatusNotFound, ""},
	} {
		rec := httptest.NewRecorder()
		server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.contains) {
			t.Fatalf("%s: status %d, expected %d and %q", tc.path, rec.Code, tc.status, tc.contains)
		}
	}
}
