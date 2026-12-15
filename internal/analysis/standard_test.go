package analysis

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestStandardTokenizer(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []Token
	}{
		{"", nil},
		{" ... ! ", nil},
		{"main.go 3.14", []Token{
			{"main.go", 0, 0, 7, TokenAlphanum},
			{"3.14", 1, 8, 12, TokenNum},
		}},
		{"main. go..x.", []Token{
			{"main", 0, 0, 4, TokenAlphanum},
			{"go", 1, 6, 8, TokenAlphanum},
			{"x", 2, 10, 11, TokenAlphanum},
		}},
		{"a.1 2.b", []Token{
			{"a", 0, 0, 1, TokenAlphanum},
			{"1", 1, 2, 3, TokenNum},
			{"2", 2, 4, 5, TokenNum},
			{"b", 3, 6, 7, TokenAlphanum},
		}},
		{"v3.14 42x 1,000 don't", []Token{
			{"v3.14", 0, 0, 5, TokenAlphanum},
			{"42x", 1, 6, 9, TokenAlphanum},
			{"1,000", 2, 10, 15, TokenNum},
			{"don't", 3, 16, 21, TokenAlphanum},
		}},
		{"é.𐐀!９", []Token{
			{"é.𐐀", 0, 0, 4, TokenAlphanum},
			{"９", 1, 5, 6, TokenNum},
		}},
	} {
		t.Run(tc.text, func(t *testing.T) {
			checkTokens(t, StandardTokenizer(iotest.OneByteReader(strings.NewReader(tc.text))), tc.want...)
		})
	}
}

func TestStandardTokenLimit(t *testing.T) {
	prefix := strings.Repeat("a", 254)
	for _, tc := range []struct {
		suffix string
		want   Token
	}{
		{".go", Token{"go", 1, 255, 257, TokenAlphanum}},
		{"𐐀x", Token{"𐐀x", 1, 254, 257, TokenAlphanum}},
	} {
		checkTokens(t, StandardTokenizer(strings.NewReader(prefix+tc.suffix)),
			Token{prefix, 0, 0, 254, TokenAlphanum}, tc.want)
	}
	long := strings.Repeat("1", 255)
	checkTokens(t, StandardTokenizer(strings.NewReader(long+"2")),
		Token{long, 0, 0, 255, TokenNum}, Token{"2", 1, 255, 256, TokenNum})
}

func TestStandardBacktrackAcrossRefill(t *testing.T) {
	text := strings.Repeat(" ", 4094) + "a.1"
	checkTokens(t, StandardTokenizer(strings.NewReader(text)),
		Token{"a", 0, 4094, 4095, TokenAlphanum}, Token{"1", 1, 4096, 4097, TokenNum})
}

func TestStandardReaderError(t *testing.T) {
	failure := errors.New("read failed")
	s := StandardTokenizer(io.MultiReader(strings.NewReader("Go partial."), iotest.ErrReader(failure)))
	if !s.Next() || s.Token().Term != "Go" || s.Next() || s.Next() || !errors.Is(s.Err(), failure) {
		t.Fatalf("expected one complete token followed by read failure, got %+v, %v", s.Token(), s.Err())
	}
}
