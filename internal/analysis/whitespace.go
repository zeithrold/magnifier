package analysis

import (
	"io"
	"unicode"
	"unicode/utf16"
)

const defaultMaxTokenLength = 255 // UTF-16 code units

type whitespaceStream struct {
	scanner  *Scanner
	offset   int
	position int
	token    Token
	err      error
}

// WhitespaceTokenizer splits on Unicode whitespace and keeps punctuation.
func WhitespaceTokenizer(r io.Reader) TokenStream {
	return &whitespaceStream{scanner: NewScanner(r)}
}

func (s *whitespaceStream) Next() bool {
	if s.err != nil {
		return false
	}
	start := s.scanner.Position()
	startOffset := s.offset
	for {
		end := s.scanner.Position()
		endOffset := s.offset
		r, err := s.scanner.Next()
		if err != nil && err != io.EOF {
			s.err = err
			return false
		}
		if err == nil {
			s.offset += utf16.RuneLen(r)
			if !unicode.IsSpace(r) {
				if s.offset-startOffset < defaultMaxTokenLength {
					continue
				}
				// Lucene checks the limit after appending a complete code point.
				end, endOffset = s.scanner.Position(), s.offset
			}
		}
		if start < end {
			s.token = Token{
				Term:        s.scanner.Text(start, end),
				Position:    s.position,
				StartOffset: startOffset,
				EndOffset:   endOffset,
			}
			s.position++
			s.scanner.DiscardBefore(s.scanner.Position())
			return true
		}
		if err == io.EOF {
			return false
		}
		start = s.scanner.Position()
		startOffset = s.offset
		s.scanner.DiscardBefore(start)
	}
}

func (s *whitespaceStream) Token() Token { return s.token }
func (s *whitespaceStream) Err() error   { return s.err }
