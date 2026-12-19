package curl

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
)

// word is one argument of a command line. quoted says that some of it was in
// quotes, so that a quoted "|" is not mistaken for a pipe.
type word struct {
	text   string
	quoted bool
}

// split reads a command line as a POSIX shell would, but without expanding
// anything: $NAME stays as it is written.
func split(command string) ([]word, error) {
	var words []word
	var b strings.Builder
	var quoted, started bool
	end := func() {
		if started {
			words = append(words, word{b.String(), quoted})
		}
		b.Reset()
		quoted, started = false, false
	}

	in := []rune(command)
	for i := 0; i < len(in); i++ {
		switch c := in[i]; {
		case c == '\\':
			if i++; i == len(in) {
				break
			}
			if in[i] == '\r' && i+1 < len(in) && in[i+1] == '\n' {
				i++
			}
			if in[i] != '\n' { // At the end of a line, it only joins the next line.
				b.WriteRune(in[i])
				started = true
			}
		case c == '\'' || c == '"' || c == '$' && i+1 < len(in) && in[i+1] == '\'':
			ansi := c == '$'
			if ansi {
				i++
				c = '\''
			}
			n, err := unquote(&b, in[i+1:], c, ansi)
			if err != nil {
				return nil, err
			}
			i += n
			quoted, started = true, true
		case unicode.IsSpace(c):
			end()
		default:
			b.WriteRune(c)
			started = true
		}
	}
	end()
	return words, nil
}

// unquote writes what is inside a quote and returns how many runes it read,
// including the closing quote. ansi is the $'…' form, with C escapes.
func unquote(b *strings.Builder, in []rune, quote rune, ansi bool) (int, error) {
	for i := 0; i < len(in); i++ {
		c := in[i]
		if c == quote {
			return i + 1, nil
		}
		if c != '\\' || i+1 == len(in) || quote == '\'' && !ansi {
			b.WriteRune(c)
			continue
		}
		i++
		next := in[i]
		if !ansi {
			// In double quotes, a backslash escapes only these characters.
			switch next {
			case '"', '\\', '$', '`':
				b.WriteRune(next)
			case '\n':
			default:
				b.WriteRune('\\')
				b.WriteRune(next)
			}
			continue
		}
		switch next {
		case 'n':
			b.WriteRune('\n')
		case 'r':
			b.WriteRune('\r')
		case 't':
			b.WriteRune('\t')
		case 'x', 'u':
			size := 2
			if next == 'u' {
				size = 4
			}
			last := min(i+1+size, len(in))
			code, err := strconv.ParseUint(string(in[i+1:last]), 16, 32)
			if err != nil {
				return 0, errors.New("the command has an escape that cannot be read")
			}
			if next == 'x' {
				b.WriteByte(byte(code))
			} else {
				b.WriteRune(rune(code))
			}
			i = last - 1
		default:
			b.WriteRune(next)
		}
	}
	return 0, errors.New("the command has a quote that is not closed")
}
