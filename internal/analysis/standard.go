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
	hebrew
	singleQuote
	doubleQuote
	digit
	midBoth
	midLetter
	midNumber
	han
	hiragana
	katakana
	hangul
	extension
	connector
	southeastAsian
	classCount
)

func classify(r rune, p ucd.Properties, atStart bool) charClass {
	// Lucene's NumericEx also includes the fullwidth decimal digits.
	if r >= '０' && r <= '９' {
		return digit
	}
	// Some SA marks also have Word_Break=Extend. They can start an SA
	// run, but inside a match they extend the preceding character (WB4).
	if p.LineBreak() == ucd.LineBreakSA && (atStart || p.WordBreak() != ucd.WordBreakExtend) {
		return southeastAsian
	}
	switch p.WordBreak() {
	case ucd.WordBreakExtend, ucd.WordBreakFormat, ucd.WordBreakZWJ:
		return extension
	case ucd.WordBreakExtendNumLet:
		return connector
	case ucd.WordBreakKatakana:
		return katakana
	case ucd.WordBreakALetter:
		if p.Script() == ucd.ScriptHangul {
			return hangul
		}
		return letter
	case ucd.WordBreakNumeric:
		return digit
	case ucd.WordBreakHebrewLetter:
		return hebrew
	case ucd.WordBreakSingleQuote:
		return singleQuote
	case ucd.WordBreakDoubleQuote:
		return doubleQuote
	case ucd.WordBreakMidNumLet:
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
	inHebrew
	afterHebrewDoubleQuote
	afterHebrewQuote
	inNumber
	inMixedDigits
	afterLetterMark
	afterNumberMark
	afterMixedMark
	inHan
	inHiragana
	inKatakana
	inHangul
	prefix
	afterNumberConnector
	afterWordConnector
	inMixedKatakana
	inSoutheastAsian
)

// Missing transitions are dead. WB5–12 allow adjacent letters and digits,
// but a middle punctuation mark requires matching classes on both sides.
// Keep numeric-only paths separate so "3.14" and "v3.14" get different types.
// WB4 extensions preserve the current state, including pending punctuation.
var transitions = [...][classCount]wordState{
	initial: {
		southeastAsian: inSoutheastAsian,
		letter:         inLetters, hebrew: inHebrew, digit: inNumber, connector: prefix,
		han: inHan, hiragana: inHiragana, katakana: inKatakana, hangul: inHangul,
	},
	inLetters: {
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inMixedDigits,
		midBoth: afterLetterMark, singleQuote: afterLetterMark, midLetter: afterLetterMark,
		extension: inLetters, connector: afterWordConnector,
	},
	// WB7a accepts a trailing single quote. WB7b/c require Hebrew on
	// both sides of a double quote, even across WB4 extensions.
	inHebrew: {
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inMixedDigits,
		singleQuote: afterHebrewQuote, doubleQuote: afterHebrewDoubleQuote,
		midBoth: afterLetterMark, midLetter: afterLetterMark,
		extension: inHebrew, connector: afterWordConnector,
	},
	afterHebrewDoubleQuote: {hebrew: afterHebrewQuote, extension: afterHebrewDoubleQuote},
	// Lucene's Hebrew quote rule is a complete unit. Another unit may follow.
	afterHebrewQuote: {
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inMixedDigits,
		extension: afterHebrewQuote, connector: afterWordConnector,
	},
	inNumber: {
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inNumber,
		midBoth: afterNumberMark, singleQuote: afterNumberMark, midNumber: afterNumberMark,
		extension: inNumber, connector: afterNumberConnector,
	},
	inMixedDigits: {
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inMixedDigits,
		midBoth: afterMixedMark, singleQuote: afterMixedMark, midNumber: afterMixedMark,
		extension: inMixedDigits, connector: afterWordConnector,
	},
	afterLetterMark: {letter: inLetters, hebrew: inLetters, hangul: inLetters, extension: afterLetterMark},
	afterNumberMark: {digit: inNumber, extension: afterNumberMark},
	afterMixedMark:  {digit: inMixedDigits, extension: afterMixedMark},

	// Lucene groups consecutive Complex_Context characters without a dictionary.
	inSoutheastAsian: {southeastAsian: inSoutheastAsian, extension: inSoutheastAsian},

	// Han and hiragana take one base character. Katakana and Hangul form runs.
	inHan:      {extension: inHan},
	inHiragana: {extension: inHiragana},
	inKatakana: {katakana: inKatakana, extension: inKatakana, connector: afterWordConnector},
	// Hangul also matches ALetter. A mixed word loses the Hangul-only type.
	inHangul: {
		hangul: inHangul, letter: inLetters, hebrew: inHebrew, digit: inMixedDigits,
		midBoth: afterLetterMark, singleQuote: afterLetterMark, midLetter: afterLetterMark,
		extension: inHangul, connector: afterWordConnector,
	},

	// WB13a/b. A prefix needs a base character. Connectors preserve a
	// numeric-only path but disqualify pure Katakana and Hangul types.
	prefix: {
		connector: prefix, extension: prefix,
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inNumber, katakana: inMixedKatakana,
	},
	afterNumberConnector: {
		connector: afterNumberConnector, extension: afterNumberConnector,
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inNumber, katakana: inMixedKatakana,
	},
	afterWordConnector: {
		connector: afterWordConnector, extension: afterWordConnector,
		letter: inLetters, hebrew: inHebrew, hangul: inLetters, digit: inMixedDigits, katakana: inMixedKatakana,
	},
	inMixedKatakana: {katakana: inMixedKatakana, extension: inMixedKatakana, connector: afterWordConnector},
}

type action uint8

const (
	actionNone action = iota
	actionIgnore
	actionEmit
)

type match struct {
	action action
	end    Cursor
	offset int
	typ    TokenType
}

func (state wordState) accept() (action, TokenType) {
	switch state {
	case inLetters, inHebrew, afterHebrewQuote, inMixedDigits, afterWordConnector, inMixedKatakana:
		return actionEmit, TokenAlphanum
	case inNumber, afterNumberConnector:
		return actionEmit, TokenNum
	case inHan:
		return actionEmit, TokenIdeographic
	case inHiragana:
		return actionEmit, TokenHiragana
	case inKatakana:
		return actionEmit, TokenKatakana
	case inSoutheastAsian:
		return actionEmit, TokenSoutheastAsian
	case inHangul:
		return actionEmit, TokenHangul
	default:
		return actionNone, 0
	}
}

type standardStream struct {
	scanner  *Scanner
	offset   int
	position int
	token    Token
	err      error
}

// StandardTokenizer uses Lucene 9 word and emoji rules.
func StandardTokenizer(r io.Reader) TokenStream {
	return &standardStream{scanner: NewScanner(r)}
}

func (s *standardStream) Next() bool {
	sc := s.scanner
	for s.err == nil {
		start := sc.Position()
		m := s.longestMatch()
		if m.action == actionNone {
			return false
		}
		sc.SeekTo(m.end)
		if m.action == actionEmit {
			s.token = Token{
				Term: sc.Text(start, m.end), Type: m.typ, Position: s.position,
				StartOffset: s.offset, EndOffset: m.offset,
			}
			s.position++
		}
		s.offset = m.offset
		sc.DiscardBefore(m.end)
		if m.action == actionEmit {
			return true
		}
	}
	return false
}

func (s *standardStream) longestMatch() match {
	sc := s.scanner
	state := initial
	emoji := emojiStart
	offset := s.offset
	var best match
	for offset-s.offset < defaultMaxTokenLength {
		r, err := sc.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			s.err = err
			return match{}
		}
		offset += utf16.RuneLen(r)
		if offset-s.offset > defaultMaxTokenLength {
			break
		}
		// The last Lucene rule ignores exactly one code point. A real
		// token wins even at equal length, so record this fallback first.
		if state == initial {
			best = match{action: actionIgnore, end: sc.Position(), offset: offset}
		}
		// Advance both rules over the same input. Length wins first.
		p := standardUCD.Lookup(r)
		if state != dead {
			state = transitions[state][classify(r, p, state == initial)]
		}
		if emoji != 0 {
			emoji = emoji.next(r, p.WordBreak())
		}
		if state == dead && emoji == 0 {
			break
		}
		// Lucene orders emoji before numbers, so a keycap wins a tie.
		if emoji.accepts() {
			best = match{action: actionEmit, end: sc.Position(), offset: offset, typ: TokenEmoji}
		} else if a, typ := state.accept(); a != actionNone {
			best = match{action: a, end: sc.Position(), offset: offset, typ: typ}
		}
	}
	return best
}

func (s *standardStream) Token() Token { return s.token }
func (s *standardStream) Err() error   { return s.err }
