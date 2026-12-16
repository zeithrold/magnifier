package analysis

import (
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf16"
)

func TestEmojiSequences(t *testing.T) {
	for _, text := range []string{
		"😀", "🥳", "👍🏻", "🏽", "❤️", "🇨🇳", "👩🏽‍💻", "👨‍👩‍👧‍👦", "🏳️‍🌈",
		"1️⃣", "#️⃣", "*\u20e3",
		"🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f",
	} {
		t.Run(text, func(t *testing.T) {
			checkTokens(t, StandardTokenizer(iotest.OneByteReader(strings.NewReader(text))),
				Token{text, 0, 0, len(utf16.Encode([]rune(text))), TokenEmoji})
		})
	}
}

func TestEmojiBoundaries(t *testing.T) {
	checkTokens(t, StandardTokenizer(strings.NewReader("a😀👍🏻🇯🇵🇰🇷🇦b")),
		Token{"a", 0, 0, 1, TokenAlphanum}, Token{"😀", 1, 1, 3, TokenEmoji},
		Token{"👍🏻", 2, 3, 7, TokenEmoji}, Token{"🇯🇵", 3, 7, 11, TokenEmoji},
		Token{"🇰🇷", 4, 11, 15, TokenEmoji}, Token{"b", 5, 17, 18, TokenAlphanum})
	checkTokens(t, StandardTokenizer(strings.NewReader("1 1️⃣ 123 # * 1\ufe0f")),
		Token{"1", 0, 0, 1, TokenNum}, Token{"1️⃣", 1, 2, 5, TokenEmoji},
		Token{"123", 2, 6, 9, TokenNum}, Token{"1\ufe0f", 3, 14, 16, TokenNum})
	checkTokens(t, StandardTokenizer(strings.NewReader("❤\ufe0e#\ufe0f 🇦")), Token{"❤", 0, 0, 1, TokenEmoji})
}

func TestEmojiRefill(t *testing.T) {
	prefix := strings.Repeat(" ", 4095)
	checkTokens(t, StandardTokenizer(strings.NewReader(prefix+"👩🏽‍💻!")),
		Token{"👩🏽‍💻", 0, 4095, 4102, TokenEmoji})
}
