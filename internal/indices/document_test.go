package indices

import (
	"errors"
	"math"
	"sync"
	"testing"
)

func TestDocumentLifecycle(t *testing.T) {
	r := New()
	idx, err := r.GetOrCreateIndex(t.Context(), "articles")
	if err != nil {
		t.Fatal(err)
	}
	put := func(id, source string, wantVersion int64, wantID DocID) {
		t.Helper()
		input := []byte(source)
		result, err := r.PutDocument(t.Context(), "articles", id, input)
		version := result.Version
		if err != nil || version != wantVersion {
			t.Fatalf("put %q: version %d, error %v", id, version, err)
		}
		input[0] = '!'
		if got, ok := idx.ids[id]; !ok || got != wantID {
			t.Fatalf("expected DocID %d for %q, got %v", wantID, id, idx.ids)
		}
		doc, err := r.GetDocument(t.Context(), "articles", id)
		if err != nil || doc.ID != id || doc.Version != version || doc.SeqNo != result.SeqNo || string(doc.Source) != source {
			t.Fatalf("get %q: %+v, error %v", id, doc, err)
		}
		doc.Source[0] = '!'
		if string(idx.documents[wantID].Source) != source {
			t.Fatal("returned source aliases stored bytes")
		}
	}

	put("a", `{"views":100}`, 1, 0)
	put("b", `{}`, 1, 1)
	put("a", `{"title":"Go"}`, 2, 2)
	if idx.documents[0] != nil || len(idx.documents) != 2 {
		t.Fatal("overwrite retained the old document")
	}
	if got, err := r.DeleteDocument(t.Context(), "articles", "a"); err != nil || got != (WriteResult{"a", 3, 3, ResultDeleted}) {
		t.Fatalf("delete: %+v", got)
	}
	if _, err := r.GetDocument(t.Context(), "articles", "a"); !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("get after delete: %v", err)
	}
	if got, err := r.DeleteDocument(t.Context(), "articles", "a"); err != nil || got.Result != ResultNotFound || got.SeqNo != 4 {
		t.Fatalf("repeat delete: %+v", got)
	}
	put("a", `{}`, 1, 3)
	if idx.documents[3].SeqNo != 5 || idx.documents[2] != nil || idx.ids["b"] != 1 {
		t.Fatal("delete left a stale document or moved its neighbor")
	}
}

func TestDocIDExhaustion(t *testing.T) {
	r := New()
	idx, err := r.GetOrCreateIndex(t.Context(), "articles")
	if err != nil {
		t.Fatal(err)
	}
	idx.nextDocID = math.MaxUint32
	if _, err := r.PutDocument(t.Context(), "articles", "a", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.PutDocument(t.Context(), "articles", "a", []byte("{}")); !errors.Is(err, ErrDocIDExhausted) {
		t.Fatalf("expected exhausted DocIDs, got %v", err)
	}
	if doc, err := r.GetDocument(t.Context(), "articles", "a"); err != nil || doc.Version != 1 {
		t.Fatal("failed overwrite changed the document")
	}
}

func TestConcurrentDocumentWrites(t *testing.T) {
	r := New()
	idx, err := r.GetOrCreateIndex(t.Context(), "articles")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if _, err := r.PutDocument(t.Context(), "articles", "a", []byte("{}")); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	doc, err := r.GetDocument(t.Context(), "articles", "a")
	if err != nil || doc.Version != 16 || doc.SeqNo != 15 || len(idx.documents) != 1 {
		t.Fatalf("expected one document at version 16, got %+v, error %v", doc, err)
	}
}
