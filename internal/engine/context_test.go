package engine

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestCanceledOperations(t *testing.T) {
	e := New()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	check := func(err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	}
	check(e.CreateIndex(ctx, "articles"))
	_, err := e.GetOrCreateIndex(ctx, "articles")
	check(err)
	_, err = e.CreateDocument(ctx, "articles", []byte("{}"))
	check(err)
	_, err = e.PutDocument(ctx, "articles", "1", []byte("{}"))
	check(err)
	if _, err := e.GetIndex(t.Context(), "articles"); !errors.Is(err, ErrIndexNotFound) {
		t.Fatalf("canceled writes left an index: %v", err)
	}

	if _, err := e.PutDocument(t.Context(), "articles", "1", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	_, err = e.GetIndex(ctx, "articles")
	check(err)
	_, err = e.GetDocument(ctx, "articles", "1")
	check(err)
	_, err = e.HasDocument(ctx, "articles", "1")
	check(err)
	_, err = e.PutDocument(ctx, "articles", "1", []byte(`{"changed":true}`))
	check(err)
	_, err = e.DeleteDocument(ctx, "articles", "1")
	check(err)
	check(e.DeleteIndex(ctx, "articles"))

	doc, err := e.GetDocument(t.Context(), "articles", "1")
	if err != nil || doc.Version != 1 || string(doc.Source) != "{}" {
		t.Fatalf("canceled operations changed data: %+v, %v", doc, err)
	}
	result, err := e.DeleteDocument(t.Context(), "articles", "1")
	if err != nil || result.SeqNo != 1 {
		t.Fatalf("canceled writes consumed a sequence number: %+v, %v", result, err)
	}
}

func TestCancelWhileWaitingForDocumentLock(t *testing.T) {
	e := New()
	idx, err := e.GetOrCreateIndex(t.Context(), "articles")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	idx.mu.Lock()
	done := make(chan error, 1)
	go func() {
		_, err := e.PutDocument(ctx, "articles", "1", []byte("{}"))
		done <- err
	}()

	// The writer holds the registry read lock while waiting for idx.mu.
	deadline := time.Now().Add(5 * time.Second)
	for e.mu.TryLock() {
		e.mu.Unlock()
		if time.Now().After(deadline) {
			idx.mu.Unlock()
			t.Fatal("writer did not acquire the registry lock")
		}
		runtime.Gosched()
	}
	cancel()
	idx.mu.Unlock()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after lock acquisition, got %v", err)
	}
	if idx.nextSeqNo != 0 || idx.nextDocID != 0 || len(idx.documents) != 0 {
		t.Fatal("canceled write changed index state")
	}
}
