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

func TestStandardCJK(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []Token
	}{
		{"仮名遣い カタカナ", []Token{
			{"仮", 0, 0, 1, TokenIdeographic},
			{"名", 1, 1, 2, TokenIdeographic},
			{"遣", 2, 2, 3, TokenIdeographic},
			{"い", 3, 3, 4, TokenHiragana},
			{"カタカナ", 4, 5, 9, TokenKatakana},
		}},
		{"𠀀中！かなコーヒー훈민정음", []Token{
			{"𠀀", 0, 0, 2, TokenIdeographic},
			{"中", 1, 2, 3, TokenIdeographic},
			{"か", 2, 4, 5, TokenHiragana},
			{"な", 3, 5, 6, TokenHiragana},
			{"コーヒー", 4, 6, 10, TokenKatakana},
			{"훈민정음", 5, 10, 14, TokenHangul},
		}},
		{"한국abc a한 2한 한.글 한.", []Token{
			{"한국abc", 0, 0, 5, TokenAlphanum},
			{"a한", 1, 6, 8, TokenAlphanum},
			{"2한", 2, 9, 11, TokenAlphanum},
			{"한.글", 3, 12, 15, TokenAlphanum},
			{"한", 4, 16, 17, TokenHangul},
		}},
		{"さ\u3099サ\u3099壹\u3099아\u3099", []Token{
			{"さ\u3099", 0, 0, 2, TokenHiragana},
			{"サ\u3099", 1, 2, 4, TokenKatakana},
			{"壹\u3099", 2, 4, 6, TokenIdeographic},
			{"아\u3099", 3, 6, 8, TokenHangul},
		}},
	} {
		t.Run(tc.text, func(t *testing.T) {
			checkTokens(t, StandardTokenizer(iotest.OneByteReader(strings.NewReader(tc.text))), tc.want...)
		})
	}
}

func TestStandardExtensions(t *testing.T) {
	text := "a.\u0301b 1.\u200d2 a.\u200e1"
	checkTokens(t, StandardTokenizer(strings.NewReader(text)),
		Token{"a.\u0301b", 0, 0, 4, TokenAlphanum},
		Token{"1.\u200d2", 1, 5, 9, TokenNum},
		Token{"a", 2, 10, 11, TokenAlphanum},
		Token{"1", 3, 13, 14, TokenNum})
}
