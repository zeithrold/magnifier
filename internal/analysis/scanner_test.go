package analysis

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf8"
)

func TestScannerRetainedCursors(t *testing.T) {
	s := NewScanner(strings.NewReader("ab猫😀!"))
	s.buf = make([]byte, 0, 4) // split 猫, compact, then grow for 😀
	read := func(want string) {
		t.Helper()
		for _, r := range want {
			got, err := s.Next()
			if err != nil || got != r {
				t.Fatalf("Next = %q, %v, want %q", got, err, r)
			}
		}
	}
	read("ab")
	start := s.Position()
	s.DiscardBefore(start)
	read("猫")
	mark := s.Position()
	read("😀!")
	if start != 2 || mark != 5 || s.Position() != 10 || s.Text(start, mark) != "猫" {
		t.Fatal("unexpected byte offsets or retained text")
	}
	if _, err := s.Next(); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
	s.SeekTo(mark)
	read("😀!")
	s.SeekTo(start)
	read("猫😀!")
}

func TestScannerMalformedUTF8(t *testing.T) {
	s := NewScanner(iotest.OneByteReader(strings.NewReader("\xffa\xe7\x8c")))
	for i, want := range []rune{utf8.RuneError, 'a', utf8.RuneError, utf8.RuneError} {
		r, err := s.Next()
		if r != want || err != nil || s.Position() != Cursor(i+1) {
			t.Fatalf("at %d got %q, %v, position %d", i, r, err, s.Position())
		}
	}
}

func TestWhitespaceStreaming(t *testing.T) {
	text := "  猫😀\u3000Go"
	for _, r := range []io.Reader{
		iotest.OneByteReader(strings.NewReader(text)),
		iotest.DataErrReader(strings.NewReader(text)),
	} {
		checkTokens(t, WhitespaceTokenizer(r), Token{"猫😀", 0, 2, 5, TokenWord}, Token{"Go", 1, 6, 8, TokenWord})
	}
}

func TestWhitespaceLongWord(t *testing.T) {
	long := strings.Repeat("a", 10000)
	want := []Token{{"x", 0, 0, 1, TokenWord}}
	for start := 0; start < len(long); start += 255 {
		end := min(start+255, len(long))
		want = append(want, Token{long[start:end], len(want), start + 2, end + 2, TokenWord})
	}
	checkTokens(t, WhitespaceTokenizer(strings.NewReader("x "+long)), want...)
}

func TestWhitespaceUTF16Limit(t *testing.T) {
	exact := strings.Repeat("猫", 253) + "😀"
	over := strings.Repeat("猫", 254) + "😀"
	r := iotest.OneByteReader(strings.NewReader(exact + "a " + over + "b"))
	checkTokens(t, WhitespaceTokenizer(r),
		Token{exact, 0, 0, 255, TokenWord}, Token{"a", 1, 255, 256, TokenWord},
		Token{over, 2, 257, 513, TokenWord}, Token{"b", 3, 513, 514, TokenWord})
}

func TestWhitespaceReaderError(t *testing.T) {
	failure := errors.New("read failed")
	r := io.MultiReader(strings.NewReader("GO partial"), iotest.ErrReader(failure))
	s := LowercaseFilter(WhitespaceTokenizer(r))
	if !s.Next() || s.Token().Term != "go" || s.Err() != nil {
		t.Fatal("expected complete token before failure")
	}
	if s.Next() || s.Next() || !errors.Is(s.Err(), failure) {
		t.Fatalf("expected read failure without partial token, got %v", s.Err())
	}
}
