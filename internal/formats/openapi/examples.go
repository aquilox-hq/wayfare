// This file takes example values from the spec, and builds them from a schema
// where it gives none.

package openapi

import (
	"bytes"
	"encoding/json"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	// maxDepth and maxValues bound an example, as a schema can refer to itself,
	// and a few references can ask for millions of values.
	maxDepth  = 8
	maxValues = 2000
)

// example writes one example value as JSON. left is what remains of maxValues.
type example struct {
	reader *reader
	out    bytes.Buffer
	left   int
}

func (r *reader) newExample() *example { return &example{reader: r, left: maxValues} }

// given is the example written beside a parameter, a media type or a schema.
func (r *reader) given(n node) node {
	if value := n.get("example"); value.exists() {
		return value
	}
	switch examples := n.get("examples"); examples.kind() {
	case yaml.MappingNode: // Named examples, each with a value.
		for _, p := range examples.pairs() {
			if value := r.resolve(p.value).get("value"); value.exists() {
				return value
			}
		}
	case yaml.SequenceNode: // A schema's list of values, in OpenAPI 3.1.
		if items := examples.items(); len(items) > 0 {
			return items[0]
		}
	}
	return node{}
}

// parameterExample is the value a parameter starts with: what the spec gives as
// an example or a default, or nothing.
func (r *reader) parameterExample(p node) string {
	schema := r.resolve(p.get("schema"))
	for _, value := range []node{r.given(p), r.given(schema), schema.get("default")} {
		switch value.kind() {
		case yaml.ScalarNode:
			return value.text()
		case yaml.SequenceNode:
			values := []string{}
			for _, item := range value.items() {
				values = append(values, item.text())
			}
			return strings.Join(values, ",")
		}
	}
	return ""
}

// write writes a text, number or other single value as JSON.
func (e *example) write(value any) {
	encoder := json.NewEncoder(&e.out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		e.out.WriteString("null") // Such as YAML's .inf, which JSON does not have.
		return
	}
	e.out.Truncate(e.out.Len() - 1) // Encode ends with a new line.
}

// value writes a value that the spec gives.
func (e *example) value(n node, depth int) {
	e.left--
	if depth > maxDepth || e.left < 0 {
		e.out.WriteString("null")
		return
	}
	switch n.kind() {
	case yaml.MappingNode:
		e.out.WriteByte('{')
		for i, p := range n.pairs() {
			if e.left < 0 {
				break
			}
			if i > 0 {
				e.out.WriteByte(',')
			}
			e.write(p.key)
			e.out.WriteByte(':')
			e.value(p.value, depth+1)
		}
		e.out.WriteByte('}')
	case yaml.SequenceNode:
		e.out.WriteByte('[')
		for i, item := range n.items() {
			if e.left < 0 {
				break
			}
			if i > 0 {
				e.out.WriteByte(',')
			}
			e.value(item, depth+1)
		}
		e.out.WriteByte(']')
	default:
		var scalar any
		// A date is kept as written: decoded, it would gain a time.
		if n.yaml == nil || n.yaml.Tag == "!!timestamp" || n.yaml.Decode(&scalar) != nil {
			scalar = n.text()
		}
		e.write(scalar)
	}
}

// schema writes an example of what a schema describes.
func (e *example) schema(s node, depth int) {
	s = e.reader.resolve(s)
	for _, value := range []node{e.reader.given(s), s.get("default"), s.get("const")} {
		if value.exists() {
			e.value(value, depth)
			return
		}
	}
	if choices := s.get("enum").items(); len(choices) > 0 {
		e.value(choices[0], depth)
		return
	}
	for _, key := range []string{"oneOf", "anyOf"} {
		if choices := s.get(key).items(); len(choices) > 0 && depth < maxDepth {
			e.schema(choices[0], depth+1)
			return
		}
	}

	switch kindOf(s) {
	case "object":
		e.object(s, depth)
	case "array":
		e.out.WriteByte('[')
		if depth < maxDepth && e.left > 0 {
			e.left--
			e.schema(s.get("items"), depth+1)
		}
		e.out.WriteByte(']')
	case "string":
		e.write("string")
	case "integer", "number":
		e.write(0)
	case "boolean":
		e.write(false)
	default:
		e.write(nil)
	}
}

// kindOf is a schema's type. OpenAPI 3.1 allows a list, such as string or null,
// and a type is often left out where the other words say what it is.
func kindOf(s node) string {
	kind := s.get("type").text()
	for _, one := range s.get("type").items() {
		if kind == "" && one.text() != "null" {
			kind = one.text()
		}
	}
	switch {
	case kind != "":
		return kind
	case s.get("properties").exists() || s.get("allOf").exists():
		return "object"
	case s.get("items").exists():
		return "array"
	}
	return ""
}

// properties are a schema's, with those of every part of an allOf.
func (r *reader) properties(s node) []pair {
	// The parts are counted, as parts that refer back to their whole would
	// otherwise multiply at every level.
	left := maxValues
	var collect func(s node, depth int) []pair
	collect = func(s node, depth int) []pair {
		left--
		if depth > maxDepth || left < 0 {
			return nil
		}
		s = r.resolve(s)
		var out []pair
		for _, part := range s.get("allOf").items() {
			out = append(out, collect(part, depth+1)...)
		}
		return append(out, s.get("properties").pairs()...)
	}
	return collect(s, 0)
}

func (e *example) object(s node, depth int) {
	e.out.WriteByte('{')
	written := map[string]bool{}
	if depth < maxDepth {
		for _, p := range e.reader.properties(s) {
			// A read-only property is the server's to set, so it is not sent.
			if e.left <= 0 || written[p.key] || e.reader.resolve(p.value).get("readOnly").isTrue() {
				continue
			}
			if len(written) > 0 {
				e.out.WriteByte(',')
			}
			written[p.key] = true
			e.left--
			e.write(p.key)
			e.out.WriteByte(':')
			e.schema(p.value, depth+1)
		}
	}
	e.out.WriteByte('}')
}
