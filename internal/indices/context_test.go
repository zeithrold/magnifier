package indices

import (
	"context"
	"errors"
	"testing"
)

func TestCanceledOperations(t *testing.T) {
	r := New()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	check := func(err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	}
	check(r.CreateIndex(ctx, "articles"))
	_, err := r.GetOrCreateIndex(ctx, "articles")
	check(err)
	_, err = r.CreateDocument(ctx, "articles", []byte("{}"))
	check(err)
	_, err = r.PutDocument(ctx, "articles", "1", []byte("{}"))
	check(err)
	if _, err := r.GetIndex(t.Context(), "articles"); !errors.Is(err, ErrIndexNotFound) {
		t.Fatalf("canceled writes left an index: %v", err)
	}

	if _, err := r.PutDocument(t.Context(), "articles", "1", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	_, err = r.GetIndex(ctx, "articles")
	check(err)
	_, err = r.GetDocument(ctx, "articles", "1")
	check(err)
	_, err = r.HasDocument(ctx, "articles", "1")
	check(err)
	_, err = r.PutDocument(ctx, "articles", "1", []byte(`{"changed":true}`))
	check(err)
	_, err = r.DeleteDocument(ctx, "articles", "1")
	check(err)
	check(r.DeleteIndex(ctx, "articles"))

	doc, err := r.GetDocument(t.Context(), "articles", "1")
	if err != nil || doc.Version != 1 || string(doc.Source) != "{}" {
		t.Fatalf("canceled operations changed data: %+v, %v", doc, err)
	}
	result, err := r.DeleteDocument(t.Context(), "articles", "1")
	if err != nil || result.SeqNo != 1 {
		t.Fatalf("canceled writes consumed a sequence number: %+v, %v", result, err)
	}
}

func TestCancelWhileWaitingForDocumentLock(t *testing.T) {
	r := New()
	idx, err := r.GetOrCreateIndex(t.Context(), "articles")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	idx.mu.Lock()
	done := make(chan error, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		_, err := idx.indexDocument(ctx, "1", []byte("{}"), false)
		done <- err
	}()
	<-started
	cancel()
	idx.mu.Unlock()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after lock acquisition, got %v", err)
	}
	if idx.nextSeqNo != 0 || idx.nextDocID != 0 || len(idx.documents) != 0 {
		t.Fatal("canceled write changed index state")
	}
}
