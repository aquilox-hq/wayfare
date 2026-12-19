package bodytools

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

// chunk is how much of a body Search reads at a time.
const chunk = 256 << 10

// around is how many bytes of a hit's line a Match shows on each side of it.
const around = 40

// Match is one place a search found.
type Match struct {
	// Offset is where the hit starts, in bytes, to know which page holds it.
	Offset int64 `json:"offset"`
	// At is where it starts in the text the screen is given: counted in UTF-16
	// units, as JavaScript counts a string, with a byte that is not UTF-8
	// counted as the one character that stands in for it.
	At   int64  `json:"at"`
	Line int    `json:"line"` // the line it is on, from 1
	Text string `json:"text"` // the hit with some of its line on each side
}

// Search finds where query is in what r holds, ignoring the case of A to Z,
// and gives the first limit places, and whether there are more. Cancelling
// ctx stops it.
func Search(ctx context.Context, r io.Reader, query string, limit int) ([]Match, bool, error) {
	if query == "" {
		return nil, false, nil
	}
	want := asciiLower([]byte(query))
	s := counter{line: 1}
	var found []Match
	// The end of each chunk is carried into the next, so that a hit across two
	// chunks is found, and a character across two is counted whole.
	var carried, lower []byte
	buf := make([]byte, chunk)
	for {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		n, err := io.ReadFull(r, buf)
		end := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
		if err != nil && !end {
			return nil, false, err
		}
		text := append(carried, buf[:n]...)
		lower = asciiLower(append(lower[:0], text...))
		// Hits that start before keep are searched in this chunk; the rest of
		// it, too short to hold the query, is carried.
		keep := len(text)
		if !end {
			keep = max(0, len(text)-len(want)+1)
			// never in the middle of a character, which is counted on the next round
			for keep > 0 && keep < len(text) && !utf8.RuneStart(text[keep]) {
				keep--
			}
		}
		from := 0
		for {
			hit := bytes.Index(lower[from:], want)
			if hit < 0 || from+hit >= keep {
				break
			}
			at := from + hit
			s.count(text[s.done:at])
			if len(found) == limit {
				return found, true, nil
			}
			found = append(found, Match{Offset: s.offset, At: s.units, Line: s.line, Text: snippet(text, at, len(want))})
			from = at + 1
		}
		s.count(text[s.done:keep])
		if end {
			return found, false, nil
		}
		// text may be carried's array, so the rest is copied to the front of a new one
		carried = append(make([]byte, 0, chunk+len(want)), text[keep:]...)
		s.done = 0
	}
}

// counter counts where a search is in the body: bytes, UTF-16 units and lines.
type counter struct {
	offset int64 // bytes counted before this chunk's done
	units  int64
	line   int
	done   int // how far into the current chunk is counted
}

func (c *counter) count(p []byte) {
	for len(p) > 0 {
		r, size := utf8.DecodeRune(p)
		switch {
		case r == '\n':
			c.line++
			c.units++
		case r > 0xFFFF:
			c.units += 2 // a pair of UTF-16 units
		default:
			c.units++ // RuneError for a byte that is not UTF-8 is one unit, as on screen
		}
		c.offset += int64(size)
		c.done += size
		p = p[size:]
	}
}

// snippet is a hit with some of its line on each side, cut at whole characters.
func snippet(text []byte, at, length int) string {
	start := max(0, at-around)
	if i := bytes.LastIndexByte(text[start:at], '\n'); i >= 0 {
		start += i + 1
	}
	for start < at && !utf8.RuneStart(text[start]) {
		start++
	}
	end := min(len(text), at+length+around)
	if i := bytes.IndexByte(text[at:end], '\n'); i >= 0 {
		end = at + i
	}
	end = start + len(WholeRunes(text[start:end]))
	return strings.ToValidUTF8(strings.ReplaceAll(string(text[start:end]), "\r", ""), "\uFFFD")
}

// asciiLower lowers A to Z in place and gives p. Only these, so that a byte
// keeps its place: lowering other letters can change their length.
func asciiLower(p []byte) []byte {
	for i, b := range p {
		if b >= 'A' && b <= 'Z' {
			p[i] = b + 'a' - 'A'
		}
	}
	return p
}
