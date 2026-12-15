package analysis

import (
	"unicode"
	"unicode/utf16"
)

type whitespaceStream struct {
	remaining string
	offset    int
	position  int
	token     Token
}

// WhitespaceTokenizer splits on Unicode whitespace and keeps punctuation.
func WhitespaceTokenizer(text string) TokenStream {
	return &whitespaceStream{remaining: text}
}

func (s *whitespaceStream) Next() bool {
	start, end := -1, len(s.remaining)
	for i, r := range s.remaining {
		if unicode.IsSpace(r) {
			if start >= 0 {
				end = i
				break
			}
		} else if start < 0 {
			start = i
			s.token.StartOffset = s.offset
		}
		s.offset += utf16.RuneLen(r)
	}
	if start < 0 {
		s.remaining = ""
		return false
	}
	s.token.Term = s.remaining[start:end]
	s.token.EndOffset = s.offset
	s.token.Position = s.position
	s.position++
	s.remaining = s.remaining[end:]
	return true
}

func (s *whitespaceStream) Token() Token { return s.token }
func (s *whitespaceStream) Err() error   { return nil }
