package index

import (
	"fmt"
	"net/http"

	"github.com/zeithrold/magnifier/internal/exception"
)

const (
	ErrDocumentNotFound exception.Kind = "document_missing_exception"
	ErrMapping          exception.Kind = "mapper_parsing_exception"
	ErrDocIDExhausted   exception.Kind = "illegal_state_exception"
)

func (idx *Index) documentNotFound(id string) *exception.Exception {
	return &exception.Exception{
		Kind: ErrDocumentNotFound, Status: http.StatusNotFound,
		Reason:   fmt.Sprintf("[%s]: document missing", id),
		Metadata: map[string]any{"index": idx.Name, "index_uuid": idx.UUID},
	}
}

func (idx *Index) docIDExhausted() *exception.Exception {
	return &exception.Exception{
		Kind: ErrDocIDExhausted, Status: http.StatusInternalServerError,
		Reason:   "document ID space exhausted",
		Metadata: map[string]any{"index": idx.Name, "index_uuid": idx.UUID},
	}
}

func (idx *Index) mappingError(cause error) *exception.Exception {
	return &exception.Exception{
		Kind: ErrMapping, Status: http.StatusBadRequest,
		Reason: "failed to parse document", Cause: cause,
		Metadata: map[string]any{"index": idx.Name, "index_uuid": idx.UUID},
	}
}
