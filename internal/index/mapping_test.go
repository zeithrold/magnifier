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
