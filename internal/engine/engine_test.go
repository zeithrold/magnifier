package engine

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestIndexMetadata(t *testing.T) {
	before := time.Now()
	idx := NewIndex("articles")
	if idx.CreatedAt.Before(before) || idx.CreatedAt.After(time.Now()) {
		t.Errorf("unexpected creation time: %v", idx.CreatedAt)
	}

	id, err := base64.RawURLEncoding.Strict().DecodeString(idx.UUID)
	if err != nil || len(idx.UUID) != 22 || len(id) != 16 {
		t.Fatalf("invalid base64url UUID: %q", idx.UUID)
	}
	if id[6]>>4 != 4 || id[8]>>6 != 2 {
		t.Errorf("expected UUID v4, got %x", id)
	}
}

func TestIndexLifecycle(t *testing.T) {
	e := New()
	if err := e.CreateIndex(t.Context(), "articles"); err != nil {
		t.Fatal(err)
	}
	idx, err := e.GetIndex(t.Context(), "articles")
	if err != nil {
		t.Fatal(err)
	}
	if idx.Name != "articles" || idx.ids == nil || idx.documents == nil {
		t.Fatalf("unexpected index: %+v", idx)
	}
	if _, err := New().GetIndex(t.Context(), "articles"); !errors.Is(err, ErrIndexNotFound) {
		t.Fatalf("lookup in separate engine: %v", err)
	}
	if err := e.DeleteIndex(t.Context(), "articles"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.GetIndex(t.Context(), "articles"); !errors.Is(err, ErrIndexNotFound) {
		t.Fatalf("lookup after deletion: %v", err)
	}
	if err := e.DeleteIndex(t.Context(), "articles"); !errors.Is(err, ErrIndexNotFound) {
		t.Fatalf("repeat deletion: %v", err)
	}
	if err := e.CreateIndex(t.Context(), "articles"); err != nil {
		t.Fatal(err)
	}
	recreated, err := e.GetIndex(t.Context(), "articles")
	if err != nil {
		t.Fatal(err)
	}
	if recreated.UUID == idx.UUID {
		t.Errorf("recreated index reused UUID %q", idx.UUID)
	}
}

func TestConcurrentCreateIndex(t *testing.T) {
	e := New()
	const workers = 16
	results := make(chan error, workers)
	for range workers {
		go func() { results <- e.CreateIndex(t.Context(), "articles") }()
	}
	created := 0
	for range workers {
		switch err := <-results; {
		case err == nil:
			created++
		case errors.Is(err, ErrIndexAlreadyExists):
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if created != 1 {
		t.Fatalf("got %d successful creates, want 1", created)
	}
}

func TestIndexNames(t *testing.T) {
	e := New()
	for _, name := range []string{"", ".", "..", "_a", "-a", "+a", "A", "a b", "a:b", "a/b", "a,b", "a*", strings.Repeat("中", 86)} {
		if err := e.CreateIndex(t.Context(), name); !errors.Is(err, ErrInvalidIndexName) {
			t.Errorf("CreateIndex(%q): %v", name, err)
		}
	}
	for _, name := range []string{"logs-2026.01", "a_b+c", strings.Repeat("中", 85)} {
		if err := e.CreateIndex(t.Context(), name); err != nil {
			t.Errorf("CreateIndex(%q): %v", name, err)
		}
	}
}

func TestGetOrCreateIndex(t *testing.T) {
	e := New()
	if idx, err := e.GetOrCreateIndex(t.Context(), "Invalid"); idx != nil || !errors.Is(err, ErrInvalidIndexName) {
		t.Fatalf("invalid name: %v, %v", idx, err)
	}

	const workers = 16
	results := make(chan *Index, workers)
	for range workers {
		go func() {
			idx, err := e.GetOrCreateIndex(t.Context(), "articles")
			if err != nil {
				t.Error(err)
			}
			results <- idx
		}()
	}
	first := <-results
	for range workers - 1 {
		if idx := <-results; idx != first {
			t.Fatal("concurrent callers received different indices")
		}
	}
	if first == nil {
		t.Fatal("missing index")
	}
	if _, err := e.PutDocument(t.Context(), "articles", "a", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	idx, err := e.GetOrCreateIndex(t.Context(), "articles")
	if err != nil || idx != first {
		t.Fatalf("expected existing index, got %p, %v", idx, err)
	}
	if _, err := e.GetDocument(t.Context(), "articles", "a"); err != nil {
		t.Fatal(err)
	}
}
