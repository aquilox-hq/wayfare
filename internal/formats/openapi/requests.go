// This file makes a request of each path and method.

package openapi

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"wayfare/internal/store/storage"
)

var methods = []string{"get", "post", "put", "patch", "delete", "head", "options", "trace"}

// pathVariable is a {name} in a path, which becomes a {{name}} to fill.
var pathVariable = regexp.MustCompile(`\{([^{}/]+)\}`)

func (r *reader) paths(server string) {
	for _, path := range r.root.get("paths").pairs() {
		item := r.resolve(path.value)
		for _, operation := range item.pairs() {
			if !slices.Contains(methods, operation.key) {
				continue
			}
			if r.requests == maxRequests {
				r.notes.Add(lostRequests)
				return
			}
			r.requests++
			r.add(operation.value, r.request(path.key, operation.key, item, operation.value, server))
		}
	}
}

// add puts a request in the folder of its first tag, or at the top without one.
func (r *reader) add(operation node, request storage.Request) {
	tags := operation.get("tags").items()
	if len(tags) == 0 || tags[0].text() == "" {
		r.out.Tree.Requests = append(r.out.Tree.Requests, request)
		return
	}
	tag := tags[0].text()
	at, ok := r.folders[tag]
	if !ok {
		at = len(r.out.Tree.Folders)
		r.folders[tag] = at
		r.out.Tree.Folders = append(r.out.Tree.Folders,
			storage.Folder{Name: tag, SignIn: storage.SignIn{Auth: storage.AuthInherit}})
	}
	r.out.Tree.Folders[at].Requests = append(r.out.Tree.Folders[at].Requests, request)
}

func (r *reader) request(path, method string, item, operation node, server string) storage.Request {
	out := storage.Request{
		Name:   strings.TrimSpace(operation.get("summary").text()),
		Method: strings.ToUpper(method),
		Body:   storage.Body{Type: storage.BodyNone, Format: storage.RawText},
		Auth:   storage.AuthInherit,
	}
	if out.Name == "" {
		out.Name = operation.get("operationId").text()
	}
	if out.Name == "" {
		out.Name = out.Method + " " + path
	}
	if security := operation.get("security"); security.exists() {
		out.SetSignIn(r.signIn(security, server))
	}
	out.URL = "{{" + baseURL + "}}" + pathVariable.ReplaceAllString(path, "{{$1}}")

	query := []string{}
	for _, p := range r.parameters(item, operation) {
		name := p.get("name").text()
		value := r.parameterExample(p)
		row := storage.Row{Key: name, Value: value, Description: p.get("description").text(), Off: !p.get("required").isTrue()}
		switch p.get("in").text() {
		case "path":
			r.variable(name, value, false)
		case "query":
			// A row that is on is written in the URL, and is also kept as a row
			// only for its description.
			if !row.Off {
				query = append(query, url.QueryEscape(name)+"="+url.QueryEscape(value))
			}
			if row.Off || row.Description != "" {
				out.Params = append(out.Params, row)
			}
		case "header":
			// The specification says these three are not parameters, and the
			// sign-in and cookies are never taken from a file.
			switch strings.ToLower(name) {
			case "accept", "content-type", "authorization", "cookie":
			default:
				out.Headers = append(out.Headers, row)
			}
		case "cookie":
			r.notes.Add(lostCookies)
		}
	}
	if len(query) > 0 {
		out.URL += "?" + strings.Join(query, "&")
	}

	r.body(r.resolve(operation.get("requestBody")), &out.Body)
	return out
}

// parameters are those of the path and those of the operation, which replace any
// of the path's with the same name and place.
func (r *reader) parameters(item, operation node) []node {
	var out []node
	at := map[string]int{}
	for _, list := range []node{item.get("parameters"), operation.get("parameters")} {
		for _, p := range list.items() {
			p = r.resolve(p)
			key := p.get("in").text() + " " + p.get("name").text()
			if i, ok := at[key]; ok {
				out[i] = p
			} else if p.get("name").text() != "" {
				at[key] = len(out)
				out = append(out, p)
			}
		}
	}
	return out
}
