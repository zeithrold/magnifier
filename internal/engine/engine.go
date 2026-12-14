package engine

import (
	"context"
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

func (e *Engine) CreateIndex(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	if idx, exists := e.indices[name]; exists {
		return indexAlreadyExists(idx)
	}
	idx, err := newValidatedIndex(name)
	if err != nil {
		return err
	}
	e.indices[name] = idx
	return nil
}

func newValidatedIndex(name string) (*Index, error) {
	if name == "" || len(name) > 255 || name == "." || name == ".." ||
		strings.IndexByte("-_+", name[0]) >= 0 || strings.ContainsAny(name, `\/*?"<>| ,#:`) ||
		name != strings.ToLower(name) {
		return nil, invalidIndexName(name)
	}
	return NewIndex(name), nil
}

// GetIndex returns the shared index. The engine lock only protects the lookup.
func (e *Engine) GetIndex(ctx context.Context, name string) (*Index, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return e.lookupIndexLocked(name)
}

func (e *Engine) lookupIndexLocked(name string) (*Index, error) {
	idx, ok := e.indices[name]
	if !ok {
		return nil, indexNotFound(name)
	}
	return idx, nil
}

func (e *Engine) DeleteIndex(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := e.indices[name]; !exists {
		return indexNotFound(name)
	}
	delete(e.indices, name)
	return nil
}

func (e *Engine) GetOrCreateIndex(ctx context.Context, name string) (*Index, error) {
	return e.getOrCreateIndex(ctx, name, nil)
}

// For a new index, finish the first write before publishing the index.
func (e *Engine) getOrCreateIndex(ctx context.Context, name string, write func(*Index) error) (*Index, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e.mu.RLock()
	idx := e.indices[name]
	if idx == nil {
		e.mu.RUnlock()
		e.mu.Lock()
		defer e.mu.Unlock()
		idx = e.indices[name]
	} else {
		defer e.mu.RUnlock()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	create := idx == nil
	if create {
		var err error
		idx, err = newValidatedIndex(name)
		if err != nil {
			return nil, err
		}
	}
	if write != nil {
		if err := write(idx); err != nil {
			return nil, err
		}
	}
	if create {
		e.indices[name] = idx
	}
	return idx, nil
}
