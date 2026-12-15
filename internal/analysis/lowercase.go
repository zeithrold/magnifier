package analysis

import "strings"

type lowercaseStream struct {
	input TokenStream
	token Token
}

// LowercaseFilter changes only the term, preserving its original offsets.
func LowercaseFilter(input TokenStream) TokenStream {
	return &lowercaseStream{input: input}
}

func (s *lowercaseStream) Next() bool {
	if !s.input.Next() {
		return false
	}
	s.token = s.input.Token()
	s.token.Term = strings.ToLower(s.token.Term)
	return true
}

func (s *lowercaseStream) Token() Token { return s.token }
func (s *lowercaseStream) Err() error   { return s.input.Err() }
