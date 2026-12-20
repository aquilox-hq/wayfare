// Package bruno reads a collection that Bruno exported as one OpenCollection
// YAML file (Share, Single File), with its environments. The file is not
// trusted: no secret and no file path is taken from it, and no script, as
// Bruno's scripts use an API that Wayfare does not have.
package bruno

import (
	"errors"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// These notes say what an import may have to leave out.
const (
	lostScripts   = "Scripts were left out: they use Bruno's API (bru, req, res), which Wayfare does not run."
	lostShared    = "Headers and variables of folders and of the whole collection were left out."
	lostPathVars  = "Values of :path variables were left out."
	lostAuth      = "Sign-in other than a bearer token, Basic, an API key or OAuth 2.0 client credentials was left out."
	lostSecrets   = "Typed tokens, passwords and keys were not imported. Enter them on the Auth tab."
	lostFiles     = "Files to upload were not linked. Choose them again."
	lostBodies    = "Bodies of a kind Wayfare does not have, such as SPARQL, were left out."
	lostRequests  = "Requests other than HTTP, such as GraphQL, gRPC and WebSocket, were left out."
	lostTypes     = "Variables that are not text were imported as their text."
	flattened     = "Folders inside folders were put side by side."
	inheritString = "inherit"
)

type collection struct {
	OpenCollection string `yaml:"opencollection"`
	Info           struct {
		Name string `yaml:"name"`
	} `yaml:"info"`
	Config struct {
		Environments []environmentIn `yaml:"environments"`
	} `yaml:"config"`
	Request *scope `yaml:"request"`
	Items   []item `yaml:"items"`
}

// scope is what a folder or the collection gives the requests in it.
type scope struct {
	Headers   []pair      `yaml:"headers"`
	Auth      yaml.Node   `yaml:"auth"`
	Scripts   []yaml.Node `yaml:"scripts"`
	Variables []yaml.Node `yaml:"variables"`
}

type item struct {
	Info struct {
		Name string `yaml:"name"`
		Type string `yaml:"type"`
	} `yaml:"info"`
	HTTP    *httpPart `yaml:"http"`
	Runtime struct {
		Scripts []yaml.Node `yaml:"scripts"`
	} `yaml:"runtime"`
	Request *scope `yaml:"request"`
	Items   []item `yaml:"items"`
}

type httpPart struct {
	Method  string    `yaml:"method"`
	URL     string    `yaml:"url"`
	Headers []pair    `yaml:"headers"`
	Params  []pair    `yaml:"params"`
	Body    *bodyIn   `yaml:"body"`
	Auth    yaml.Node `yaml:"auth"`
}

// pair is a header, a parameter or a form field.
type pair struct {
	Name        string    `yaml:"name"`
	Value       string    `yaml:"value"`
	Type        string    `yaml:"type"` // query or path for a parameter, text or file for a field
	Description yaml.Node `yaml:"description"`
	Disabled    bool      `yaml:"disabled"`
}

// field is a form field. A file's value is a list of paths, which are never
// taken.
type field struct {
	Name        string    `yaml:"name"`
	Value       yaml.Node `yaml:"value"`
	Type        string    `yaml:"type"`
	Description yaml.Node `yaml:"description"`
	Disabled    bool      `yaml:"disabled"`
}

type bodyIn struct {
	Type string    `yaml:"type"`
	Data yaml.Node `yaml:"data"`
}

type authIn struct {
	Type           string `yaml:"type"`
	Token          string `yaml:"token"`
	Username       string `yaml:"username"`
	Password       string `yaml:"password"`
	Key            string `yaml:"key"`
	Value          string `yaml:"value"`
	Placement      string `yaml:"placement"`
	Flow           string `yaml:"flow"`
	AccessTokenURL string `yaml:"accessTokenUrl"`
	Scope          string `yaml:"scope"`
	Credentials    struct {
		ClientID     string `yaml:"clientId"`
		ClientSecret string `yaml:"clientSecret"`
		Placement    string `yaml:"placement"`
	} `yaml:"credentials"`
}

type environmentIn struct {
	Name      string `yaml:"name"`
	Variables []struct {
		Name     string    `yaml:"name"`
		Value    yaml.Node `yaml:"value"`
		Secret   bool      `yaml:"secret"`
		Disabled bool      `yaml:"disabled"`
	} `yaml:"variables"`
}

type reader struct {
	tree  storage.Tree
	notes []string
}

func (r *reader) note(what string) {
	if !slices.Contains(r.notes, what) {
		r.notes = append(r.notes, what)
	}
}

// Decode reads a collection and its environments, and says what of them could
// not be kept.
func Decode(data []byte) (storage.Tree, []environment.Environment, []string, error) {
	var in collection
	if err := yaml.Unmarshal(data, &in); err != nil {
		return storage.Tree{}, nil, nil, errors.New("not a Bruno collection: it is not YAML")
	}
	if in.OpenCollection == "" {
		return storage.Tree{}, nil, nil, errors.New("not a Bruno collection: export it from Bruno with Share, Single File (YAML)")
	}
	r := &reader{tree: storage.Tree{Name: in.Info.Name}, notes: []string{}}
	r.tree.SignIn = storage.SignIn{Auth: storage.AuthNone}
	if in.Request != nil {
		r.tree.SignIn = r.signIn(in.Request.Auth, storage.AuthNone)
		r.scope(*in.Request)
	}
	r.items(in.Items, nil, storage.SignIn{Auth: storage.AuthInherit})
	return r.tree, r.environments(in.Config.Environments), r.notes, nil
}

func (r *reader) scope(s scope) {
	if len(s.Headers) > 0 || len(s.Variables) > 0 {
		r.note(lostShared)
	}
	if len(s.Scripts) > 0 {
		r.note(lostScripts)
	}
}

// items adds what is in one folder, named by the folders that lead to it.
// around is how that folder signs in. Folders are put side by side, as a
// collection holds one level of them.
func (r *reader) items(items []item, names []string, around storage.SignIn) {
	index := -1 // The index of this folder in the tree, once something is put in it.
	for _, it := range items {
		if it.Info.Type == "folder" {
			own := around
			if it.Request != nil {
				// A folder that names no sign-in takes the one around it.
				own = r.signIn(it.Request.Auth, around.Auth)
				if own.Auth == storage.AuthInherit {
					own = around
				}
				r.scope(*it.Request)
			}
			if len(names) > 0 {
				r.note(flattened)
			}
			deeper := append(slices.Clone(names), it.Info.Name)
			if len(it.Items) == 0 {
				r.tree.Folders = append(r.tree.Folders, storage.Folder{Name: strings.Join(deeper, " - "), SignIn: own})
			}
			r.items(it.Items, deeper, own)
			continue
		}
		if it.Info.Type != "http" || it.HTTP == nil {
			r.note(lostRequests)
			continue
		}
		if len(it.Runtime.Scripts) > 0 {
			r.note(lostScripts)
		}
		saved := r.request(it.Info.Name, *it.HTTP)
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

func (r *reader) request(name string, in httpPart) storage.Request {
	out := storage.Request{
		Name:   name,
		Method: strings.ToUpper(strings.TrimSpace(in.Method)),
		URL:    in.URL,
		Body:   storage.Body{Type: storage.BodyNone, Format: storage.RawText},
	}
	if out.Method == "" {
		out.Method = "GET"
	}
	out.SetSignIn(r.signIn(in.Auth, storage.AuthNone))
	for _, p := range in.Params {
		if p.Type == "path" {
			r.note(lostPathVars)
			continue
		}
		// The URL holds the query, so a row is kept only for what it cannot say.
		if p.Disabled || text(p.Description) != "" {
			out.Params = append(out.Params, row(p))
		}
	}
	for _, h := range in.Headers {
		out.Headers = append(out.Headers, row(h))
	}
	if in.Body != nil {
		r.body(*in.Body, &out.Body)
	}
	return out
}

func row(p pair) storage.Row {
	return storage.Row{Key: p.Name, Value: p.Value, Description: text(p.Description), Off: p.Disabled}
}

// text is a description, which is written as text or as {content: text}.
func text(n yaml.Node) string {
	if n.Kind == yaml.MappingNode {
		var described struct {
			Content string `yaml:"content"`
		}
		if n.Decode(&described) == nil {
			return described.Content
		}
		return ""
	}
	return n.Value
}

func (r *reader) body(in bodyIn, out *storage.Body) {
	switch in.Type {
	case "json":
		out.Type, out.Text = storage.BodyJSON, in.Data.Value
	case "text", "xml":
		out.Type, out.Text = storage.BodyRaw, in.Data.Value
		if in.Type == "xml" {
			out.Format = storage.RawXML
		}
	case "form-urlencoded", "multipart-form":
		var fields []field
		if err := in.Data.Decode(&fields); err != nil {
			r.note(lostBodies)
			return
		}
		rows := []storage.Row{}
		for _, f := range fields {
			made := storage.Row{Key: f.Name, Description: text(f.Description), Off: f.Disabled}
			if f.Type == "file" {
				r.note(lostFiles)
			} else {
				made.Value = f.Value.Value
			}
			rows = append(rows, made)
		}
		if in.Type == "form-urlencoded" {
			out.Type, out.Form = storage.BodyURLEncoded, rows
		} else {
			out.Type, out.Multipart = storage.BodyMultipart, rows
		}
	case "file":
		out.Type = storage.BodyBinary
		r.note(lostFiles)
	case "":
	default:
		r.note(lostBodies)
	}
}

// signIn reads a sign-in, which is the word inherit or a mapping. One that is
// not written is unset, which is the sign-in Bruno would use.
func (r *reader) signIn(n yaml.Node, unset storage.AuthType) storage.SignIn {
	if n.Kind == 0 {
		return storage.SignIn{Auth: unset}
	}
	if n.Kind == yaml.ScalarNode && n.Value == inheritString {
		return storage.SignIn{Auth: storage.AuthInherit}
	}
	var in authIn
	if err := n.Decode(&in); err != nil {
		r.note(lostAuth)
		return storage.SignIn{Auth: unset}
	}
	out := storage.Request{Auth: storage.AuthNone}
	switch in.Type {
	case "bearer":
		out.Auth, out.Bearer.Token = storage.AuthBearer, in.Token
	case "basic":
		out.Auth, out.Basic = storage.AuthBasic, engine.BasicAuth{Username: in.Username, Password: in.Password}
	case "apikey":
		out.Auth = storage.AuthAPIKey
		out.APIKey = engine.APIKey{Name: in.Key, Value: in.Value, In: engine.InHeader}
		if in.Placement == "query" || in.Placement == "queryparams" {
			out.APIKey.In = engine.InQuery
		}
	case "oauth2":
		if in.Flow != "client_credentials" {
			r.note(lostAuth)
			return storage.SignIn{Auth: storage.AuthNone}
		}
		out.Auth = storage.AuthOAuth2
		out.OAuth2 = engine.OAuth2{TokenURL: in.AccessTokenURL, ClientID: in.Credentials.ClientID,
			ClientSecret: in.Credentials.ClientSecret, Scope: in.Scope, In: engine.ClientInHeader}
		if in.Credentials.Placement == "body" {
			out.OAuth2.In = engine.ClientInBody
		}
	case "none", "":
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

// environments reads the environments. A secret comes without its value, and a
// value that is not text, written as {type, data}, is taken as its text.
func (r *reader) environments(in []environmentIn) []environment.Environment {
	var out []environment.Environment
	for _, e := range in {
		made := environment.Environment{Name: e.Name, Variables: []environment.Variable{}}
		for _, v := range e.Variables {
			value := v.Value.Value
			if v.Value.Kind == yaml.MappingNode {
				var typed struct {
					Data string `yaml:"data"`
				}
				_ = v.Value.Decode(&typed) // A value that cannot be read is left empty.
				value = typed.Data
				r.note(lostTypes)
			}
			made.Variables = append(made.Variables, environment.Variable{Key: v.Name, Value: value, Off: v.Disabled, Secret: v.Secret})
		}
		out = append(out, made)
	}
	return out
}
