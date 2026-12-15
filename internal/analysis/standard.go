package analysis

import (
	"io"
	"unicode/utf16"

	"github.com/zeithrold/magnifier/internal/ucd"
)

// Match the Word_Break data used by Lucene 9.0.
var standardUCD = func() *ucd.Database {
	db, err := ucd.New("9.0.0")
	if err != nil {
		panic(err)
	}
	return db
}()

type charClass uint8

const (
	other charClass = iota
	letter
	digit
	midBoth
	midLetter
	midNumber
	han
	hiragana
	katakana
	hangul
	extension
	classCount
)

func classify(r rune) charClass {
	// Lucene's NumericEx also includes the fullwidth decimal digits.
	if r >= '０' && r <= '９' {
		return digit
	}
	p := standardUCD.Lookup(r)
	switch p.WordBreak() {
	case ucd.WordBreakExtend, ucd.WordBreakFormat, ucd.WordBreakZWJ:
		return extension
	case ucd.WordBreakKatakana:
		return katakana
	case ucd.WordBreakALetter:
		if p.Script() == ucd.ScriptHangul {
			return hangul
		}
		return letter
	case ucd.WordBreakNumeric:
		return digit
	case ucd.WordBreakMidNumLet, ucd.WordBreakSingleQuote:
		return midBoth
	case ucd.WordBreakMidLetter:
		return midLetter
	case ucd.WordBreakMidNum:
		return midNumber
	}
	switch p.Script() {
	case ucd.ScriptHan:
		return han
	case ucd.ScriptHiragana:
		return hiragana
	default:
		return other
	}
}

type wordState uint8

const (
	dead wordState = iota
	initial
	inLetters
	inNumber
	inMixedDigits
	afterLetterMark
	afterNumberMark
	afterMixedMark
	inHan
	inHiragana
	inKatakana
	inHangul
)

// Missing transitions are dead. WB5–12 allow adjacent letters and digits,
// but a middle punctuation mark requires matching classes on both sides.
// Keep numeric-only paths separate so "3.14" and "v3.14" get different types.
// WB4 extensions preserve the current state, including pending punctuation.
var transitions = [...][classCount]wordState{
	initial:         {letter: inLetters, digit: inNumber, han: inHan, hiragana: inHiragana, katakana: inKatakana, hangul: inHangul},
	inLetters:       {letter: inLetters, hangul: inLetters, digit: inMixedDigits, midBoth: afterLetterMark, midLetter: afterLetterMark, extension: inLetters},
	inNumber:        {letter: inLetters, hangul: inLetters, digit: inNumber, midBoth: afterNumberMark, midNumber: afterNumberMark, extension: inNumber},
	inMixedDigits:   {letter: inLetters, hangul: inLetters, digit: inMixedDigits, midBoth: afterMixedMark, midNumber: afterMixedMark, extension: inMixedDigits},
	afterLetterMark: {letter: inLetters, hangul: inLetters, extension: afterLetterMark},
	afterNumberMark: {digit: inNumber, extension: afterNumberMark},
	afterMixedMark:  {digit: inMixedDigits, extension: afterMixedMark},

	// Han and hiragana take one base character. Katakana and Hangul form runs.
	inHan:      {extension: inHan},
	inHiragana: {extension: inHiragana},
	inKatakana: {katakana: inKatakana, extension: inKatakana},
	// Hangul also matches ALetter. A mixed word loses the Hangul-only type.
	inHangul: {hangul: inHangul, letter: inLetters, digit: inMixedDigits, midBoth: afterLetterMark, midLetter: afterLetterMark, extension: inHangul},
}

func (state wordState) accept() (TokenType, bool) {
	switch state {
	case inLetters, inMixedDigits:
		return TokenAlphanum, true
	case inNumber:
		return TokenNum, true
	case inHan:
		return TokenIdeographic, true
	case inHiragana:
		return TokenHiragana, true
	case inKatakana:
		return TokenKatakana, true
	case inHangul:
		return TokenHangul, true
	default:
		return 0, false
	}
}

type standardStream struct {
	scanner  *Scanner
	offset   int
	position int
	token    Token
	err      error
}

// StandardTokenizer currently implements the letter, number and CJK subset of UAX #29.
func StandardTokenizer(r io.Reader) TokenStream {
	return &standardStream{scanner: NewScanner(r)}
}

func (s *standardStream) Next() bool {
	if s.err != nil {
		return false
	}
	sc := s.scanner
	start := sc.Position()
	state := initial
	offset := s.offset
	var mark Cursor
	for offset-s.offset < defaultMaxTokenLength {
		r, err := sc.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			s.err = err
			return false
		}
		offset += utf16.RuneLen(r)
		if offset-s.offset > defaultMaxTokenLength {
			break
		}
		next := transitions[state][classify(r)]
		if next == dead {
			if state != initial {
				break
			}
			// Skip delimiters without retaining an unbounded prefix.
			start = sc.Position()
			sc.DiscardBefore(start)
			s.offset = offset
			continue
		}
		state = next
		if typ, ok := state.accept(); ok {
			mark = sc.Position()
			s.token.Type = typ
			s.token.EndOffset = offset
		}
	}
	if state == initial {
		return false
	}
	// Every live path out of initial has already visited an accepting state.
	sc.SeekTo(mark)
	s.token.Term = sc.Text(start, mark)
	s.token.StartOffset = s.offset
	s.token.Position = s.position
	s.position++
	s.offset = s.token.EndOffset
	sc.DiscardBefore(mark)
	return true
}

func (s *standardStream) Token() Token { return s.token }
func (s *standardStream) Err() error   { return s.err }
