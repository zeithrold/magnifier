package engine

import "encoding/json"

type Index struct {
	Name      string
	Documents map[string]json.RawMessage
}

func NewIndex(name string) *Index {
	return &Index{
		Name:      name,
		Documents: make(map[string]json.RawMessage),
	}
}
