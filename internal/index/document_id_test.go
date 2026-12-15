package index

import (
	"encoding/base64"
	"encoding/hex"
	"testing"
)

func TestDocumentIDClockRollbackAndWrap(t *testing.T) {
	g := documentIDGenerator{
		node:     [6]byte{1, 2, 3, 4, 5, 6},
		sequence: 0xfffffd,
	}
	const now = 0x0123456789ab
	for _, tc := range []struct {
		millis  int64
		wantHex string
	}{
		{now, "0123456789ab010203040506fffffe"},
		{now - 10, "0123456789ab010203040506ffffff"},
		{now - 20, "0123456789ac010203040506000000"},
		{now, "0123456789ac010203040506000001"},
		{now + 2, "0123456789ad010203040506000002"},
	} {
		id := g.next(tc.millis)
		raw, err := base64.RawURLEncoding.DecodeString(id)
		if err != nil || len(id) != 20 || hex.EncodeToString(raw) != tc.wantHex {
			t.Fatalf("at %d: ID %q decoded to %x, want %s (error: %v)", tc.millis, id, raw, tc.wantHex, err)
		}
	}
}
