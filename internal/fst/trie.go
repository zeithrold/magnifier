package fst

import "errors"

var ErrDuplicateKey = errors.New("duplicate key")

type Trie struct {
	root trieNode
}

type trieNode struct {
	value    uint64
	children map[byte]*trieNode
	end      bool
}

func (t *Trie) Add(key []byte, value uint64) error {
	current := &t.root

	for _, char := range key {
		if current.children == nil {
			current.children = make(map[byte]*trieNode)
		}
		next, ok := current.children[char]
		if !ok {
			next = &trieNode{}
			current.children[char] = next
		}
		current = next
	}

	if current.end {
		return ErrDuplicateKey
	}

	current.end = true
	current.value = value

	return nil
}

func (t *Trie) Get(key []byte) (uint64, bool) {
	current := &t.root

	for _, char := range key {
		next, ok := current.children[char]
		if !ok {
			return 0, false
		}
		current = next
	}
	if !current.end {
		return 0, false
	}
	return current.value, true
}

func (t *Trie) LongestPrefix(key []byte) (uint64, int, bool) {
	length := 0
	current := &t.root
	value := current.value

	found := current.end

	for i, char := range key {
		next, ok := current.children[char]
		if !ok {
			break
		}
		if next.end {
			found = true
			length = i + 1
			value = next.value
		}
		current = next
	}

	return value, length, found
}
