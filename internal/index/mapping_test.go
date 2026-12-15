package index

import (
	"errors"
	"testing"

	"github.com/zeithrold/magnifier/internal/mapping"
)

func TestMappingWriteAtomicity(t *testing.T) {
	idx, ctx := New("books"), t.Context()
	const original = `{"book":{"pages":42}}`
	if _, err := idx.PutDocument(ctx, "1", []byte(original)); err != nil {
		t.Fatal(err)
	}
	snapshot := idx.Mapping()
	snapshot.Properties["book"].Properties["pages"].Type = mapping.TypeText
	if _, err := idx.PutDocument(ctx, "1", []byte(`{"book":{"title":"Go","pages":"bad"}}`)); !errors.Is(err, ErrMapping) {
		t.Fatalf("expected type conflict: %v", err)
	}
	doc, err := idx.GetDocument(ctx, "1")
	if err != nil || doc.Version != 1 || string(doc.Source) != original || idx.nextSeqNo != 1 || idx.nextDocID != 1 {
		t.Fatalf("failed replacement changed document or counters: %+v, %v", doc, err)
	}
	if _, ok := idx.Mapping().Lookup("book.title"); ok {
		t.Fatal("failed replacement added a field")
	}
	if _, err := idx.PutDocument(ctx, "1", []byte(`{"book":{"title":"Go"}}`)); err != nil {
		t.Fatal(err)
	}
	if _, ok := snapshot.Lookup("book.title"); ok {
		t.Fatal("mutation reached an earlier snapshot")
	}
}

func TestConcurrentMappingUpdates(t *testing.T) {
	idx := New("books")
	update := &mapping.Mapping{Properties: map[string]*mapping.MappingItem{
		"author": {Properties: map[string]*mapping.MappingItem{
			"name": {Type: mapping.TypeKeyword},
		}},
	}}
	start := make(chan struct{})
	done := make(chan error, 2)
	go func() {
		<-start
		done <- idx.PutMapping(t.Context(), update)
	}()
	go func() {
		<-start
		_, err := idx.PutDocument(t.Context(), "1", []byte(`{"author":{"age":42}}`))
		done <- err
	}()
	close(start)
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	snapshot := idx.Mapping()
	for path, typ := range map[string]mapping.FieldType{"author.name": mapping.TypeKeyword, "author.age": mapping.TypeLong} {
		if item, ok := snapshot.Lookup(path); !ok || item.Type != typ {
			t.Errorf("expected %s at %s", typ, path)
		}
	}
}
