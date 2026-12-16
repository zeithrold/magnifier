package analysis

import "github.com/zeithrold/magnifier/internal/ucd"

// A state records all still possible continuations of Lucene 9's emoji
// rules. For example, ZWJ can extend the last element and start a join.
type emojiState uint16

const (
	emojiStart emojiState = 1 << iota
	leadingZWJ
	keyBase
	keySelector
	keyComplete
	firstRegional
	flagComplete
	pictograph
	modifierBase
	modified
	presentation
	join
	tag
	tagComplete
)

func (s emojiState) accepts() bool {
	return s&(keyComplete|flagComplete|pictograph|modified|presentation|tagComplete) != 0
}

func (s emojiState) next(r rune, wb ucd.WordBreak) emojiState {
	const zwj = '\u200d'
	const vs16 = '\ufe0f'
	regional := wb == ucd.WordBreakRegionalIndicator
	var next emojiState

	// RegionalIndicatorEx includes all WB4 extensions. Other emoji macros
	// handle text and emoji presentation selectors explicitly.
	if wb == ucd.WordBreakExtend || wb == ucd.WordBreakFormat || wb == ucd.WordBreakZWJ {
		next |= s & (firstRegional | flagComplete)
		if r != '\ufe0e' && r != vs16 {
			next |= s & (keyBase | keyComplete | pictograph | modifierBase | modified)
		}
	}
	if s == emojiStart {
		switch {
		case r >= '0' && r <= '9' || r == '#' || r == '*':
			return keyBase
		case regional:
			return firstRegional
		}
	}
	if s&firstRegional != 0 && regional {
		return flagComplete
	}
	if s&keyBase != 0 && r == vs16 {
		next |= keySelector
	}
	if s&(keyBase|keySelector) != 0 && r == '\u20e3' {
		next |= keyComplete
	}

	if s&pictograph != 0 && r == vs16 {
		next |= presentation
	}
	const element = pictograph | modified | presentation
	if r == zwj {
		if s&(emojiStart|leadingZWJ) != 0 {
			next |= leadingZWJ
		}
		if s&(element|join) != 0 {
			next |= join
		}
	}
	if s&(element|tag) != 0 && r >= '\U000e0020' && r <= '\U000e007e' {
		next |= tag
	}
	if s&tag != 0 && r == '\U000e007f' {
		next |= tagComplete
	}

	if s&(emojiStart|leadingZWJ|join|modifierBase) == 0 {
		return next
	}
	flags := ucd.Emoji11(r)
	if flags&ucd.FlagEmojiModifier != 0 {
		if s&(emojiStart|join|modifierBase) != 0 {
			next |= modified
		}
		return next
	}
	// In Emoji 11 every Emoji outside Extended_Pictographic is a key
	// base, regional indicator or modifier, all handled separately above.
	if s&(emojiStart|leadingZWJ|join) != 0 && flags&ucd.FlagExtendedPictographic != 0 {
		next |= pictograph
		if flags&ucd.FlagEmojiModifierBase != 0 {
			next |= modifierBase
		}
	}
	return next
}
