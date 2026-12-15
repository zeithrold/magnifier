package index

import (
	"context"
	"errors"
	"testing"
)

func TestCancelWhileWaitingForDocumentLock(t *testing.T) {
	idx := New("articles")

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	idx.mu.Lock()
	done := make(chan error, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		_, err := idx.PutDocument(ctx, "1", []byte("{}"))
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
