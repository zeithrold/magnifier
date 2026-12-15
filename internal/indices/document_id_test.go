package indices

import (
	"encoding/base64"
	"encoding/hex"
	"sync"
	"testing"
)

func TestDocumentIDClockRollbackAndWrap(t *testing.T) {
	g := documentIDGenerator{
		node:     [6]byte{1, 2, 3, 4, 5, 6},
		sequence: 0xfffffd,
	}
	const now = 0x0123456789ab
	for _, tc := range []struct {
		millis  int64
		wantHex string
	}{
		{now, "0123456789ab010203040506fffffe"},
		{now - 10, "0123456789ab010203040506ffffff"},
		{now - 20, "0123456789ac010203040506000000"},
		{now, "0123456789ac010203040506000001"},
		{now + 2, "0123456789ad010203040506000002"},
	} {
		id := g.next(tc.millis)
		raw, err := base64.RawURLEncoding.DecodeString(id)
		if err != nil || len(id) != 20 || hex.EncodeToString(raw) != tc.wantHex {
			t.Fatalf("at %d: ID %q decoded to %x, want %s (error: %v)", tc.millis, id, raw, tc.wantHex, err)
		}
	}
}

func TestConcurrentCreateDocument(t *testing.T) {
	r := New()
	indices := []string{"a", "b"}
	const count = 256
	ids := make(chan string, count)
	var wg sync.WaitGroup
	for i := range count {
		idx := indices[i%len(indices)]
		wg.Go(func() {
			result, err := r.CreateDocument(t.Context(), idx, []byte("{}"))
			if err != nil {
				t.Error(err)
				return
			}
			id := result.ID
			doc, err := r.GetDocument(t.Context(), idx, id)
			if err != nil || doc.ID != id || doc.SeqNo != result.SeqNo || doc.Version != 1 || string(doc.Source) != "{}" {
				t.Errorf("get %q: %+v, error %v", id, doc, err)
			}
			ids <- id
		})
	}
	wg.Wait()
	close(ids)
	seen := make(map[string]bool)
	for id := range ids {
		if len(id) != 20 || seen[id] {
			t.Fatalf("invalid or duplicate ID %q", id)
		}
		seen[id] = true
	}
	if len(seen) != count {
		t.Fatalf("created %d documents, want %d", len(seen), count)
	}
}
