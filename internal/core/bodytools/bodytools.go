// Package bodytools works on a response's body as a stream, so that a body of
// many megabytes is never held whole: indenting JSON, and reading it a page at
// a time.
package bodytools

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

// indent is one level of indentation, as the screen indents JSON (lib/json.ts).
const indent = "  "

// What the scanner expects next.
type expect int

const (
	aValue      expect = iota // at the start, after a colon, after [ or a comma in an array
	aKey                      // after { or a comma in an object
	aColon                    // after a key
	aCommaOrEnd               // after a value in an array or object
	another                   // after a whole value at the top: only another one, as in JSON Lines
)

// scanner indents JSON as it reads it. It checks the JSON's shape (brackets,
// keys, colons, commas, literals) but is lenient within a number or a string
// escape, which it copies as they are: it is for reading a body, not judging it.
type scanner struct {
	in    *bufio.Reader
	out   *bufio.Writer
	at    int64  // bytes read, for an error to say where
	open  []byte // the brackets inside which it is: '{' or '['
	state expect
}

// Pretty writes the JSON that r holds, indented. It reads it once, holding
// only how deep it is, so a body of any size can be indented. Several values one
// after another, as in JSON Lines, are written one under another. JSON that is
// not valid stops it with an error, after what it wrote so far.
func Pretty(r io.Reader, w io.Writer) error {
	s := &scanner{in: bufio.NewReaderSize(r, 64<<10), out: bufio.NewWriterSize(w, 64<<10)}
	err := s.scan()
	if flushErr := s.out.Flush(); err == nil {
		err = flushErr
	}
	return err
}

func (s *scanner) scan() error {
	started := false
	for {
		b, err := s.next()
		if errors.Is(err, io.EOF) {
			if !started {
				return errors.New("there is no JSON")
			}
			if len(s.open) > 0 || s.state != another {
				return errors.New("the JSON ends before it is closed")
			}
			return nil
		}
		if err != nil {
			return err
		}
		switch s.state {
		case another:
			s.put('\n')
			fallthrough
		case aValue:
			started = true
			if err := s.value(b); err != nil {
				return err
			}
		case aKey:
			if b != '"' {
				return s.wrong("a key")
			}
			if err := s.text(); err != nil {
				return err
			}
			s.state = aColon
		case aColon:
			if b != ':' {
				return s.wrong("a colon")
			}
			s.puts(": ")
			s.state = aValue
		case aCommaOrEnd:
			top := s.open[len(s.open)-1]
			switch {
			case b == ',':
				s.put(',')
				s.newline()
				s.state = aValue
				if top == '{' {
					s.state = aKey
				}
			case b == closer(top):
				s.open = s.open[:len(s.open)-1]
				s.newline()
				s.put(b)
				s.ended()
			default:
				return s.wrong("a comma or " + string(closer(top)))
			}
		}
	}
}

// value writes a value that starts with b.
func (s *scanner) value(b byte) error {
	switch {
	case b == '{' || b == '[':
		s.put(b)
		// an empty one stays on its line, as {} or []
		next, err := s.next()
		if err != nil {
			return s.ends(err)
		}
		if next == closer(b) {
			s.put(next)
			s.ended()
			return nil
		}
		s.unread()
		s.open = append(s.open, b)
		s.newline()
		s.state = aValue
		if b == '{' {
			s.state = aKey
		}
		return nil
	case b == '"':
		if err := s.text(); err != nil {
			return err
		}
	case b == '-' || (b >= '0' && b <= '9'):
		if err := s.number(b); err != nil {
			return err
		}
	case b == 't' || b == 'f' || b == 'n':
		if err := s.literal(b); err != nil {
			return err
		}
	default:
		return s.wrong("a value")
	}
	s.ended()
	return nil
}

// ended moves on after a whole value.
func (s *scanner) ended() {
	s.state = aCommaOrEnd
	if len(s.open) == 0 {
		s.state = another
	}
}

// text copies a string, whose opening quote was read, to its closing one.
func (s *scanner) text() error {
	s.put('"')
	for {
		b, err := s.in.ReadByte()
		if err != nil {
			return s.ends(err)
		}
		s.at++
		if b < 0x20 {
			return s.wrong("the end of the string")
		}
		s.put(b)
		switch b {
		case '"':
			return nil
		case '\\':
			escaped, err := s.in.ReadByte()
			if err != nil {
				return s.ends(err)
			}
			s.at++
			s.put(escaped)
		}
	}
}

// number copies a number, which starts with first, as it is written.
func (s *scanner) number(first byte) error {
	s.put(first)
	for {
		b, err := s.in.ReadByte()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		s.at++
		if (b < '0' || b > '9') && b != '.' && b != 'e' && b != 'E' && b != '+' && b != '-' {
			s.unread()
			return nil
		}
		s.put(b)
	}
}

// literal checks and copies true, false or null, which starts with first.
func (s *scanner) literal(first byte) error {
	word := "null"
	switch first {
	case 't':
		word = "true"
	case 'f':
		word = "false"
	}
	for i := 1; i < len(word); i++ {
		b, err := s.in.ReadByte()
		if err != nil {
			return s.ends(err)
		}
		s.at++
		if b != word[i] {
			return s.wrong(word)
		}
	}
	s.puts(word)
	return nil
}

// next is the next byte that is not white space.
func (s *scanner) next() (byte, error) {
	for {
		b, err := s.in.ReadByte()
		if err != nil {
			return 0, err
		}
		s.at++
		if b != ' ' && b != '\t' && b != '\n' && b != '\r' {
			return b, nil
		}
	}
}

// unread puts back the byte just read, which bufio allows once.
func (s *scanner) unread() {
	_ = s.in.UnreadByte()
	s.at--
}

// put and puts write to out. A bufio.Writer keeps its first error and returns
// it from Flush, which Pretty does at the end, so each write need not be checked.
func (s *scanner) put(b byte)    { _ = s.out.WriteByte(b) }
func (s *scanner) puts(t string) { _, _ = s.out.WriteString(t) }

func (s *scanner) newline() {
	s.put('\n')
	for range s.open {
		s.puts(indent)
	}
}

func (s *scanner) wrong(wanted string) error {
	return fmt.Errorf("not valid JSON: %s was expected at byte %d", wanted, s.at)
}

func (s *scanner) ends(err error) error {
	if errors.Is(err, io.EOF) {
		return errors.New("the JSON ends before it is closed")
	}
	return err
}

func closer(open byte) byte {
	if open == '{' {
		return '}'
	}
	return ']'
}

// WholeRunes is the start of p that ends with a whole character, so that a page
// of text cut at a byte count does not split one: the bytes of an unfinished
// UTF-8 character at its end are left for the next page. Bytes that are not
// UTF-8 at all are kept, as no more of them will make a character.
func WholeRunes(p []byte) []byte {
	// a character is at most utf8.UTFMax bytes, so its start is that close to the end
	for back := 1; back <= utf8.UTFMax && back <= len(p); back++ {
		at := len(p) - back
		if utf8.RuneStart(p[at]) {
			if !utf8.FullRune(p[at:]) {
				return p[:at]
			}
			return p
		}
	}
	return p
}
