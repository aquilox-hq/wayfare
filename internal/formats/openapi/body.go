// This file fills the body of a request.

package openapi

import (
	"bytes"
	"encoding/json"
	"strings"

	"go.yaml.in/yaml/v3"

	"wayfare/internal/formats/imported"
	"wayfare/internal/store/storage"
)

const (
	mediaJSON      = "application/json"
	mediaForm      = "application/x-www-form-urlencoded"
	mediaMultipart = "multipart/form-data"
)

// body fills a body from the request body of an operation. Where it offers
// several types, the first that Wayfare builds best is taken.
func (r *reader) body(in node, out *storage.Body) {
	content := in.get("content").pairs()
	if len(content) == 0 {
		return
	}
	isJSON := func(media string) bool { return media == mediaJSON || strings.HasSuffix(media, "+json") }
	for _, wanted := range []func(string) bool{
		isJSON,
		func(media string) bool { return media == mediaForm },
		func(media string) bool { return media == mediaMultipart },
		func(string) bool { return true },
	} {
		for _, p := range content {
			media, _, _ := strings.Cut(strings.ToLower(p.key), ";")
			if !wanted(media) {
				continue
			}
			switch {
			case isJSON(media):
				out.Type, out.Text = storage.BodyJSON, r.jsonBody(p.value)
			case media == mediaForm:
				out.Type, out.Form = storage.BodyURLEncoded, r.formBody(p.value)
			case media == mediaMultipart:
				out.Type, out.Multipart = storage.BodyMultipart, r.formBody(p.value)
			default:
				r.textBody(media, p.value, out)
			}
			return
		}
	}
}

func (r *reader) jsonBody(media node) string {
	e := r.newExample()
	if value := r.given(media); value.exists() {
		// Some specs write a JSON example as text.
		if value.kind() == yaml.ScalarNode && json.Valid([]byte(value.text())) {
			e.out.WriteString(value.text())
		} else {
			e.value(value, 0)
		}
	} else {
		e.schema(media.get("schema"), 0)
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, e.out.Bytes(), "", "  "); err != nil {
		return e.out.String()
	}
	return indented.String()
}

// formBody makes a row for each property of the schema.
func (r *reader) formBody(media node) []storage.Row {
	schema := r.resolve(media.get("schema"))
	given := r.given(media)
	var rows []storage.Row
	for _, p := range r.properties(schema) {
		property := r.resolve(p.value)
		row := storage.Row{Key: p.key, Description: property.get("description").text()}
		switch {
		case property.get("format").text() == "binary" || property.get("contentEncoding").exists():
			r.notes.Add(imported.LostFiles)
		case given.get(p.key).exists():
			row.Value = given.get(p.key).text()
		default:
			row.Value = r.parameterExample(wrapSchema(property))
		}
		rows = append(rows, row)
	}
	return rows
}

// wrapSchema puts a schema where parameterExample looks for one.
func wrapSchema(schema node) node {
	if !schema.exists() {
		return node{}
	}
	return node{&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "schema"}, schema.yaml,
	}}}
}

// textBody takes a body of another kind, if the spec writes it out as text.
func (r *reader) textBody(media string, in node, out *storage.Body) {
	value := r.given(in)
	switch {
	case value.kind() != yaml.ScalarNode:
		r.notes.Add(lostBodies)
		return
	case strings.Contains(media, "xml"):
		out.Format = storage.RawXML
	case media == "text/html":
		out.Format = storage.RawHTML
	}
	out.Type, out.Text = storage.BodyRaw, value.text()
}
