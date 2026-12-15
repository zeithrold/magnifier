package analysis

import (
	"io"
	"slices"
	"unicode/utf8"
)

// Cursor is an absolute byte offset obtained from Scanner.Position.
type Cursor int64

// Scanner reads UTF-8 and retains bytes for lookahead and backtracking.
// Call DiscardBefore when earlier cursors are no longer needed.
type Scanner struct {
	reader io.Reader
	buf    []byte
	base   Cursor // absolute offset of buf[0]
	start  int    // first retained byte
	pos    int    // next byte to decode
	err    error  // reported after buffered data
}

func NewScanner(r io.Reader) *Scanner {
	return &Scanner{reader: r, buf: make([]byte, 0, 4096)}
}

func (s *Scanner) Position() Cursor { return s.base + Cursor(s.pos) }

// SeekTo restores a retained cursor from this scanner.
func (s *Scanner) SeekTo(c Cursor) {
	s.pos = s.index(c)
}

// Text returns a copy of the original bytes in [start, end).
func (s *Scanner) Text(start, end Cursor) string {
	return string(s.buf[s.index(start):s.index(end)])
}

// DiscardBefore invalidates cursors before c. It cannot discard unread data.
func (s *Scanner) DiscardBefore(c Cursor) {
	i := s.index(c)
	if i > s.pos {
		panic("analysis: discard past current position")
	}
	s.start = i
}

func (s *Scanner) index(c Cursor) int {
	if c < s.base+Cursor(s.start) || c > s.base+Cursor(len(s.buf)) {
		panic("analysis: cursor outside retained buffer")
	}
	return int(c - s.base)
}

// Next consumes one rune. Malformed UTF-8 consumes one byte per RuneError.
func (s *Scanner) Next() (rune, error) {
	for s.err == nil && !utf8.FullRune(s.buf[s.pos:]) {
		s.refill()
	}
	if s.pos == len(s.buf) {
		return 0, s.err
	}
	r, size := utf8.DecodeRune(s.buf[s.pos:])
	s.pos += size
	return r, nil
}

func (s *Scanner) refill() {
	if len(s.buf) == cap(s.buf) {
		if s.start > 0 {
			n := copy(s.buf, s.buf[s.start:])
			s.buf = s.buf[:n]
			s.base += Cursor(s.start)
			s.pos -= s.start
			s.start = 0
		} else {
			s.buf = slices.Grow(s.buf, 1)
		}
	}

	for range 100 {
		n, err := s.reader.Read(s.buf[len(s.buf):cap(s.buf)])
		if n > 0 || err != nil {
			s.buf = s.buf[:len(s.buf)+n]
			s.err = err
			return
		}
	}
	s.err = io.ErrNoProgress
}
