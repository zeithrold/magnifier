package engine

import (
	"errors"
	"strings"
	"sync"
)

type Engine struct {
	mu      sync.RWMutex
	indices map[string]*Index
}

func New() *Engine {
	return &Engine{indices: make(map[string]*Index)}
}

func (e *Engine) CreateIndex(name string) error {
	_, err := e.createIndex(name)
	return err
}

func (e *Engine) GetOrCreateIndex(name string) (*Index, error) {
	if idx, err := e.GetIndex(name); !errors.Is(err, ErrIndexNotFound) {
		return idx, err
	}

	// Another writer may have created the index since the lookup.
	idx, err := e.createIndex(name)
	if errors.Is(err, ErrIndexAlreadyExists) {
		return idx, nil
	}
	return idx, err
}

func (e *Engine) createIndex(name string) (*Index, error) {
	if name == "" || len(name) > 255 || name == "." || name == ".." ||
		strings.IndexByte("-_+", name[0]) >= 0 || strings.ContainsAny(name, `\/*?"<>| ,#:`) ||
		name != strings.ToLower(name) {
		return nil, invalidIndexName(name)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if idx, exists := e.indices[name]; exists {
		return idx, indexAlreadyExists(idx)
	}
	idx := NewIndex(name)
	e.indices[name] = idx
	return idx, nil
}

// GetIndex returns the shared index. The engine lock only protects the lookup.
func (e *Engine) GetIndex(name string) (*Index, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	index, exists := e.indices[name]
	if !exists {
		return nil, indexNotFound(name)
	}
	return index, nil
}

func (e *Engine) DeleteIndex(name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.indices[name]; !exists {
		return indexNotFound(name)
	}
	delete(e.indices, name)
	return nil
}
