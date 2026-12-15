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
	classCount
)

func classify(r rune) charClass {
	// Lucene's NumericEx also includes the fullwidth decimal digits.
	if r >= '０' && r <= '９' {
		return digit
	}
	switch standardUCD.Lookup(r).WordBreak() {
	case ucd.WordBreakALetter:
		return letter
	case ucd.WordBreakNumeric:
		return digit
	case ucd.WordBreakMidNumLet, ucd.WordBreakSingleQuote:
		return midBoth
	case ucd.WordBreakMidLetter:
		return midLetter
	case ucd.WordBreakMidNum:
		return midNumber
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
)

// Missing transitions are dead. WB5–12 allow adjacent letters and digits,
// but a middle punctuation mark requires matching classes on both sides.
// Keep numeric-only paths separate so "3.14" and "v3.14" get different types.
var transitions = [...][classCount]wordState{
	initial:         {letter: inLetters, digit: inNumber},
	inLetters:       {letter: inLetters, digit: inMixedDigits, midBoth: afterLetterMark, midLetter: afterLetterMark},
	inNumber:        {letter: inLetters, digit: inNumber, midBoth: afterNumberMark, midNumber: afterNumberMark},
	inMixedDigits:   {letter: inLetters, digit: inMixedDigits, midBoth: afterMixedMark, midNumber: afterMixedMark},
	afterLetterMark: {letter: inLetters},
	afterNumberMark: {digit: inNumber},
	afterMixedMark:  {digit: inMixedDigits},
}

func (state wordState) accept() (TokenType, bool) {
	switch state {
	case inLetters, inMixedDigits:
		return TokenAlphanum, true
	case inNumber:
		return TokenNum, true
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

// StandardTokenizer currently implements the letter and number subset of UAX #29.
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
