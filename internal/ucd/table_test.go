package ucd

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode"
)

// Rebuild the benchmark baseline from the bundled table, outside timing.
func loadProperties(t testing.TB) []uint32 {
	db := openDB(t, "17.0.0")
	rows := make([]uint32, unicode.MaxRune+1)
	for cp := range rows {
		rows[cp] = uint32(db.Lookup(rune(cp)))
	}
	return rows
}

type tables struct {
	blocks   [0x1100]uint16
	packed   [][256]uint32
	indirect [][256]uint16
	rows     []uint32
}

// Both layouts share exactly the same block numbering.
func build(flat []uint32) *tables {
	var tab tables
	blockIDs := make(map[[256]uint32]uint16)
	rowIDs := make(map[uint32]uint16)
	for i := range tab.blocks {
		block := [256]uint32(flat[i*256:])
		id, ok := blockIDs[block]
		if !ok {
			id = uint16(len(tab.packed))
			blockIDs[block] = id
			tab.packed = append(tab.packed, block)
			var refs [256]uint16
			for j, p := range block {
				row, ok := rowIDs[p]
				if !ok {
					if len(tab.rows) >= 1<<16 {
						panic("row ID overflow")
					}
					row = uint16(len(tab.rows))
					rowIDs[p] = row
					tab.rows = append(tab.rows, p)
				}
				refs[j] = row
			}
			tab.indirect = append(tab.indirect, refs)
		}
		tab.blocks[i] = id
	}
	return &tab
}

func (tab *tables) two(cp rune) uint32 {
	return tab.packed[tab.blocks[cp>>8]][cp&255]
}

func (tab *tables) three(cp rune) uint32 {
	return tab.rows[tab.indirect[tab.blocks[cp>>8]][cp&255]]
}

func TestTables(t *testing.T) {
	flat := loadProperties(t)
	tab := build(flat)
	for cp, want := range flat {
		if tab.two(rune(cp)) != want || tab.three(rune(cp)) != want {
			t.Fatalf("lookup mismatch at %U", cp)
		}
	}
	t.Logf("%d blocks, %d rows; table payload bytes: flat=%d two=%d three=%d",
		len(tab.packed), len(tab.rows), len(flat)*4, len(tab.blocks)*2+len(tab.packed)*1024,
		len(tab.blocks)*2+len(tab.indirect)*512+len(tab.rows)*4)
}

var checksum uint64

type corpus struct {
	name string
	text []rune
}

func inputs() []corpus {
	rng := rand.New(rand.NewPCG(1, 2))
	random := make([]rune, 65536)
	for i := range random {
		random[i] = rune(rng.IntN(unicode.MaxRune + 1))
	}
	return []corpus{
		{"ASCII", []rune(strings.Repeat("The quick brown fox jumps over 13 lazy dogs. ", 128))},
		{"Han", []rune(strings.Repeat("在搜索引擎中，倒排索引记录每个词出现在哪些文档中。", 256))},
		{"Mixed", []rune(strings.Repeat("Go 语言 👨‍👩‍👧‍👦 東京カタカナ 한글 café 3.14 Αθήνα مرحبا", 128))},
		{"Random", random},
	}
}

func BenchmarkLookup(b *testing.B) {
	flat := loadProperties(b)
	tab := build(flat)
	for _, tc := range inputs() {
		for _, mode := range []string{"Flat", "Two", "Three"} {
			b.Run(tc.name+"/"+mode, func(b *testing.B) {
				var sum uint64
				for b.Loop() {
					switch mode {
					case "Flat":
						for _, cp := range tc.text {
							sum += uint64(flat[cp])
						}
					case "Two":
						for _, cp := range tc.text {
							sum += uint64(tab.two(cp))
						}
					case "Three":
						for _, cp := range tc.text {
							sum += uint64(tab.three(cp))
						}
					}
				}
				checksum = sum
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(tc.text)), "ns/rune")
			})
		}
	}
}
