package analysis

import (
	"slices"
	"strings"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	standard, err := r.Analyzer("standard")
	if err != nil {
		t.Fatal(err)
	}
	checkTokens(t, standard.Analyze(strings.NewReader("The Main.GO!")),
		Token{"the", 0, 0, 3, TokenAlphanum}, Token{"main.go", 1, 4, 11, TokenAlphanum})
	named, err := r.Analyzer("whitespace")
	if err != nil {
		t.Fatal(err)
	}
	custom, err := r.Build("whitespace", []string{"lowercase"})
	if err != nil {
		t.Fatal(err)
	}
	checkTokens(t, named.Analyze(strings.NewReader("Go!")), Token{"Go!", 0, 0, 3, TokenWord})
	checkTokens(t, custom.Analyze(strings.NewReader("Go!")), Token{"go!", 0, 0, 3, TokenWord})
}

func TestRegistryFilterOrderAndIsolation(t *testing.T) {
	r := NewRegistry()
	var order []string
	for _, name := range []string{"a", "b"} {
		r.filters[name] = func(s TokenStream) TokenStream {
			order = append(order, name)
			return s
		}
	}
	want := []string{"b", "a", "b"}
	a, err := r.Build("whitespace", want)
	if err != nil {
		t.Fatal(err)
	}
	r.analyzers["custom"] = a
	first, err := r.Analyzer("custom")
	if err != nil {
		t.Fatal(err)
	}
	first.Filters[0] = LowercaseFilter
	second, err := r.Analyzer("custom")
	if err != nil {
		t.Fatal(err)
	}
	checkTokens(t, second.Analyze(strings.NewReader("Go")), Token{"Go", 0, 0, 2, TokenWord})
	if !slices.Equal(order, want) {
		t.Fatalf("filter order: got %v, want %v", order, want)
	}
}

func TestRegistryUnknownComponents(t *testing.T) {
	r := NewRegistry()
	if _, err := r.Analyzer("lowercase"); err == nil {
		t.Fatal("resolved filter as analyzer")
	}
	if _, err := r.Build("lowercase", nil); err == nil {
		t.Fatal("resolved filter as tokenizer")
	}
	if _, err := r.Build("whitespace", []string{"lowercase", "missing"}); err == nil {
		t.Fatal("accepted an unknown filter")
	}
}
