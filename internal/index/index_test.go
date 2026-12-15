package index

import (
	"encoding/base64"
	"testing"
	"time"
)

func TestIndexMetadata(t *testing.T) {
	before := time.Now()
	idx := New("articles")
	if idx.ids == nil || idx.documents == nil {
		t.Fatal("missing document maps")
	}
	if idx.CreatedAt.Before(before) || idx.CreatedAt.After(time.Now()) {
		t.Errorf("unexpected creation time: %v", idx.CreatedAt)
	}

	id, err := base64.RawURLEncoding.Strict().DecodeString(idx.UUID)
	if err != nil || len(idx.UUID) != 22 || len(id) != 16 {
		t.Fatalf("invalid base64url UUID: %q", idx.UUID)
	}
	if id[6]>>4 != 4 || id[8]>>6 != 2 {
		t.Errorf("expected UUID v4, got %x", id)
	}
}
