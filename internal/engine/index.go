package engine

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"time"
)

type Index struct {
	Name      string
	UUID      string
	CreatedAt time.Time

	Documents map[string]json.RawMessage
}

func NewIndex(name string) *Index {
	return &Index{
		Name:      name,
		UUID:      newUUID(),
		CreatedAt: time.Now(),
		Documents: make(map[string]json.RawMessage),
	}
}

func newUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4.
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 9562 variant.
	return base64.RawURLEncoding.EncodeToString(b[:])
}
