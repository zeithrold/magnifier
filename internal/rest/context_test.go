package rest

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zeithrold/magnifier/internal/indices"
)

func TestRequestCancellation(t *testing.T) {
	registry := indices.New()
	server := NewServer(registry)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer stop()

	for _, tc := range []struct {
		ctx          context.Context
		method, path string
		status       int
		kind         string
	}{
		{canceled, "PUT", "/articles/_doc/1", 499, "task_cancelled_exception"},
		{expired, "GET", "/articles", 408, "timeout_exception"},
		{expired, "DELETE", "/articles/_doc/1", 408, "timeout_exception"},
		{canceled, "HEAD", "/articles/_doc/1", 499, ""},
	} {
		req := httptest.NewRequestWithContext(tc.ctx, tc.method, tc.path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%s %s: got %d, want %d", tc.method, tc.path, rec.Code, tc.status)
		}
		if tc.method == "HEAD" {
			if rec.Body.Len() != 0 {
				t.Fatal("unexpected HEAD body")
			}
		} else {
			checkIndexError(t, rec.Body.Bytes(), tc.status, tc.kind)
		}
	}
	if _, err := registry.GetIndex(t.Context(), "articles"); !errors.Is(err, indices.ErrIndexNotFound) {
		t.Fatalf("unexpected index creation: %v", err)
	}
}
