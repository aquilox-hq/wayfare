// This file reads a collection in Postman's format, which is untrusted.

package postman

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/storage"
)

// These notes say what an import may have to leave out.
const (
	lostScripts   = "Scripts of folders and of the whole collection were left out: Wayfare runs the scripts of a request."
	lostScriptUse = "Some scripts use pm.sendRequest or require(), which Wayfare cannot run."
	lostVariables = "Collection variables were left out. {{names}} stay in the requests."
	lostPathVars  = "Values of :path variables were left out."
	lostAuth      = "Sign-in other than a bearer token, Basic, an API key or OAuth 2.0 client credentials was left out."
	lostSecrets   = "Typed tokens, passwords and keys were not imported. Enter them on the Auth tab."
	lostFiles     = "Files to upload were not linked. Choose them again."
	flattened     = "Folders inside folders were put side by side."
	lostBodies    = "Bodies of a kind Wayfare does not have, such as GraphQL, were left out."
)

type reader struct {
	tree  storage.Tree
	notes []string
}

func (r *reader) note(what string) {
	if !slices.Contains(r.notes, what) {
		r.notes = append(r.notes, what)
	}
}

// Decode reads a collection and says what of it could not be kept. The file is
// not trusted: the paths of files to upload are dropped, so that a file cannot
// make the app send a file the user never chose.
func Decode(data []byte) (storage.Tree, []string, error) {
	var in collection
	if err := json.Unmarshal(data, &in); err != nil {
		return storage.Tree{}, nil, fmt.Errorf("read collection: %w", err)
	}
	if !strings.Contains(in.Info.Schema, "/v2.") {
		return storage.Tree{}, nil, errors.New("not a Postman collection of version 2.0 or 2.1")
	}
	r := &reader{tree: storage.Tree{Name: in.Info.Name}, notes: []string{}}
	if len(in.Variable) > 0 {
		r.note(lostVariables)
	}
	if len(in.Event) > 0 {
		r.note(lostScripts)
	}
	if in.Auth != nil {
		r.tree.SignIn = r.signIn(*in.Auth)
	}
	r.items(in.Item, nil, storage.SignIn{})
	return r.tree, r.notes, nil
}

// items adds what is in one folder, which is named by the folders that lead to
// it. around is how those folders sign in, which a folder inside them takes, as
// they are put side by side.
func (r *reader) items(items []item, names []string, around storage.SignIn) {
	index := -1 // The index of this folder in the tree, once something is put in it.
	for _, it := range items {
		if it.Item != nil {
			if len(it.Event) > 0 {
				r.note(lostScripts)
			}
			own := around
			if it.Auth != nil {
				own = r.signIn(*it.Auth)
			}
			if len(names) > 0 {
				r.note(flattened)
			}
			deeper := append(slices.Clone(names), it.Name)
			if len(*it.Item) == 0 {
				r.tree.Folders = append(r.tree.Folders, storage.Folder{Name: strings.Join(deeper, " - "), SignIn: own})
			}
			r.items(*it.Item, deeper, own)
			continue
		}
		if it.Request == nil {
			continue
		}
		saved := r.request(it.Name, *it.Request)
		r.scripts(&saved, it.Event)
		if len(names) == 0 {
			r.tree.Requests = append(r.tree.Requests, saved)
			continue
		}
		if index < 0 {
			index = len(r.tree.Folders)
			r.tree.Folders = append(r.tree.Folders, storage.Folder{Name: strings.Join(names, " - "), SignIn: around})
		}
		r.tree.Folders[index].Requests = append(r.tree.Folders[index].Requests, saved)
	}
}

// scripts takes the scripts of a request. They are code to run, so they are the
// only thing taken from the file that acts: Wayfare runs them in a sandbox that
// can read the response and change variables, and nothing else.
func (r *reader) scripts(into *storage.Request, events []event) {
	for _, e := range events {
		source := strings.Join(e.Script.Exec, "\n")
		if strings.TrimSpace(source) == "" {
			continue
		}
		if strings.Contains(source, "pm.sendRequest") || strings.Contains(source, "require(") {
			r.note(lostScriptUse)
		}
		switch e.Listen {
		case listenBefore:
			into.Pre = source
		case listenAfter:
			into.Tests = source
		}
	}
}

func (r *reader) request(name string, in request) storage.Request {
	out := storage.Request{
		Name:   name,
		Method: strings.ToUpper(strings.TrimSpace(in.Method)),
		URL:    r.url(in.URL),
		Body:   storage.Body{Type: storage.BodyNone, Format: storage.RawText},
		Auth:   storage.AuthInherit,
	}
	if out.Method == "" {
		out.Method = "GET"
	}
	for _, p := range in.URL.Query {
		if p.Disabled || p.Description != "" {
			out.Params = append(out.Params, toRow(p))
		}
	}
	for _, p := range in.Header {
		out.Headers = append(out.Headers, toRow(p))
	}

	if in.Auth != nil {
		out.SetSignIn(r.signIn(*in.Auth))
	}

	if in.Body != nil {
		r.body(*in.Body, &out.Body)
	}
	return out
}

// url prefers the URL as it is written, and otherwise puts it together.
func (r *reader) url(a address) string {
	if len(a.Variable) > 0 {
		r.note(lostPathVars)
	}
	if a.Raw != "" || len(a.Host) == 0 {
		return a.Raw
	}
	url := strings.Join(a.Host, ".")
	if a.Protocol != "" {
		url = a.Protocol + "://" + url
	}
	if a.Port != "" {
		url += ":" + a.Port
	}
	if len(a.Path) > 0 {
		url += "/" + strings.Join(a.Path, "/")
	}
	query := []string{}
	for _, p := range a.Query {
		if !p.Disabled {
			query = append(query, p.Key+"="+string(p.Value))
		}
	}
	if len(query) > 0 {
		url += "?" + strings.Join(query, "&")
	}
	return url
}

// signIn takes a sign-in. The file is not trusted with a secret: a token, a
// password or a key's value is taken only if it names variables.
func (r *reader) signIn(in auth) storage.SignIn {
	out := storage.Request{Auth: storage.AuthNone}
	switch in.Type {
	case authBearer:
		out.Auth = storage.AuthBearer
		out.Bearer.Token = authValues(in.Bearer)[authToken]
	case authBasic:
		values := authValues(in.Basic)
		out.Auth = storage.AuthBasic
		out.Basic = engine.BasicAuth{Username: values[authUsername], Password: values[authPassword]}
	case authAPIKey:
		values := authValues(in.APIKey)
		out.Auth = storage.AuthAPIKey
		out.APIKey = engine.APIKey{Name: values[authKey], Value: values[authValue], In: engine.InHeader}
		if values[authPlace] == string(engine.InQuery) {
			out.APIKey.In = engine.InQuery
		}
	case authOAuth2:
		values := authValues(in.OAuth2)
		if values[authGrant] != grantClient {
			r.note(lostAuth)
			break
		}
		out.Auth = storage.AuthOAuth2
		out.OAuth2 = engine.OAuth2{TokenURL: values[authTokenURL], ClientID: values[authClientID],
			ClientSecret: values[authClientSecret], Scope: values[authScope], In: engine.ClientInHeader}
		if values[authClientPlace] == string(engine.ClientInBody) {
			out.OAuth2.In = engine.ClientInBody
		}
	case authNone, "":
	default:
		r.note(lostAuth)
	}
	for _, secret := range []string{out.Bearer.Token, out.Basic.Password, out.APIKey.Value, out.OAuth2.ClientSecret} {
		if secret != "" && !storage.OnlyVariables(secret) {
			r.note(lostSecrets)
		}
	}
	return storage.WithoutSecrets(out).SignIn()
}

// authValues reads the values of a sign-in, which are a list of pairs in
// version 2.1, and an object in version 2.0.
func authValues(data json.RawMessage) map[string]string {
	values := map[string]string{}
	var list []pair
	if json.Unmarshal(data, &list) == nil {
		for _, p := range list {
			values[p.Key] = string(p.Value)
		}
		return values
	}
	var object map[string]text
	if json.Unmarshal(data, &object) == nil {
		for key, value := range object {
			values[key] = string(value)
		}
	}
	return values
}

func (r *reader) body(in body, out *storage.Body) {
	switch in.Mode {
	case modeRaw:
		out.Text = in.Raw
		language := ""
		if in.Options != nil {
			language = in.Options.Raw.Language
		}
		switch {
		case language == languageJSON || (language == "" && json.Valid([]byte(in.Raw))):
			out.Type = storage.BodyJSON
		case in.Raw != "" || language != "":
			out.Type = storage.BodyRaw
			for format, name := range languages {
				if name == language {
					out.Format = format
				}
			}
		}
	case modeURLEncoded:
		out.Type = storage.BodyURLEncoded
		for _, p := range in.URLEncoded {
			out.Form = append(out.Form, toRow(p))
		}
	case modeFormData:
		out.Type = storage.BodyMultipart
		for _, p := range in.FormData {
			row := toRow(p)
			if p.Type == typeFile {
				row.File, row.Value = false, ""
				r.note(lostFiles)
			}
			out.Multipart = append(out.Multipart, row)
		}
	case modeFile:
		out.Type = storage.BodyBinary
		r.note(lostFiles)
	case "":
	default:
		r.note(lostBodies)
	}
}

func toRow(p pair) storage.Row {
	return storage.Row{Key: p.Key, Value: string(p.Value), Description: string(p.Description), Off: p.Disabled}
}
