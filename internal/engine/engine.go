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
	if err := ctx.Err(); err != nil {
		return err
	}
	idx, err := newValidatedIndex(name)
	if err != nil {
		return err
	}
	registered, err := e.publishIndex(ctx, idx)
	if err == nil && registered != idx {
		return indexAlreadyExists(registered)
	}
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
	idx, err := e.lookupIndex(ctx, name)
	if err != nil {
		return nil, err
	}
	if idx == nil {
		return nil, indexNotFound(name)
	}
	return idx, nil
}

func (e *Engine) lookupIndex(ctx context.Context, name string) (*Index, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e.mu.RLock()
	idx := e.indices[name]
	e.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return idx, nil
}

// DeleteIndex detaches the index. In-flight operations keep their original reference.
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
	return e.getOrCreateIndex(ctx, name, nil)
}

// No registry lock is held during write. A concurrent creator may win
// publication, in which case the private write is discarded and replayed.
func (e *Engine) getOrCreateIndex(ctx context.Context, name string, write func(*Index) error) (*Index, error) {
	idx, err := e.lookupIndex(ctx, name)
	if err != nil {
		return nil, err
	}
	if idx == nil {
		candidate, err := newValidatedIndex(name)
		if err != nil {
			return nil, err
		}
		if write != nil {
			if err := write(candidate); err != nil {
				return nil, err
			}
		}
		idx, err = e.publishIndex(ctx, candidate)
		if err != nil || idx == candidate {
			return idx, err
		}
	}
	if write != nil {
		if err := write(idx); err != nil {
			return nil, err
		}
	}
	return idx, nil
}

func (e *Engine) publishIndex(ctx context.Context, candidate *Index) (*Index, error) {
	e.mu.Lock()
	if err := ctx.Err(); err != nil {
		e.mu.Unlock()
		return nil, err
	}
	idx := e.indices[candidate.Name]
	if idx == nil {
		e.indices[candidate.Name] = candidate
	}
	e.mu.Unlock()
	if idx != nil {
		return idx, nil
	}
	e.logIndex(ctx, "index created", candidate)
	return candidate, nil
}
