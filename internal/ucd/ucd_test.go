package ucd

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
	"unicode"
)

func openDB(t testing.TB, version string) *Database {
	t.Helper()
	db, err := New(version)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestLookup(t *testing.T) {
	if _, err := New("unknown"); err == nil {
		t.Fatal("accepted unknown version")
	}
	for _, version := range []string{"9.0.0", "17.0.0"} {
		t.Run(version, func(t *testing.T) {
			db := openDB(t, version)
			for _, r := range []rune{-1, unicode.MaxRune + 1} {
				if db.Lookup(r) != 0 {
					t.Fatalf("non-default properties for %U", r)
				}
			}
			a := db.Lookup('A')
			if a.WordBreak() != WordBreakALetter || a.Script() != ScriptLatin || a.Category() != CategoryLu || a.LineBreak() != LineBreakAL || a.IsEmoji() {
				t.Fatalf("unexpected properties for A: %#x", a)
			}
			if db.Lookup('中').Script() != ScriptHan || db.Lookup('カ').WordBreak() != WordBreakKatakana || db.Lookup(0xd800).Category() != CategoryCs {
				t.Fatal("unexpected script, word break or surrogate category")
			}
			if p := db.Lookup('😀'); !p.IsEmoji() || p.Flags()&FlagEmojiPresentation == 0 {
				t.Fatalf("unexpected emoji flags: %x", p.Flags())
			}
		})
	}
}

func TestVersions(t *testing.T) {
	old, current := openDB(t, "9.0.0"), openDB(t, "17.0.0")
	if old.Lookup(' ').WordBreak() != WordBreakOther || current.Lookup(' ').WordBreak() != WordBreakWSegSpace {
		t.Fatal("unexpected word break for space")
	}
	if old.Lookup('🫠').IsEmoji() || !current.Lookup('🫠').IsEmoji() {
		t.Fatal("unexpected emoji version")
	}
}

// Digests from independently expanding the source ranges using the shared
// enum IDs. Each code point contributes one little-endian uint32 in order.
func TestLookupAllCodePoints(t *testing.T) {
	for version, want := range map[string]string{
		"9.0.0":  "61157d754992855a0cfd7913277ec41bfe13b0cd12e12bdbda1c6ffe5528debb",
		"17.0.0": "d1d305f481945d3b950f4dc83b52b78b4e7ddac7a7ef37635f6d29a9f9c3d89d",
	} {
		db := openDB(t, version)
		data := make([]byte, 0, 4*(unicode.MaxRune+1))
		for r := rune(0); r <= unicode.MaxRune; r++ {
			data = binary.LittleEndian.AppendUint32(data, uint32(db.Lookup(r)))
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != want {
			t.Errorf("Unicode %s: got digest %s, want %s", version, got, want)
		}
	}
}

func TestEmoji11(t *testing.T) {
	if openDB(t, "9.0.0").Lookup('🥳').IsEmoji() || Emoji11('🥳')&FlagEmoji == 0 || Emoji11('🫠')&FlagEmoji != 0 {
		t.Fatal("expected Emoji 11 flags independent of the Unicode 9 and 17 tables")
	}
	if Emoji11(-1) != 0 || Emoji11(unicode.MaxRune+1) != 0 {
		t.Fatal("invalid rune has emoji flags")
	}
	// The standard tokenizer handles the non-pictographic bases separately.
	db := openDB(t, "9.0.0")
	for r := rune(0); r <= unicode.MaxRune; r++ {
		f := Emoji11(r)
		if f&FlagEmoji == 0 || f&(FlagExtendedPictographic|FlagEmojiModifier) != 0 {
			continue
		}
		if r != '#' && r != '*' && (r < '0' || r > '9') && db.Lookup(r).WordBreak() != WordBreakRegionalIndicator {
			t.Fatalf("unexpected non-pictographic emoji %U", r)
		}
	}
}
