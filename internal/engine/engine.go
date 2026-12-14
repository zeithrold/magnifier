package engine

import (
	"strings"
	"sync"
)

type Error string

func (e Error) Error() string { return string(e) }

const (
	ErrIndexAlreadyExists Error = "index already exists"
	ErrIndexNotFound      Error = "index not found"
	ErrInvalidIndexName   Error = "invalid index name"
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
	if idx, err := e.GetIndex(name); err != ErrIndexNotFound {
		return idx, err
	}

	// Another writer may have created the index since the lookup.
	idx, err := e.createIndex(name)
	if err == ErrIndexAlreadyExists {
		return idx, nil
	}
	return idx, err
}

func (e *Engine) createIndex(name string) (*Index, error) {
	if name == "" || len(name) > 255 || name == "." || name == ".." ||
		strings.IndexByte("-_+", name[0]) >= 0 || strings.ContainsAny(name, `\/*?"<>| ,#:`) ||
		name != strings.ToLower(name) {
		return nil, ErrInvalidIndexName
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if idx, exists := e.indices[name]; exists {
		return idx, ErrIndexAlreadyExists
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
		return nil, ErrIndexNotFound
	}
	return index, nil
}

func (e *Engine) DeleteIndex(name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.indices[name]; !exists {
		return ErrIndexNotFound
	}
	delete(e.indices, name)
	return nil
}
