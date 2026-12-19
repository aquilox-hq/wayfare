package bodytools

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// The JSONPath that Query reads: $, .key, ['key'], [n], [*], ..key and ..*
// (performance plan, D4). Filters such as [?(@.x == 1)] are not read.

// step is one part of a path: a key, an index, or any of them, and whether it
// may be at any depth below the one before it (..).
type step struct {
	key   string
	index int
	any   bool // * or [*]
	isKey bool
	deep  bool
}

// place is where a value is in the body: under a key, or at an index.
type place struct {
	key   string
	index int
	isKey bool
}

// maxDepth is how deep a body may nest, so that a body cannot run Query out of stack.
const maxDepth = 1000

// parsePath reads a JSONPath, or says what is wrong with it.
func parsePath(path string) ([]step, error) {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "$") {
		return nil, errors.New("a JSONPath starts with $")
	}
	var steps []step
	rest := path[1:]
	deep := false // the step read next follows ..
	for rest != "" {
		switch {
		case strings.HasPrefix(rest, ".."):
			if deep {
				return nil, fmt.Errorf("... is not a step in %s", path)
			}
			deep = true
			rest = rest[2:]
			if rest == "" {
				return nil, fmt.Errorf("a key was expected after .. in %s", path)
			}
			if rest[0] == '[' {
				continue // ..[0] or ..['key']
			}
			fallthrough
		case rest[0] == '.':
			if !deep {
				rest = rest[1:]
			}
			end := strings.IndexAny(rest, ".[")
			if end < 0 {
				end = len(rest)
			}
			name := rest[:end]
			if name == "" {
				return nil, fmt.Errorf("a key was expected after the dot in %s", path)
			}
			steps = append(steps, step{key: name, any: name == "*", isKey: name != "*", deep: deep})
			rest, deep = rest[end:], false
		case rest[0] == '[':
			end := strings.IndexByte(rest, ']')
			if end < 0 {
				return nil, fmt.Errorf("a [ is not closed in %s", path)
			}
			s, err := bracket(strings.TrimSpace(rest[1:end]))
			if err != nil {
				return nil, fmt.Errorf("%w in %s", err, path)
			}
			s.deep = deep
			steps = append(steps, s)
			rest, deep = rest[end+1:], false
		default:
			return nil, fmt.Errorf("a . or [ was expected in %s", path)
		}
	}
	return steps, nil
}

// bracket reads what is inside [ ]: *, a number, or a quoted key.
func bracket(inside string) (step, error) {
	switch {
	case inside == "*":
		return step{any: true}, nil
	case len(inside) >= 2 && (inside[0] == '\'' || inside[0] == '"') && inside[len(inside)-1] == inside[0]:
		return step{key: inside[1 : len(inside)-1], isKey: true}, nil
	}
	n, err := strconv.Atoi(inside)
	if err != nil || n < 0 {
		return step{}, fmt.Errorf("[%s] is not an index, a quoted key or *; filters are not read", inside)
	}
	return step{index: n}, nil
}

// matches says whether a value at a place in the body is picked by the path.
func matches(steps []step, places []place) bool {
	if len(steps) == 0 {
		return len(places) == 0
	}
	s := steps[0]
	if s.deep {
		for i := range places {
			if s.picks(places[i]) && matches(steps[1:], places[i+1:]) {
				return true
			}
		}
		return false
	}
	return len(places) > 0 && s.picks(places[0]) && matches(steps[1:], places[1:])
}

func (s step) picks(p place) bool {
	switch {
	case s.any:
		return true
	case s.isKey:
		return p.isKey && p.key == s.key
	default:
		return !p.isKey && p.index == s.index
	}
}

// ErrTooLong is returned when what a path picks is longer than Query's limit.
var ErrTooLong = errors.New("what the path picks is too long to show")

// Query gives, as one JSON array, the values a JSONPath picks in what r holds,
// in the order they are in the body, as they were written there. It reads the
// body once, keeping only what is picked, up to limit bytes. Cancelling ctx
// stops it.
func Query(ctx context.Context, r io.Reader, path string, limit int) ([]byte, error) {
	steps, err := parsePath(path)
	if err != nil {
		return nil, err
	}
	q := &query{ctx: ctx, in: bufio.NewReaderSize(r, 64<<10), steps: steps, limit: limit}
	b, err := q.next()
	if err != nil {
		return nil, q.ends(err)
	}
	if err := q.value(b); err != nil {
		return nil, err
	}
	if _, err := q.next(); !errors.Is(err, io.EOF) {
		return nil, errors.New("not valid JSON: more follows the value")
	}
	var out bytes.Buffer
	out.WriteByte('[')
	for i, v := range q.picked {
		if i > 0 {
			out.WriteByte(',')
		}
		out.Write(v)
	}
	out.WriteByte(']')
	return out.Bytes(), nil
}

type query struct {
	ctx    context.Context
	in     *bufio.Reader
	steps  []step
	limit  int
	places []place
	// picked are the values found, in the order they start. Those being read
	// are open: every byte read goes to each of them.
	picked [][]byte
	open   []int
	size   int
	read   int64
	values int
	raw    []byte // the string being read, kept to be used again
}

func (q *query) next() (byte, error) {
	for {
		b, err := q.in.ReadByte()
		if err != nil {
			return 0, err
		}
		q.read++
		if b != ' ' && b != '\t' && b != '\n' && b != '\r' {
			return b, nil
		}
	}
}

// emit gives a byte of the body to every value being picked.
func (q *query) emit(b byte) error {
	for _, i := range q.open {
		q.picked[i] = append(q.picked[i], b)
		q.size++
	}
	if q.size > q.limit {
		return ErrTooLong
	}
	return nil
}

// value reads a value that starts with b, picking it if the path does.
func (q *query) value(b byte) error {
	if len(q.places) > maxDepth {
		return fmt.Errorf("the JSON is nested more than %d deep", maxDepth)
	}
	// a look at ctx every few thousand values costs little and stops a long read soon
	q.values++
	if q.values%4096 == 0 {
		if err := q.ctx.Err(); err != nil {
			return err
		}
	}
	if matches(q.steps, q.places) {
		q.picked = append(q.picked, nil)
		q.open = append(q.open, len(q.picked)-1)
		defer func() { q.open = q.open[:len(q.open)-1] }()
	}
	switch {
	case b == '{' || b == '[':
		return q.container(b)
	case b == '"':
		_, err := q.text()
		return err
	case b == '-' || (b >= '0' && b <= '9'):
		return q.number(b)
	case b == 't' || b == 'f' || b == 'n':
		return q.literal(b)
	}
	return q.wrong("a value")
}

func (q *query) container(open byte) error {
	if err := q.emit(open); err != nil {
		return err
	}
	isObject := open == '{'
	closing := byte(']')
	if isObject {
		closing = '}'
	}
	for index := 0; ; index++ {
		b, err := q.next()
		if err != nil {
			return q.ends(err)
		}
		if index == 0 && b == closing {
			return q.emit(b)
		}
		p := place{index: index}
		if isObject {
			if b != '"' {
				return q.wrong("a key")
			}
			key, err := q.text()
			if err != nil {
				return err
			}
			if b, err = q.next(); err != nil {
				return q.ends(err)
			} else if b != ':' {
				return q.wrong("a colon")
			}
			if err := q.emit(':'); err != nil {
				return err
			}
			p = place{key: key, isKey: true}
			// in an object the value follows the colon; in an array, b starts it
			if b, err = q.next(); err != nil {
				return q.ends(err)
			}
		}
		q.places = append(q.places, p)
		err = q.value(b)
		q.places = q.places[:len(q.places)-1]
		if err != nil {
			return err
		}
		if b, err = q.next(); err != nil {
			return q.ends(err)
		}
		switch b {
		case ',':
			if err := q.emit(','); err != nil {
				return err
			}
		case closing:
			return q.emit(closing)
		default:
			return q.wrong("a comma or " + string(closing))
		}
	}
}

// text reads a string whose opening quote was read, and gives its value.
func (q *query) text() (string, error) {
	raw := q.raw[:0]
	raw = append(raw, '"')
	escaped := false
	defer func() { q.raw = raw }()
	if err := q.emit('"'); err != nil {
		return "", err
	}
	for {
		b, err := q.in.ReadByte()
		if err != nil {
			return "", q.ends(err)
		}
		q.read++
		if b < 0x20 {
			return "", q.wrong("the end of the string")
		}
		raw = append(raw, b)
		if err := q.emit(b); err != nil {
			return "", err
		}
		if b == '"' {
			// most keys have no escapes, and are their bytes as they are
			if !escaped {
				return string(raw[1 : len(raw)-1]), nil
			}
			var value string
			if err := json.Unmarshal(raw, &value); err != nil {
				return "", q.wrong("a string")
			}
			return value, nil
		}
		if b == '\\' {
			escaped = true
			next, err := q.in.ReadByte()
			if err != nil {
				return "", q.ends(err)
			}
			q.read++
			raw = append(raw, next)
			if err := q.emit(next); err != nil {
				return "", err
			}
		}
	}
}

func (q *query) number(first byte) error {
	if err := q.emit(first); err != nil {
		return err
	}
	for {
		b, err := q.in.ReadByte()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		q.read++
		if (b < '0' || b > '9') && b != '.' && b != 'e' && b != 'E' && b != '+' && b != '-' {
			_ = q.in.UnreadByte()
			q.read--
			return nil
		}
		if err := q.emit(b); err != nil {
			return err
		}
	}
}

func (q *query) literal(first byte) error {
	word := "null"
	switch first {
	case 't':
		word = "true"
	case 'f':
		word = "false"
	}
	if err := q.emit(first); err != nil {
		return err
	}
	for i := 1; i < len(word); i++ {
		b, err := q.in.ReadByte()
		if err != nil {
			return q.ends(err)
		}
		q.read++
		if b != word[i] {
			return q.wrong(word)
		}
		if err := q.emit(b); err != nil {
			return err
		}
	}
	return nil
}

func (q *query) wrong(wanted string) error {
	return fmt.Errorf("not valid JSON: %s was expected at byte %d", wanted, q.read)
}

func (q *query) ends(err error) error {
	if errors.Is(err, io.EOF) {
		return errors.New("the JSON ends before it is closed")
	}
	return err
}
