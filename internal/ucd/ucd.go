// Package ucd provides versioned Unicode properties for text analysis.
package ucd

//go:generate go run gen.go

import (
	"fmt"
	"unicode"
)

// Properties packs Word_Break, Line_Break, General_Category, Script and
// independent emoji flags into 5, 6, 5, 8 and 8 bits. IDs are not a wire format.
type Properties uint32

type WordBreak uint8
type LineBreak uint8
type Category uint8
type Script uint8
type Flags uint8

func (p Properties) WordBreak() WordBreak { return WordBreak(p & 31) }
func (p Properties) LineBreak() LineBreak { return LineBreak(p >> 5 & 63) }
func (p Properties) Category() Category   { return Category(p >> 11 & 31) }
func (p Properties) Script() Script       { return Script(p >> 16) }
func (p Properties) Flags() Flags         { return Flags(p >> 24) }
func (p Properties) IsEmoji() bool        { return p.Flags()&FlagEmoji != 0 }

// Database is a read-only view of a generated table.
type Database struct {
	blocks *[17408]uint16
	data   [][64]Properties
}

// New selects a bundled UCD version without copying the tables.
func New(version string) (*Database, error) {
	switch version {
	case "9.0.0":
		return &Database{&blocks9, data9[:]}, nil
	case "17.0.0":
		return &Database{&blocks17, data17[:]}, nil
	default:
		return nil, fmt.Errorf("unsupported Unicode version %q", version)
	}
}

// Lookup returns default properties outside the Unicode code point range.
// Surrogate code points retain their UCD category Cs.
func (db *Database) Lookup(r rune) Properties {
	if uint32(r) > unicode.MaxRune {
		return 0
	}
	return db.data[db.blocks[r>>6]][r&63]
}

// Emoji11 returns the independent Emoji 11.0 properties used by Lucene 9.
func Emoji11(r rune) Flags {
	if uint32(r) > unicode.MaxRune {
		return 0
	}
	return emojiData11[emojiBlocks11[r>>6]][r&63]
}
