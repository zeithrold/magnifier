package fst

import (
	"errors"
	"math"
	"testing"
)

func TestTrieAddAndGet(t *testing.T) {
	var trie Trie
	if v, ok := trie.Get(nil); ok || v != 0 {
		t.Fatalf("empty trie Get(nil) = (%d, %t)", v, ok)
	}

	entries := []struct {
		key   string
		value uint64
	}{
		{"golang", 200},
		{"go", 0},
		{"google", math.MaxUint64},
		{"中", 42},
		{"中国", 43},
		{"\x00\xff", 7},
	}
	for _, e := range entries {
		if err := trie.Add([]byte(e.key), e.value); err != nil {
			t.Fatalf("Add(%q): %v", e.key, err)
		}
	}
	for _, e := range entries {
		if v, ok := trie.Get([]byte(e.key)); !ok || v != e.value {
			t.Errorf("Get(%q) = (%d, %t), want (%d, true)", e.key, v, ok, e.value)
		}
	}
	for _, key := range []string{"", "g", "gol", "golang!", "rust", "\x00"} {
		if v, ok := trie.Get([]byte(key)); ok || v != 0 {
			t.Errorf("Get(%q) = (%d, %t), want (0, false)", key, v, ok)
		}
	}
}

func TestTrieDuplicateKey(t *testing.T) {
	var trie Trie
	if err := trie.Add([]byte("go"), 100); err != nil {
		t.Fatal(err)
	}
	for _, value := range []uint64{100, 200} {
		if err := trie.Add([]byte("go"), value); !errors.Is(err, ErrDuplicateKey) {
			t.Errorf("duplicate Add(go, %d) = %v", value, err)
		}
	}
	if v, ok := trie.Get([]byte("go")); !ok || v != 100 {
		t.Fatalf("duplicate changed original entry: (%d, %t)", v, ok)
	}
}

func TestTrieLongestPrefix(t *testing.T) {
	var trie Trie
	for key, value := range map[string]uint64{"go": 100, "gola": 200, "中": 0, "\x00\xff": 7} {
		if err := trie.Add([]byte(key), value); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		key    string
		value  uint64
		length int
		ok     bool
	}{
		{"", 0, 0, false},
		{"rust", 0, 0, false},
		{"g", 0, 0, false},
		{"go", 100, 2, true},
		{"gol", 100, 2, true},
		{"golx", 100, 2, true},
		{"golang", 200, 4, true},
		{"中国", 0, 3, true},
		{"\x00\xff!", 7, 2, true},
	} {
		v, n, ok := trie.LongestPrefix([]byte(tc.key))
		if v != tc.value || n != tc.length || ok != tc.ok {
			t.Errorf("LongestPrefix(%q) = (%d, %d, %t), want (%d, %d, %t)", tc.key, v, n, ok, tc.value, tc.length, tc.ok)
		}
	}
}

func TestTrieEmptyKey(t *testing.T) {
	for _, root := range []uint64{0, 42} {
		var trie Trie
		if err := trie.Add(nil, root); err != nil {
			t.Fatal(err)
		}
		if err := trie.Add([]byte{}, 99); !errors.Is(err, ErrDuplicateKey) {
			t.Fatalf("empty key duplicate: %v", err)
		}
		if err := trie.Add([]byte("go"), 100); err != nil {
			t.Fatal(err)
		}
		if v, ok := trie.Get([]byte{}); !ok || v != root {
			t.Errorf("Get(empty) = (%d, %t), want (%d, true)", v, ok, root)
		}
		for _, key := range []string{"", "rust", "g"} {
			if v, n, ok := trie.LongestPrefix([]byte(key)); !ok || n != 0 || v != root {
				t.Errorf("LongestPrefix(%q) = (%d, %d, %t), want (%d, 0, true)", key, v, n, ok, root)
			}
		}
		if v, n, ok := trie.LongestPrefix([]byte("google")); !ok || n != 2 || v != 100 {
			t.Errorf("expected go to override empty prefix, got (%d, %d, %t)", v, n, ok)
		}
	}
}
