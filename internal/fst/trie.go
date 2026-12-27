package fst

import (
	"errors"
	"math"
)

var ErrDuplicateKey = errors.New("duplicate key")

type Trie struct {
	root trieNode
}

type trieNode struct {
	value    uint64
	children map[byte]*trieNode
	end      bool
}

type state struct {
	finalOutput uint64
	final       bool
	arcs        map[byte]arc
}

type arc struct {
	output uint64
	target *state
}

type FST struct {
	root         *state
	initialValue uint64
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

func (f *FST) LongestPrefix(key []byte) (uint64, int, bool) {
	found := false
	currentState := f.root
	pathValue := f.initialValue
	matchedLength := 0
	var matchedValue uint64

	if currentState.final {
		found = true
		matchedValue = pathValue + currentState.finalOutput
	}

	for i, char := range key {
		nextArc, ok := currentState.arcs[char]
		if !ok {
			break
		}
		pathValue += nextArc.output
		currentState = nextArc.target
		if currentState.final {
			found = true
			matchedLength = i + 1
			matchedValue = pathValue + currentState.finalOutput
		}
	}
	return matchedValue, matchedLength, found
}

func (f *FST) Get(key []byte) (uint64, bool) {
	value := f.initialValue
	currentState := f.root
	for _, char := range key {
		nextArc, ok := currentState.arcs[char]
		if !ok {
			return 0, false
		}
		value += nextArc.output
		currentState = nextArc.target
	}
	if currentState.final {
		value += currentState.finalOutput
		return value, true
	}
	return 0, false
}

func (t *Trie) Build() *FST {
	root, initialValue := buildState(&t.root)
	return &FST{
		root:         root,
		initialValue: initialValue,
	}
}

func buildState(node *trieNode) (*state, uint64) {
	if len(node.children) == 0 {
		return &state{final: node.end}, node.value
	}
	var minValue uint64 = math.MaxUint64
	resultState := &state{
		finalOutput: node.value,
		final:       node.end,
		arcs:        make(map[byte]arc, len(node.children)),
	}
	for char, childrenNode := range node.children {
		childrenTarget, childrenOutput := buildState(childrenNode)
		resultState.arcs[char] = arc{
			target: childrenTarget,
			output: childrenOutput,
		}
		minValue = min(minValue, childrenOutput)
	}
	if node.end {
		minValue = min(minValue, node.value)
		resultState.finalOutput -= minValue
	}
	for char, childArc := range resultState.arcs {
		childArc.output -= minValue
		resultState.arcs[char] = childArc
	}
	return resultState, minValue
}
