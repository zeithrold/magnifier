package indices

import (
	"context"
	"encoding/json"

	"github.com/zeithrold/magnifier/internal/index"
)

func (r *Registry) CreateDocument(ctx context.Context, name string, source json.RawMessage) (index.WriteResult, error) {
	return r.writeDocument(ctx, name, func(idx *index.Index) (index.WriteResult, error) {
		return idx.CreateDocument(ctx, source)
	})
}

func (r *Registry) PutDocument(ctx context.Context, name, id string, source json.RawMessage) (index.WriteResult, error) {
	return r.writeDocument(ctx, name, func(idx *index.Index) (index.WriteResult, error) {
		return idx.PutDocument(ctx, id, source)
	})
}

func (r *Registry) writeDocument(ctx context.Context, name string, write func(*index.Index) (index.WriteResult, error)) (index.WriteResult, error) {
	var result index.WriteResult
	_, err := r.getOrCreateIndex(ctx, name, func(idx *index.Index) error {
		var err error
		result, err = write(idx)
		return err
	})
	if err != nil {
		return index.WriteResult{}, err
	}
	return result, nil
}

func (r *Registry) HasDocument(ctx context.Context, name, id string) (bool, error) {
	idx, err := r.GetIndex(ctx, name)
	if err != nil {
		return false, err
	}
	return idx.HasDocument(ctx, id)
}

func (r *Registry) GetDocument(ctx context.Context, name, id string) (index.Document, error) {
	idx, err := r.GetIndex(ctx, name)
	if err != nil {
		return index.Document{}, err
	}
	return idx.GetDocument(ctx, id)
}

func (r *Registry) DeleteDocument(ctx context.Context, name, id string) (index.WriteResult, error) {
	idx, err := r.GetIndex(ctx, name)
	if err != nil {
		return index.WriteResult{}, err
	}
	return idx.DeleteDocument(ctx, id)
}
