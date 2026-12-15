// Package indices manages named indices and their lifetimes.
package indices

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/zeithrold/magnifier/internal/index"
	"github.com/zeithrold/magnifier/internal/logging"
	"github.com/zeithrold/magnifier/internal/mapping"
)

type Registry struct {
	logger  *slog.Logger
	mu      sync.RWMutex
	indices map[string]*index.Index
}

func New() *Registry {
	return &Registry{
		logger:  logging.Module("indices"),
		indices: make(map[string]*index.Index),
	}
}

func (r *Registry) logIndex(ctx context.Context, msg string, idx *index.Index) {
	r.logger.InfoContext(ctx, msg, slog.Group("index", "name", idx.Name, "uuid", idx.UUID))
}

func (r *Registry) CreateIndex(ctx context.Context, name string) error {
	return r.CreateIndexWithMapping(ctx, name, nil)
}

// CreateIndexWithMapping publishes the index only after its mapping is valid.
func (r *Registry) CreateIndexWithMapping(ctx context.Context, name string, initial *mapping.Mapping) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	idx, err := newValidatedIndex(name)
	if err != nil {
		return err
	}
	if initial != nil {
		if err := idx.PutMapping(ctx, initial); err != nil {
			return err
		}
	}
	registered, err := r.publishIndex(ctx, idx)
	if err == nil && registered != idx {
		return indexAlreadyExists(registered)
	}
	return err
}

func newValidatedIndex(name string) (*index.Index, error) {
	if name == "" || len(name) > 255 || name == "." || name == ".." ||
		strings.IndexByte("-_+", name[0]) >= 0 || strings.ContainsAny(name, `\/*?"<>| ,#:`) ||
		name != strings.ToLower(name) {
		return nil, invalidIndexName(name)
	}
	return index.New(name), nil
}

// GetIndex returns the shared index. The indices lock only protects the lookup.
func (r *Registry) GetIndex(ctx context.Context, name string) (*index.Index, error) {
	idx, err := r.lookupIndex(ctx, name)
	if err != nil {
		return nil, err
	}
	if idx == nil {
		return nil, indexNotFound(name)
	}
	return idx, nil
}

func (r *Registry) lookupIndex(ctx context.Context, name string) (*index.Index, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	idx := r.indices[name]
	r.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return idx, nil
}

// DeleteIndex detaches the index. In-flight operations keep their original reference.
func (r *Registry) DeleteIndex(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var deleted *index.Index
	r.mu.Lock()
	defer func() {
		r.mu.Unlock()
		if deleted != nil {
			r.logIndex(ctx, "index deleted", deleted)
		}
	}()

	if err := ctx.Err(); err != nil {
		return err
	}
	deleted = r.indices[name]
	if deleted == nil {
		return indexNotFound(name)
	}
	delete(r.indices, name)
	return nil
}

func (r *Registry) GetOrCreateIndex(ctx context.Context, name string) (*index.Index, error) {
	return r.getOrCreateIndex(ctx, name, nil)
}

// No registry lock is held during write. A concurrent creator may win
// publication, in which case the private write is discarded and replayed.
func (r *Registry) getOrCreateIndex(ctx context.Context, name string, write func(*index.Index) error) (*index.Index, error) {
	idx, err := r.lookupIndex(ctx, name)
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
		idx, err = r.publishIndex(ctx, candidate)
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

func (r *Registry) publishIndex(ctx context.Context, candidate *index.Index) (*index.Index, error) {
	r.mu.Lock()
	if err := ctx.Err(); err != nil {
		r.mu.Unlock()
		return nil, err
	}
	idx := r.indices[candidate.Name]
	if idx == nil {
		r.indices[candidate.Name] = candidate
	}
	r.mu.Unlock()
	if idx != nil {
		return idx, nil
	}
	r.logIndex(ctx, "index created", candidate)
	return candidate, nil
}
