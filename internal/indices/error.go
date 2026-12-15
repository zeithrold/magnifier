package indices

import (
	"fmt"
	"net/http"

	"github.com/zeithrold/magnifier/internal/exception"
	"github.com/zeithrold/magnifier/internal/index"
)

const (
	ErrIndexAlreadyExists exception.Kind = "resource_already_exists_exception"
	ErrIndexNotFound      exception.Kind = "index_not_found_exception"
	ErrInvalidIndexName   exception.Kind = "invalid_index_name_exception"
)

func indexNotFound(name string) *exception.Exception {
	return &exception.Exception{
		Kind: ErrIndexNotFound, Status: http.StatusNotFound,
		Reason: fmt.Sprintf("no such index [%s]", name),
		Metadata: map[string]any{
			"index": name, "index_uuid": "_na_",
			"resource.type": "index_or_alias", "resource.id": name,
		},
	}
}

func indexAlreadyExists(idx *index.Index) *exception.Exception {
	return &exception.Exception{
		Kind: ErrIndexAlreadyExists, Status: http.StatusBadRequest,
		Reason:   fmt.Sprintf("index [%s/%s] already exists", idx.Name, idx.UUID),
		Metadata: map[string]any{"index": idx.Name, "index_uuid": idx.UUID},
	}
}

func invalidIndexName(name string) *exception.Exception {
	return &exception.Exception{
		Kind: ErrInvalidIndexName, Status: http.StatusBadRequest,
		Reason:   fmt.Sprintf("Invalid index name [%s]", name),
		Metadata: map[string]any{"index": name, "index_uuid": "_na_"},
	}
}
