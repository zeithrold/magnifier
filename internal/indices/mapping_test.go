package indices

import (
	"errors"
	"testing"

	"github.com/zeithrold/magnifier/internal/mapping"
)

func TestMappingWriteAtomicity(t *testing.T) {
	r, ctx := New(), t.Context()
	if _, err := r.CreateDocument(ctx, "books", []byte(`{"n":[1,false]}`)); !errors.Is(err, ErrMapping) {
		t.Fatalf("invalid first write: %v", err)
	}
	if _, err := r.GetIndex(ctx, "books"); !errors.Is(err, ErrIndexNotFound) {
		t.Fatalf("invalid first write published an index: %v", err)
	}
	const original = `{"book":{"pages":42}}`
	if _, err := r.PutDocument(ctx, "books", "1", []byte(original)); err != nil {
		t.Fatal(err)
	}
	idx, err := r.GetIndex(ctx, "books")
	if err != nil {
		t.Fatal(err)
	}
	snapshot := idx.Mapping()
	snapshot.Properties["book"].Properties["pages"].Type = mapping.TypeText
	if _, err := r.PutDocument(ctx, "books", "1", []byte(`{"book":{"title":"Go","pages":"bad"}}`)); !errors.Is(err, ErrMapping) {
		t.Fatalf("expected type conflict: %v", err)
	}
	doc, err := r.GetDocument(ctx, "books", "1")
	if err != nil || doc.Version != 1 || string(doc.Source) != original || idx.nextSeqNo != 1 || idx.nextDocID != 1 {
		t.Fatalf("failed replacement changed document or counters: %+v, %v", doc, err)
	}
	if _, ok := idx.Mapping().Lookup("book.title"); ok {
		t.Fatal("failed replacement added a field")
	}
	if _, err := r.PutDocument(ctx, "books", "1", []byte(`{"book":{"title":"Go"}}`)); err != nil {
		t.Fatal(err)
	}
	if _, ok := snapshot.Lookup("book.title"); ok {
		t.Fatal("mutation reached an earlier snapshot")
	}
}

// Interleave deletion and recreation after lookup but before taking the index lock.
func TestDetachedIndexWrite(t *testing.T) {
	r, ctx := New(), t.Context()
	old, err := r.GetOrCreateIndex(ctx, "books")
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.getOrCreateIndex(ctx, "books", func(idx *Index) error {
		if !r.mu.TryLock() {
			t.Fatal("registry locked during write")
		}
		r.mu.Unlock()
		if err := r.DeleteIndex(ctx, "books"); err != nil {
			return err
		}
		if err := r.CreateIndex(ctx, "books"); err != nil {
			return err
		}
		_, err := idx.indexDocument(ctx, "1", []byte(`{"title":"Go"}`), false)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	current, err := r.GetIndex(ctx, "books")
	if err != nil {
		t.Fatal(err)
	}
	if current == old || len(current.documents) != 0 || len(current.Mapping().Properties) != 0 || len(old.documents) != 1 {
		t.Fatal("detached write was not isolated")
	}
}

func TestFirstWriteRechecksWinningMapping(t *testing.T) {
	r, ctx := New(), t.Context()
	attempts := 0
	_, err := r.getOrCreateIndex(ctx, "books", func(idx *Index) error {
		attempts++
		if attempts == 1 {
			if !r.mu.TryLock() {
				t.Fatal("registry locked during first write")
			}
			r.mu.Unlock()
			if _, err := r.PutDocument(ctx, "books", "a", []byte(`{"pages":42}`)); err != nil {
				return err
			}
		}
		_, err := idx.indexDocument(ctx, "b", []byte(`{"pages":"many"}`), false)
		return err
	})
	if attempts != 2 || !errors.Is(err, ErrMapping) {
		t.Fatalf("expected conflict on retry, got %d attempts, %v", attempts, err)
	}
	if ok, err := r.HasDocument(ctx, "books", "b"); ok || err != nil {
		t.Fatalf("unexpected document: %v, %v", ok, err)
	}
}
