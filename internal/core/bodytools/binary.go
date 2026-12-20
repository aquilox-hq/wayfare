package bodytools

import (
	"bytes"
	"mime"
	"strings"
	"unicode/utf8"
)

// sniffBytes is how much of a body's start Binary looks at.
const sniffBytes = 8 << 10

// Binary says whether a body is data rather than text, from its first bytes
// and its Content-Type. A body that says it is text is binary only if it holds
// a NUL byte, which text never does: a text in an older encoding, such as
// Latin-1, is not valid UTF-8 but is still text. A body that does not say it
// is text is binary if it holds a NUL or is not valid UTF-8.
func Binary(head []byte, contentType string) bool {
	if len(head) > sniffBytes {
		// a character cut where the look stops is not a mistake
		head = WholeRunes(head[:sniffBytes])
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return true
	}
	if saysText(contentType) {
		return false
	}
	return !utf8.Valid(head)
}

// saysText says whether a Content-Type names text.
func saysText(contentType string) bool {
	media, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	if strings.HasPrefix(media, "text/") || strings.HasSuffix(media, "+json") || strings.HasSuffix(media, "+xml") {
		return true
	}
	switch media {
	case "application/json", "application/xml", "application/javascript", "application/ecmascript",
		"application/x-www-form-urlencoded", "application/graphql", "application/yaml", "application/x-yaml",
		"application/x-ndjson", "application/jsonl", "image/svg+xml":
		return true
	}
	return false
}

// HexRow is how many bytes one line of Hex shows.
const HexRow = 16

// Hex lays out bytes as a hex dump, one line for each HexRow bytes: where the
// line starts in the body, counted from offset, then the bytes in hex, then
// them as text, with a dot for each that is not printable ASCII:
//
//	00000000  48 65 6c 6c 6f 0a 00 ff                           |Hello...|
func Hex(data []byte, offset int64) string {
	const digits = "0123456789abcdef"
	// a line is 78 characters: offset 8, two spaces, 16 bytes of 3 and a gap, two bars, 16 characters, a newline
	out := make([]byte, 0, (len(data)/HexRow+1)*78)
	for start := 0; start < len(data); start += HexRow {
		row := data[start:min(start+HexRow, len(data))]
		at := uint64(offset) + uint64(start)
		for shift := 28; shift >= 0; shift -= 4 {
			out = append(out, digits[at>>shift&0xf])
		}
		out = append(out, ' ', ' ')
		for i := range HexRow {
			if i < len(row) {
				out = append(out, digits[row[i]>>4], digits[row[i]&0xf], ' ')
			} else {
				out = append(out, ' ', ' ', ' ')
			}
			if i == HexRow/2-1 {
				out = append(out, ' ') // a gap between the two halves of the row
			}
		}
		out = append(out, ' ', '|')
		for _, b := range row {
			if b >= 0x20 && b < 0x7f {
				out = append(out, b)
			} else {
				out = append(out, '.')
			}
		}
		out = append(out, '|', '\n')
	}
	return string(out)
}
