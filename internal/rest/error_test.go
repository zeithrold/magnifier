package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/indices"
)

func TestWrappedRegistryError(t *testing.T) {
	_, err := indices.New().GetIndex(t.Context(), "articles")
	server := NewServer(indices.New())
	server.router.GET("/test/error", func(*echo.Context) error {
		return fmt.Errorf("lookup failed: %w", err)
	})
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test/error", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	checkIndexError(t, rec.Body.Bytes(), 404, "index_not_found_exception")
	var result struct {
		Error struct {
			UUID         string `json:"index_uuid"`
			ResourceType string `json:"resource.type"`
			ResourceID   string `json:"resource.id"`
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Error.UUID != "_na_" || result.Error.ResourceType != "index_or_alias" || result.Error.ResourceID != "articles" {
		t.Fatalf("missing resource metadata: %s", rec.Body)
	}
}

func TestNestedExceptionResponse(t *testing.T) {
	raw := errors.New("private detail")
	inner := invalidDocument(raw)
	outer := illegalArgument("invalid input")
	outer.Cause = fmt.Errorf("wrapped: %w", inner)
	if !errors.Is(outer, errInvalidDocument) || !errors.Is(outer, raw) {
		t.Fatal("lost cause in error chain")
	}
	body := errorBody(outer, "articles")
	cause, ok := body["caused_by"].(map[string]any)
	if !ok || cause["type"] != errInvalidDocument || cause["reason"] != inner.Reason {
		t.Fatalf("incorrect cause: %v", body)
	}
	if _, exposed := cause["caused_by"]; exposed {
		t.Fatal("exposed internal error")
	}
	roots := body["root_cause"].([]map[string]any)
	if len(roots) != 1 || roots[0]["type"] != errInvalidDocument {
		t.Fatalf("unexpected roots: %v", roots)
	}
}
