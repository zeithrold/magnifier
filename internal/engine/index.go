package engine

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

type Index struct {
	Name      string
	UUID      string
	CreatedAt time.Time

	mu        sync.RWMutex
	nextSeqNo int64
	nextDocID uint64 // One past the largest DocID must be representable.
	ids       map[string]DocID
	documents map[DocID]*Document
}

func NewIndex(name string) *Index {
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
