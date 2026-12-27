// Package fst builds finite-state transducers that map byte strings to uint64 values.
package fst

import (
	"errors"
	"math"
)

// ErrDuplicateKey indicates that the trie already contains the key.
var ErrDuplicateKey = errors.New("duplicate key")

// Trie is a mutable byte trie. Its zero value is ready for use.
type Trie struct {
	root trieNode
}

type trieNode struct {
	value    uint64
	children map[byte]*trieNode
	end      bool // A key can end here even if its value is zero or it has children.
}

type state struct {
	finalOutput uint64 // Added only when a match ends at this state.
	final       bool
	arcs        map[byte]arc
}

type arc struct {
	output uint64 // Added whenever the lookup follows this arc.
	target *state
}

// FST is a read-only snapshot of a trie. Use [Trie.Build] to create one.
// A key's value is the initial value plus the outputs along its path
// and the final output of its accepting state.
type FST struct {
	root         *state
	initialValue uint64 // The root has no incoming arc to carry its common output.
}

// Add inserts a key in any order. Nil and empty keys both identify the root.
// A duplicate returns [ErrDuplicateKey] and leaves the original value intact.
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

// Get returns the value for an exact key and whether the key exists.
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

// LongestPrefix returns the value and byte length of the longest stored
// prefix of key, and whether one exists. A stored empty key matches every input.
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

// LongestPrefix returns the value and byte length of the longest stored
// prefix of key, and whether one exists. A stored empty key matches every input.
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
			// Save the complete match. Longer keys share only pathValue.
			found = true
			matchedLength = i + 1
			matchedValue = pathValue + currentState.finalOutput
		}
	}
	return matchedValue, matchedLength, found
}

// Get returns the value for an exact key and whether the key exists.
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

// Build creates an independent FST by pushing shared outputs toward the root.
// It preserves the trie topology without merging equivalent states.
func (t *Trie) Build() *FST {
	root, initialValue := buildState(&t.root)
	return &FST{
		root:         root,
		initialValue: initialValue,
	}
}

// buildState returns a state and the minimum value among keys in its subtree.
// This minimum is the largest amount every key can contribute to the incoming
// arc while keeping all remaining outputs nonnegative.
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
	// Collect each child's minimum before computing the shared amount.
	for char, childrenNode := range node.children {
		childrenTarget, childrenOutput := buildState(childrenNode)
		resultState.arcs[char] = arc{
			target: childrenTarget,
			output: childrenOutput,
		}
		minValue = min(minValue, childrenOutput)
	}
	// Only a stored key contributes its own value to the minimum.
	if node.end {
		minValue = min(minValue, node.value)
		resultState.finalOutput -= minValue
	}
	// The caller accounts for minValue once. Each arc carries the difference.
	for char, childArc := range resultState.arcs {
		childArc.output -= minValue
		resultState.arcs[char] = childArc
	}
	return resultState, minValue
}
