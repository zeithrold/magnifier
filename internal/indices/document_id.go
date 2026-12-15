package indices

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"sync"
)

const sequenceMask = 1<<24 - 1

// All indices in this process share one random node ID and sequence.
var documentIDs = newDocumentIDGenerator()

type documentIDGenerator struct {
	mu         sync.Mutex
	node       [6]byte
	lastMillis int64
	sequence   uint32
}

func newDocumentIDGenerator() *documentIDGenerator {
	g := &documentIDGenerator{}
	rand.Read(g.node[:])
	var seed [4]byte
	rand.Read(seed[:])
	g.sequence = binary.BigEndian.Uint32(seed[:]) & sequenceMask
	return g
}

func (g *documentIDGenerator) next(nowMillis int64) string {
	g.mu.Lock()
	g.lastMillis = max(g.lastMillis, nowMillis)
	g.sequence = (g.sequence + 1) & sequenceMask
	if g.sequence == 0 {
		// Never reuse a sequence in the same logical millisecond.
		g.lastMillis++
	}
	millis, seq := g.lastMillis, g.sequence
	g.mu.Unlock()

	// 48-bit timestamp | 48-bit node | 24-bit sequence, big endian.
	var timestamp [8]byte
	binary.BigEndian.PutUint64(timestamp[:], uint64(millis))
	var id [15]byte
	copy(id[:6], timestamp[2:])
	copy(id[6:12], g.node[:])
	id[12], id[13], id[14] = byte(seq>>16), byte(seq>>8), byte(seq)
	return base64.RawURLEncoding.EncodeToString(id[:])
}
