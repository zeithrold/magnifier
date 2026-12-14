package engine

import (
	"errors"
	"sync"
)

var (
	ErrIndexAlreadyExists = errors.New("index already exists")
	ErrIndexNotFound      = errors.New("index not found")
)

type Engine struct {
	mu      sync.RWMutex
	indices map[string]*Index
}

func New() *Engine {
	return &Engine{indices: make(map[string]*Index)}
}

func (e *Engine) CreateIndex(name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.indices[name]; exists {
		return ErrIndexAlreadyExists
	}
	e.indices[name] = NewIndex(name)
	return nil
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
