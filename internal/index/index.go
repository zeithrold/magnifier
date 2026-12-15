// Package index owns the documents and mapping of a single index.
package index

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"

	"github.com/zeithrold/magnifier/internal/mapping"
)

type Index struct {
	Name      string
	UUID      string
	CreatedAt time.Time

	mu        sync.RWMutex
	mapping   mapping.Mapping
	nextSeqNo int64
	nextDocID uint64 // One past the largest DocID must be representable.
	ids       map[string]DocID
	documents map[DocID]*Document
}

func New(name string) *Index {
	return &Index{
		Name:      name,
		UUID:      newUUID(),
		CreatedAt: time.Now(),
		ids:       make(map[string]DocID),
		documents: make(map[DocID]*Document),
	}
}

func newUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4.
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 9562 variant.
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// Mapping returns an independent snapshot that can outlive the read lock.
func (idx *Index) Mapping() *mapping.Mapping {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.mapping.Clone()
}

// PutMapping serializes explicit updates with dynamic updates from document writes.
func (idx *Index) PutMapping(ctx context.Context, update *mapping.Mapping) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := idx.mapping.Merge(update); err != nil {
		return idx.mappingUpdateError(err)
	}
	return nil
}
