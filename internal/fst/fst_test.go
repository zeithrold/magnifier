package fst

import (
	"math"
	"testing"
)

func TestFSTOutputPushing(t *testing.T) {
	var trie Trie
	for key, value := range map[string]uint64{"a": 300, "ab": 100, "ac": 200, "z": 50} {
		if err := trie.Add([]byte(key), value); err != nil {
			t.Fatal(err)
		}
	}
	f := trie.Build()
	if f.initialValue != 50 || f.root.final || f.root.finalOutput != 0 {
		t.Fatalf("unexpected initial output %d or root %+v", f.initialValue, f.root)
	}
	a := f.root.arcs['a']
	if a.target == nil || a.output != 50 || !a.target.final || a.target.finalOutput != 200 {
		t.Fatalf("expected a/50 with final output 200, got %+v targeting %+v", a, a.target)
	}
	for label, want := range map[byte]uint64{'b': 0, 'c': 100} {
		edge := a.target.arcs[label]
		if edge.target == nil || edge.output != want || !edge.target.final || edge.target.finalOutput != 0 {
			t.Errorf("expected %c/%d with final output 0, got %+v targeting %+v", label, want, edge, edge.target)
		}
	}
}

func TestFSTMatchesTrie(t *testing.T) {
	queries := []string{
		"", "g", "go", "gol", "golx", "golang", "google!", "rust",
		"中", "中文", "中国", "中国人", "\x00", "\x00\xff", "\x00\xff!",
	}
	var trie Trie
	check := func(t *testing.T) {
		f := trie.Build()
		for _, query := range queries {
			key := []byte(query)
			want, exists := trie.Get(key)
			if v, ok := f.Get(key); v != want || ok != exists {
				t.Errorf("Get(%q) = (%d, %t), want (%d, %t)", query, v, ok, want, exists)
			}
			value, length, found := trie.LongestPrefix(key)
			if v, n, ok := f.LongestPrefix(key); v != value || n != length || ok != found {
				t.Errorf("LongestPrefix(%q) = (%d, %d, %t), want (%d, %d, %t)", query, v, n, ok, value, length, found)
			}
		}
	}

	t.Run("empty trie", check)
	for _, entry := range []struct {
		key   string
		value uint64
	}{
		{"go", 300}, {"golang", 100}, {"google", 200},
		{"", 400}, {"中", math.MaxUint64}, {"中国", 0}, {"\x00\xff", 7},
	} {
		if err := trie.Add([]byte(entry.key), entry.value); err != nil {
			t.Fatal(err)
		}
		t.Run("after adding "+entry.key, check)
	}
}

func TestFSTEmptyKey(t *testing.T) {
	for _, value := range []uint64{0, math.MaxUint64} {
		var trie Trie
		if err := trie.Add(nil, value); err != nil {
			t.Fatal(err)
		}
		f := trie.Build()
		if v, ok := f.Get(nil); !ok || v != value {
			t.Errorf("Get(nil) = (%d, %t), want (%d, true)", v, ok, value)
		}
		if v, n, ok := f.LongestPrefix([]byte("x")); !ok || n != 0 || v != value {
			t.Errorf("empty prefix = (%d, %d, %t), want (%d, 0, true)", v, n, ok, value)
		}
	}
}
