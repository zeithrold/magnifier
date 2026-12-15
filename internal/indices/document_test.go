package indices

import (
	"sync"
	"testing"
)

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
