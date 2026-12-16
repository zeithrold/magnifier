package analysis

import (
	"fmt"
	"slices"
)

// Registry is read-only after construction and can be shared across requests.
type Registry struct {
	tokenizers map[string]Tokenizer
	filters    map[string]TokenFilter
	analyzers  map[string]Analyzer
}

func NewRegistry() *Registry {
	return &Registry{
		tokenizers: map[string]Tokenizer{
			"standard":   StandardTokenizer,
			"whitespace": WhitespaceTokenizer,
		},
		filters: map[string]TokenFilter{"lowercase": LowercaseFilter},
		analyzers: map[string]Analyzer{
			"standard":   {Tokenizer: StandardTokenizer, Filters: []TokenFilter{LowercaseFilter}},
			"whitespace": {Tokenizer: WhitespaceTokenizer},
		},
	}
}

// Analyzer looks up a named analyzer without exposing the registry's filter slice.
func (r *Registry) Analyzer(name string) (Analyzer, error) {
	a, ok := r.analyzers[name]
	if !ok {
		return Analyzer{}, fmt.Errorf("unknown analyzer [%s]", name)
	}
	a.Filters = slices.Clone(a.Filters)
	return a, nil
}

// Build resolves all components before analysis starts, preserving filter order.
func (r *Registry) Build(tokenizer string, filters []string) (Analyzer, error) {
	tokenize, ok := r.tokenizers[tokenizer]
	if !ok {
		return Analyzer{}, fmt.Errorf("unknown tokenizer [%s]", tokenizer)
	}
	a := Analyzer{Tokenizer: tokenize, Filters: make([]TokenFilter, 0, len(filters))}
	for _, name := range filters {
		filter, ok := r.filters[name]
		if !ok {
			return Analyzer{}, fmt.Errorf("unknown token filter [%s]", name)
		}
		a.Filters = append(a.Filters, filter)
	}
	return a, nil
}
