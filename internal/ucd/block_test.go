package ucd

import (
	"strconv"
	"testing"
)

// Instantiate a separate loop for each power of two so the compiler can
// replace division and remainder by a shift and a mask.
type block interface {
	[16]uint32 | [32]uint32 | [64]uint32 | [128]uint32 |
		[256]uint32 | [512]uint32 | [1024]uint32
}

type packedTable[B block] struct {
	blocks []uint16
	data   []B
}

func pack[B block](flat []uint32) packedTable[B] {
	size := len(*new(B))
	tab := packedTable[B]{blocks: make([]uint16, len(flat)/size)}
	ids := make(map[B]uint16)
	for i := range tab.blocks {
		var key B
		for j := range size {
			key[j] = flat[i*size+j]
		}
		id, ok := ids[key]
		if !ok {
			if len(ids) >= 1<<16 {
				panic("block ID overflow")
			}
			id = uint16(len(ids))
			ids[key] = id
			tab.data = append(tab.data, key)
		}
		tab.blocks[i] = id
	}
	return tab
}

func (tab *packedTable[B]) lookup(cp uint32) uint32 {
	size := uint32(len(*new(B)))
	return tab.data[tab.blocks[cp/size]][cp%size]
}

func runSize[B block](b *testing.B, flat []uint32, samples []corpus) {
	tab := pack[B](flat)
	for cp, want := range flat {
		if tab.lookup(uint32(cp)) != want {
			b.Fatalf("lookup mismatch at %U", cp)
		}
	}
	size := len(*new(B))
	payload := len(tab.blocks)*2 + len(tab.data)*size*4
	for _, tc := range samples {
		b.Run(strconv.Itoa(size)+"/"+tc.name, func(b *testing.B) {
			var sum uint64
			for b.Loop() {
				for _, cp := range tc.text {
					sum += uint64(tab.lookup(uint32(cp)))
				}
			}
			checksum = sum
			b.ReportMetric(float64(len(tab.data)), "blocks")
			b.ReportMetric(float64(payload)/1024, "KiB")
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(tc.text)), "ns/rune")
		})
	}
}

func BenchmarkBlockSize(b *testing.B) {
	flat := loadProperties(b)
	samples := inputs()
	runSize[[16]uint32](b, flat, samples)
	runSize[[32]uint32](b, flat, samples)
	runSize[[64]uint32](b, flat, samples)
	runSize[[128]uint32](b, flat, samples)
	runSize[[256]uint32](b, flat, samples)
	runSize[[512]uint32](b, flat, samples)
	runSize[[1024]uint32](b, flat, samples)
}
