// Package analysis turns text into streams of tokens.
package analysis

import "io"

const defaultMaxTokenLength = 255 // UTF-16 code units

type TokenType uint8

const (
	TokenWord TokenType = iota
	TokenAlphanum
	TokenNum
	TokenIdeographic
	TokenHiragana
	TokenKatakana
	TokenHangul
	TokenSoutheastAsian
	TokenEmoji
)

func (t TokenType) String() string {
	switch t {
	case TokenWord:
		return "word"
	case TokenAlphanum:
		return "<ALPHANUM>"
	case TokenNum:
		return "<NUM>"
	case TokenIdeographic:
		return "<IDEOGRAPHIC>"
	case TokenHiragana:
		return "<HIRAGANA>"
	case TokenKatakana:
		return "<KATAKANA>"
	case TokenSoutheastAsian:
		return "<SOUTHEAST_ASIAN>"
	case TokenEmoji:
		return "<EMOJI>"
	case TokenHangul:
		return "<HANGUL>"
	default:
		return "unknown"
	}
}

// Token positions start at zero. Offsets are half-open UTF-16 code unit
// ranges in the original text, not byte indices into a Go string.
type Token struct {
	Term        string
	Position    int
	StartOffset int
	EndOffset   int
	Type        TokenType
}

// TokenStream advances one token at a time. Token is valid after a successful
// Next. Once Next returns false, Err distinguishes failure from exhaustion.
type TokenStream interface {
	Next() bool
	Token() Token
	Err() error
}

type Tokenizer func(io.Reader) TokenStream
type TokenFilter func(TokenStream) TokenStream

// Analyzer builds an independent stream for each input.
type Analyzer struct {
	Tokenizer Tokenizer
	Filters   []TokenFilter
}

func (a Analyzer) Analyze(r io.Reader) TokenStream {
	stream := a.Tokenizer(r)
	for _, filter := range a.Filters {
		stream = filter(stream)
	}
	return stream
}
