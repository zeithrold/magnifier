package engine

import (
	"bytes"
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

	ErrDocumentNotFound Error = "document not found"
	ErrDocIDExhausted   Error = "document ID space exhausted"
)

// CreateDocument stores a new document with a generated external ID.
func (idx *Index) CreateDocument(source json.RawMessage) (WriteResult, error) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	for {
		id := documentIDs.next(time.Now().UnixMilli())
		if _, exists := idx.ids[id]; exists {
			continue // A caller may have supplied this ID explicitly.
		}
		return idx.putDocumentLocked(id, source)
	}
}

// PutDocument replaces the entire source.
func (idx *Index) PutDocument(id string, source json.RawMessage) (WriteResult, error) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	return idx.putDocumentLocked(id, source)
}

func (idx *Index) putDocumentLocked(id string, source json.RawMessage) (WriteResult, error) {
	if idx.nextDocID > math.MaxUint32 {
		return WriteResult{}, ErrDocIDExhausted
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

func (idx *Index) HasDocument(id string) bool {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	_, ok := idx.ids[id]
	return ok
}

func (idx *Index) GetDocument(id string) (Document, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	docID, ok := idx.ids[id]
	if !ok {
		return Document{}, ErrDocumentNotFound
	}
	doc := *idx.documents[docID]
	doc.Source = bytes.Clone(doc.Source)
	return doc, nil
}

// DeleteDocument records a write even when the document is already absent.
func (idx *Index) DeleteDocument(id string) WriteResult {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	result := WriteResult{ID: id, Version: 1, SeqNo: idx.nextSeqNo, Result: ResultNotFound}
	idx.nextSeqNo++
	if docID, ok := idx.ids[id]; ok {
		result.Version = idx.documents[docID].Version + 1
		result.Result = ResultDeleted
		delete(idx.ids, id)
		delete(idx.documents, docID)
	}
	return result
}
