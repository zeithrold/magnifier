package analysis

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf16"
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

func TestStandardConnectors(t *testing.T) {
	for _, tc := range []struct {
		text string
		typ  TokenType
	}{
		{"hello_world", TokenAlphanum},
		{"_hello__", TokenAlphanum},
		{"𐐀_𐐀", TokenAlphanum},
		{"a\u203fb", TokenAlphanum},
		{"___123", TokenNum},
		{"_123_456_", TokenNum},
		{"1_2.3", TokenNum},
		{"a_2.3", TokenAlphanum},
		{"カ_ナ", TokenAlphanum},
		{"_カナ", TokenAlphanum},
		{"한국_", TokenAlphanum},
		{"123_カナ_한", TokenAlphanum},
		{"_\u0301a", TokenAlphanum},
	} {
		t.Run(tc.text, func(t *testing.T) {
			checkTokens(t, StandardTokenizer(iotest.OneByteReader(strings.NewReader(tc.text))),
				Token{tc.text, 0, 0, len(utf16.Encode([]rune(tc.text))), tc.typ})
		})
	}
}

func TestStandardIgnoreFallback(t *testing.T) {
	checkTokens(t, StandardTokenizer(strings.NewReader("___")))
	checkTokens(t, StandardTokenizer(strings.NewReader("___ hello ___中_!a")),
		Token{"hello", 0, 4, 9, TokenAlphanum}, Token{"中", 1, 13, 14, TokenIdeographic}, Token{"a", 2, 16, 17, TokenAlphanum})
	// Only the first connector can be ignored. The remaining 254 form
	// a valid token with the final letter, across the scanner refill.
	text := strings.Repeat(" ", 4094) + strings.Repeat("_", 255) + "a"
	checkTokens(t, StandardTokenizer(strings.NewReader(text)),
		Token{text[4095:], 0, 4095, 4350, TokenAlphanum})
}

func TestStandardHebrewQuotes(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []Token
	}{
		{"אב' a' א'", []Token{
			{"אב'", 0, 0, 3, TokenAlphanum},
			{"a", 1, 4, 5, TokenAlphanum},
			{"א'", 2, 7, 9, TokenAlphanum},
		}},
		{`צה"ל א"ב א"`, []Token{
			{`צה"ל`, 0, 0, 4, TokenAlphanum},
			{`א"ב`, 1, 5, 8, TokenAlphanum},
			{"א", 2, 9, 10, TokenAlphanum},
		}},
		{`א"x x"א`, []Token{
			{"א", 0, 0, 1, TokenAlphanum},
			{"x", 1, 2, 3, TokenAlphanum},
			{"x", 2, 4, 5, TokenAlphanum},
			{"א", 3, 6, 7, TokenAlphanum},
		}},
		{"א\u05b7\"\u200dב א\u05b7'\u05b7", []Token{
			{"א\u05b7\"\u200dב", 0, 0, 5, TokenAlphanum},
			{"א\u05b7'\u05b7", 1, 6, 10, TokenAlphanum},
		}},
		{"_א' 1בג abcא don't 1'000", []Token{
			{"_א'", 0, 0, 3, TokenAlphanum},
			{"1בג", 1, 4, 7, TokenAlphanum},
			{"abcא", 2, 8, 12, TokenAlphanum},
			{"don't", 3, 13, 18, TokenAlphanum},
			{"1'000", 4, 19, 24, TokenNum},
		}},
	} {
		t.Run(tc.text, func(t *testing.T) {
			checkTokens(t, StandardTokenizer(iotest.OneByteReader(strings.NewReader(tc.text))), tc.want...)
		})
	}
}

func TestStandardSoutheastAsian(t *testing.T) {
	for _, text := range []string{"ฉันรักประเทศไทย", "ພາສາລາວ", "မြန်မာ", "ខ្មែរ", "กລកက", "ก\u0301ข", "\u0e31ก"} {
		t.Run(text, func(t *testing.T) {
			checkTokens(t, StandardTokenizer(iotest.OneByteReader(strings.NewReader(text))),
				Token{text, 0, 0, len(utf16.Encode([]rune(text))), TokenSoutheastAsian})
		})
	}
	checkTokens(t, StandardTokenizer(strings.NewReader("a\u0e31ไทย๑๒中 ก")),
		Token{"a\u0e31", 0, 0, 2, TokenAlphanum},
		Token{"ไทย", 1, 2, 5, TokenSoutheastAsian},
		Token{"๑๒", 2, 5, 7, TokenNum},
		Token{"中", 3, 7, 8, TokenIdeographic},
		Token{"ก", 4, 9, 10, TokenSoutheastAsian})
}
