package analysis

import (
	"errors"
	"strings"
	"testing"
)

func TestWhitespaceTokenizer(t *testing.T) {
	for _, text := range []string{"", " \n\t\u3000"} {
		s := WhitespaceTokenizer(strings.NewReader(text))
		if s.Next() || s.Err() != nil {
			t.Fatalf("expected empty stream for %q", text)
		}
	}
	s := WhitespaceTokenizer(strings.NewReader("  Go,\tGo\nfast!  "))
	checkTokens(t, s, Token{"Go,", 0, 2, 5, TokenWord}, Token{"Go", 1, 6, 8, TokenWord}, Token{"fast!", 2, 9, 14, TokenWord})
}

func TestAnalyzer(t *testing.T) {
	a := Analyzer{Tokenizer: WhitespaceTokenizer, Filters: []TokenFilter{LowercaseFilter}}
	s := a.Analyze(strings.NewReader("Go\u3000猫😀\tİ"))
	checkTokens(t, a.Analyze(strings.NewReader("NEW")), Token{"new", 0, 0, 3, TokenWord})
	checkTokens(t, s, Token{"go", 0, 0, 2, TokenWord}, Token{"猫😀", 1, 3, 6, TokenWord}, Token{"i", 2, 7, 8, TokenWord})
}

func checkTokens(t *testing.T, stream TokenStream, want ...Token) {
	t.Helper()
	for _, expected := range want {
		if !stream.Next() {
			t.Fatalf("stream ended before %v: %v", expected, stream.Err())
		}
		if got := stream.Token(); got != expected {
			t.Fatalf("got %+v, want %+v", got, expected)
		}
	}
	if stream.Next() || stream.Next() || stream.Err() != nil {
		t.Fatalf("expected clean exhaustion, got %v", stream.Err())
	}
}

type failingStream struct {
	TokenStream
	failure error
	err     error
}

func (s *failingStream) Next() bool {
	if s.TokenStream.Next() {
		return true
	}
	s.err = s.failure
	return false
}

func (s *failingStream) Err() error { return s.err }

func TestFilterPropagatesError(t *testing.T) {
	failure := errors.New("analysis failed")
	s := LowercaseFilter(LowercaseFilter(&failingStream{TokenStream: WhitespaceTokenizer(strings.NewReader("GO")), failure: failure}))
	if !s.Next() || s.Token().Term != "go" || s.Err() != nil {
		t.Fatal("expected token before failure")
	}
	if s.Next() || !errors.Is(s.Err(), failure) {
		t.Fatalf("expected original error, got %v", s.Err())
	}
}
