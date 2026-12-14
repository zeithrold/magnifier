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
	Source  json.RawMessage
}

const (
	ErrDocumentNotFound Error = "document not found"
	ErrDocIDExhausted   Error = "document ID space exhausted"
)

// CreateDocument stores a new document and returns its generated external ID.
func (idx *Index) CreateDocument(source json.RawMessage) (string, error) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	for {
		id := documentIDs.next(time.Now().UnixMilli())
		if _, exists := idx.ids[id]; exists {
			continue // A caller may have supplied this ID explicitly.
		}
		if _, err := idx.putDocumentLocked(id, source); err != nil {
			return "", err
		}
		return id, nil
	}
}

// PutDocument replaces the entire source and returns the new version.
func (idx *Index) PutDocument(id string, source json.RawMessage) (int64, error) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	return idx.putDocumentLocked(id, source)
}

func (idx *Index) putDocumentLocked(id string, source json.RawMessage) (int64, error) {
	if idx.nextDocID > math.MaxUint32 {
		return 0, ErrDocIDExhausted
	}

	version := int64(1)
	if old, ok := idx.ids[id]; ok {
		version = idx.documents[old].Version + 1
		delete(idx.documents, old)
	}

	docID := DocID(idx.nextDocID)
	idx.nextDocID++
	idx.ids[id] = docID
	idx.documents[docID] = &Document{ID: id, Version: version, Source: bytes.Clone(source)}
	return version, nil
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

func (idx *Index) DeleteDocument(id string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	docID, ok := idx.ids[id]
	if !ok {
		return ErrDocumentNotFound
	}
	delete(idx.ids, id)
	delete(idx.documents, docID)
	return nil
}
