package indices

import (
	"errors"
	"testing"

	"github.com/zeithrold/magnifier/internal/index"
)

func TestInvalidFirstWrite(t *testing.T) {
	r, ctx := New(), t.Context()
	if _, err := r.CreateDocument(ctx, "books", []byte(`{"n":[1,false]}`)); !errors.Is(err, index.ErrMapping) {
		t.Fatalf("invalid first write: %v", err)
	}
	if _, err := r.GetIndex(ctx, "books"); !errors.Is(err, ErrIndexNotFound) {
		t.Fatalf("invalid first write published an index: %v", err)
	}
}

// Interleave deletion and recreation after lookup but before taking the index lock.
func TestDetachedIndexWrite(t *testing.T) {
	r, ctx := New(), t.Context()
	old, err := r.GetOrCreateIndex(ctx, "books")
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.getOrCreateIndex(ctx, "books", func(idx *index.Index) error {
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
		_, err := idx.PutDocument(ctx, "1", []byte(`{"title":"Go"}`))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	current, err := r.GetIndex(ctx, "books")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.GetDocument(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	_, err = current.GetDocument(ctx, "1")
	if current == old || !errors.Is(err, index.ErrDocumentNotFound) || len(current.Mapping().Properties) != 0 {
		t.Fatal("detached write was not isolated")
	}
}

func TestFirstWriteRechecksWinningMapping(t *testing.T) {
	r, ctx := New(), t.Context()
	attempts := 0
	_, err := r.getOrCreateIndex(ctx, "books", func(idx *index.Index) error {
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
		_, err := idx.PutDocument(ctx, "b", []byte(`{"pages":"many"}`))
		return err
	})
	if attempts != 2 || !errors.Is(err, index.ErrMapping) {
		t.Fatalf("expected conflict on retry, got %d attempts, %v", attempts, err)
	}
	if ok, err := r.HasDocument(ctx, "books", "b"); ok || err != nil {
		t.Fatalf("unexpected document: %v, %v", ok, err)
	}
}
