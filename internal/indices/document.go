package indices

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"time"
)

type DocID uint32

type Document struct {
	ID      string
	Version int64
	SeqNo   int64
	Source  json.RawMessage
}

type WriteResult struct {
	ID      string
	Version int64
	SeqNo   int64
	Result  string
}

const (
	ResultCreated  = "created"
	ResultUpdated  = "updated"
	ResultDeleted  = "deleted"
	ResultNotFound = "not_found"
)

// CreateDocument stores a new document with a generated external ID.
func (r *Registry) CreateDocument(ctx context.Context, index string, source json.RawMessage) (WriteResult, error) {
	return r.indexDocument(ctx, index, "", source, true)
}

// PutDocument replaces the entire source.
func (r *Registry) PutDocument(ctx context.Context, index, id string, source json.RawMessage) (WriteResult, error) {
	return r.indexDocument(ctx, index, id, source, false)
}

func (r *Registry) indexDocument(ctx context.Context, index, id string, source json.RawMessage, autoID bool) (WriteResult, error) {
	var result WriteResult
	_, err := r.getOrCreateIndex(ctx, index, func(idx *Index) error {
		var err error
		result, err = idx.indexDocument(ctx, id, source, autoID)
		return err
	})
	if err != nil {
		return WriteResult{}, err
	}
	return result, nil
}

func (idx *Index) indexDocument(ctx context.Context, id string, source json.RawMessage, autoID bool) (WriteResult, error) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return WriteResult{}, err
	}
	if autoID {
		for {
			id = documentIDs.next(time.Now().UnixMilli())
			if _, exists := idx.ids[id]; !exists {
				break
			}
		}
	}
	if idx.nextDocID > math.MaxUint32 {
		return WriteResult{}, idx.docIDExhausted()
	}

	update, err := idx.mapping.ParseDocument(source)
	if err != nil {
		return WriteResult{}, idx.mappingError(err)
	}
	if err := ctx.Err(); err != nil {
		return WriteResult{}, err
	}
	if err := idx.mapping.Merge(update); err != nil {
		return WriteResult{}, idx.mappingError(err)
	}

	result := WriteResult{ID: id, Version: 1, SeqNo: idx.nextSeqNo, Result: ResultCreated}
	if old, ok := idx.ids[id]; ok {
		result.Version = idx.documents[old].Version + 1
		result.Result = ResultUpdated
		delete(idx.documents, old)
	}

	docID := DocID(idx.nextDocID)
	idx.nextDocID++
	idx.nextSeqNo++
	idx.ids[id] = docID
	idx.documents[docID] = &Document{ID: id, Version: result.Version, SeqNo: result.SeqNo, Source: bytes.Clone(source)}
	return result, nil
}

func (r *Registry) HasDocument(ctx context.Context, index, id string) (bool, error) {
	idx, err := r.GetIndex(ctx, index)
	if err != nil {
		return false, err
	}
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	_, ok := idx.ids[id]
	return ok, nil
}

func (r *Registry) GetDocument(ctx context.Context, index, id string) (Document, error) {
	idx, err := r.GetIndex(ctx, index)
	if err != nil {
		return Document{}, err
	}
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}

	docID, ok := idx.ids[id]
	if !ok {
		return Document{}, idx.documentNotFound(id)
	}
	doc := *idx.documents[docID]
	doc.Source = bytes.Clone(doc.Source)
	return doc, nil
}

// DeleteDocument records a write even when the document is already absent.
func (r *Registry) DeleteDocument(ctx context.Context, index, id string) (WriteResult, error) {
	idx, err := r.GetIndex(ctx, index)
	if err != nil {
		return WriteResult{}, err
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return WriteResult{}, err
	}
	result := WriteResult{ID: id, Version: 1, SeqNo: idx.nextSeqNo, Result: ResultNotFound}
	idx.nextSeqNo++
	if docID, ok := idx.ids[id]; ok {
		result.Version = idx.documents[docID].Version + 1
		result.Result = ResultDeleted
		delete(idx.ids, id)
		delete(idx.documents, docID)
	}
	return result, nil
}
