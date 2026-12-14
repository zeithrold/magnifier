package engine

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/zeithrold/magnifier/internal/logging"
)

type Engine struct {
	logger  *slog.Logger
	mu      sync.RWMutex
	indices map[string]*Index
}

func New() *Engine {
	return &Engine{
		logger:  logging.Module("engine"),
		indices: make(map[string]*Index),
	}
}

func (e *Engine) logIndex(ctx context.Context, msg string, idx *Index) {
	e.logger.InfoContext(ctx, msg, slog.Group("index", "name", idx.Name, "uuid", idx.UUID))
}

func (e *Engine) CreateIndex(ctx context.Context, name string) error {
	_, err := e.createIndex(ctx, name, true, nil)
	return err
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
	var deleted *Index
	e.mu.Lock()
	defer func() {
		e.mu.Unlock()
		if deleted != nil {
			e.logIndex(ctx, "index deleted", deleted)
		}
	}()

	if err := ctx.Err(); err != nil {
		return err
	}
	deleted = e.indices[name]
	if deleted == nil {
		return indexNotFound(name)
	}
	delete(e.indices, name)
	return nil
}

func (e *Engine) GetOrCreateIndex(ctx context.Context, name string) (*Index, error) {
	return e.createIndex(ctx, name, false, nil)
}

// Explicit creation rejects existing indices. Otherwise run the write on the
// existing index, or finish the first write before publishing a new index.
func (e *Engine) createIndex(ctx context.Context, name string, exclusive bool, write func(*Index) error) (*Index, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e.mu.RLock()
	idx := e.indices[name]
	var created *Index
	if idx == nil {
		e.mu.RUnlock()
		e.mu.Lock()
		defer func() {
			e.mu.Unlock()
			if created != nil {
				e.logIndex(ctx, "index created", created)
			}
		}()
		idx = e.indices[name]
	} else {
		defer e.mu.RUnlock()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if exclusive && idx != nil {
		return nil, indexAlreadyExists(idx)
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
		created = idx
	}
	return idx, nil
}
