// This file reads a parsed YAML document. It is read as nodes, not into maps,
// so that paths and properties keep the order they are written in.

package openapi

import "go.yaml.in/yaml/v3"

// node is a value of the document. The zero value is a value that is not there,
// and everything read from it is empty.
type node struct{ yaml *yaml.Node }

type pair struct {
	key   string
	value node
}

func wrap(n *yaml.Node) node {
	if n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return node{n}
}

func (n node) exists() bool { return n.yaml != nil }

func (n node) kind() yaml.Kind {
	if n.yaml == nil {
		return 0
	}
	return n.yaml.Kind
}

// pairs are the entries of an object, in the order written.
func (n node) pairs() []pair {
	if n.kind() != yaml.MappingNode {
		return nil
	}
	var out []pair
	for i := 0; i+1 < len(n.yaml.Content); i += 2 {
		out = append(out, pair{n.yaml.Content[i].Value, wrap(n.yaml.Content[i+1])})
	}
	return out
}

func (n node) get(key string) node {
	if n.kind() != yaml.MappingNode {
		return node{}
	}
	// Not through pairs: a large spec is looked into many times.
	for i := 0; i+1 < len(n.yaml.Content); i += 2 {
		if n.yaml.Content[i].Value == key {
			return wrap(n.yaml.Content[i+1])
		}
	}
	return node{}
}

func (n node) items() []node {
	if n.kind() != yaml.SequenceNode {
		return nil
	}
	out := make([]node, len(n.yaml.Content))
	for i, item := range n.yaml.Content {
		out[i] = wrap(item)
	}
	return out
}

// text is a single value as it is written, and empty for an object, a list and
// null.
func (n node) text() string {
	if n.kind() != yaml.ScalarNode || n.yaml.Tag == "!!null" {
		return ""
	}
	return n.yaml.Value
}

func (n node) isTrue() bool { return n.text() == "true" }
