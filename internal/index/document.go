package index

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
func (idx *Index) CreateDocument(ctx context.Context, source json.RawMessage) (WriteResult, error) {
	return idx.indexDocument(ctx, "", source, true)
}

// PutDocument replaces the entire source.
func (idx *Index) PutDocument(ctx context.Context, id string, source json.RawMessage) (WriteResult, error) {
	return idx.indexDocument(ctx, id, source, false)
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

	parsed, err := idx.mapping.ParseDocument(source)
	if err != nil {
		return WriteResult{}, idx.mappingError(err)
	}
	if err := ctx.Err(); err != nil {
		return WriteResult{}, err
	}
	if err := idx.mapping.Merge(parsed.MappingUpdate); err != nil {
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

func (idx *Index) HasDocument(ctx context.Context, id string) (bool, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	_, ok := idx.ids[id]
	return ok, nil
}

func (idx *Index) GetDocument(ctx context.Context, id string) (Document, error) {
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
func (idx *Index) DeleteDocument(ctx context.Context, id string) (WriteResult, error) {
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
