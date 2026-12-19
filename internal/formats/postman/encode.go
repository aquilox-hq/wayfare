// This file writes a collection in Postman's format.

package postman

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"wayfare/internal/store/storage"
)

var languages = map[storage.RawFormat]string{
	storage.RawText:       "text",
	storage.RawXML:        "xml",
	storage.RawHTML:       "html",
	storage.RawJavaScript: "javascript",
}

// Encode writes a collection. Tokens are not in a Tree, so none is written.
func Encode(tree storage.Tree) ([]byte, error) {
	out := collection{Info: info{tree.Name, schema}, Item: []item{}}
	for _, folder := range tree.Folders {
		inside := []item{}
		for _, r := range folder.Requests {
			inside = append(inside, fromRequest(r))
		}
		out.Item = append(out.Item, item{Name: folder.Name, Item: &inside})
	}
	for _, r := range tree.Requests {
		out.Item = append(out.Item, fromRequest(r))
	}
	data, err := json.MarshalIndent(out, "", "\t")
	if err != nil {
		return nil, fmt.Errorf("encode collection: %w", err)
	}
	return append(data, '\n'), nil
}

// events are a request's scripts, as Postman holds them.
func events(r storage.Request) []event {
	var found []event
	for _, one := range []struct{ listen, source string }{{listenBefore, r.Pre}, {listenAfter, r.Tests}} {
		if strings.TrimSpace(one.source) != "" {
			found = append(found, event{Listen: one.listen, Script: script{Type: "text/javascript", Exec: strings.Split(one.source, "\n")}})
		}
	}
	return found
}

func fromRequest(r storage.Request) item {
	out := request{Method: r.Method, Header: headers{}, URL: toAddress(r.URL, r.Params), Auth: &auth{Type: authNone}}
	for _, row := range r.Headers {
		out.Header = append(out.Header, fromRow(row))
	}
	if r.Auth == storage.AuthBearer {
		// The token is the user's own, so only the kind of sign-in is written.
		out.Auth = &auth{Type: authBearer, Bearer: json.RawMessage(`[{"key":"token","value":"","type":"string"}]`)}
	}
	switch r.Body.Type {
	case storage.BodyJSON, storage.BodyRaw:
		out.Body = &body{Mode: modeRaw, Raw: r.Body.Text, Options: &options{}}
		out.Body.Options.Raw.Language = languageJSON
		if r.Body.Type == storage.BodyRaw {
			out.Body.Options.Raw.Language = languages[r.Body.Format]
		}
	case storage.BodyURLEncoded:
		out.Body = &body{Mode: modeURLEncoded}
		for _, row := range r.Body.Form {
			out.Body.URLEncoded = append(out.Body.URLEncoded, fromRow(row))
		}
	case storage.BodyMultipart:
		out.Body = &body{Mode: modeFormData}
		for _, row := range r.Body.Multipart {
			p := fromRow(row)
			p.Type = typeText
			if row.File {
				p.Type = typeFile
			}
			out.Body.FormData = append(out.Body.FormData, p)
		}
	case storage.BodyBinary:
		out.Body = &body{Mode: modeFile, File: &filePart{text(r.Body.File)}}
	}
	return item{Name: r.Name, Request: &out, Event: events(r)}
}

func fromRow(row storage.Row) pair {
	return pair{Key: row.Key, Value: text(row.Value), Description: text(row.Description), Disabled: row.Off}
}

// toAddress splits a URL by hand, because net/url would encode its
// {{variables}}. params holds what the URL cannot: rows that are switched off,
// and descriptions.
func toAddress(url string, params []storage.Row) address {
	a := address{Raw: url}
	rest, hash, _ := strings.Cut(url, "#")
	a.Hash = hash
	rest, query, _ := strings.Cut(rest, "?")
	if protocol, after, found := strings.Cut(rest, "://"); found {
		a.Protocol, rest = protocol, after
	}
	host, route, found := strings.Cut(rest, "/")
	if colon := strings.LastIndex(host, ":"); colon >= 0 && strings.Trim(host[colon+1:], "0123456789") == "" {
		host, a.Port = host[:colon], host[colon+1:]
	}
	if host != "" {
		a.Host = strings.Split(host, ".")
	}
	if found {
		a.Path = strings.Split(route, "/")
	}
	for _, part := range strings.Split(query, "&") {
		if part == "" {
			continue
		}
		key, value, _ := strings.Cut(part, "=")
		p := pair{Key: key, Value: text(value)}
		if i := slices.IndexFunc(params, func(row storage.Row) bool { return !row.Off && row.Key == key }); i >= 0 {
			p.Description = text(params[i].Description)
		}
		a.Query = append(a.Query, p)
	}
	for _, row := range params {
		if row.Off {
			a.Query = append(a.Query, fromRow(row))
		}
	}
	return a
}
