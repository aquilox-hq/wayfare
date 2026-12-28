// This file gives a request the shape that an agent reads and writes, which is
// plainer than its file's.

package agents

import (
	"slices"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/store/runs"
	"wayfare/internal/store/storage"
)

type row struct {
	Name        string `json:"name"`
	Value       string `json:"value,omitempty"`
	Description string `json:"description,omitempty"`
	Off         bool   `json:"off,omitempty" jsonschema:"true keeps the row but does not send it"`
	File        bool   `json:"file,omitempty" jsonschema:"the value is a file that the user chose; only the user can choose one"`
}

type body struct {
	Type   storage.BodyType  `json:"type" jsonschema:"none, json, raw, urlencoded, multipart or binary"`
	Format storage.RawFormat `json:"format,omitempty" jsonschema:"what a raw body holds: text, xml, html or javascript"`
	Text   string            `json:"text,omitempty" jsonschema:"for json and raw"`
	Fields []row             `json:"fields,omitempty" jsonschema:"for urlencoded and multipart"`
	File   string            `json:"file,omitempty" jsonschema:"for binary: the file that the user chose; only the user can choose one"`
}

type signIn struct {
	Type     storage.AuthType `json:"type" jsonschema:"none, inherit (from the folder or collection), bearer, basic, apikey or oauth2 (client credentials)"`
	Token    string           `json:"token,omitempty" jsonschema:"for bearer: a variable such as {{token}}"`
	Username string           `json:"username,omitempty" jsonschema:"for basic"`
	Password string           `json:"password,omitempty" jsonschema:"for basic: a variable such as {{password}}"`
	KeyName  string           `json:"keyName,omitempty" jsonschema:"for apikey: the name of the header or query parameter"`
	KeyValue string           `json:"keyValue,omitempty" jsonschema:"for apikey: a variable such as {{apiKey}}"`
	In       string           `json:"in,omitempty" jsonschema:"for apikey: header or query; for oauth2: header or body"`
	TokenURL string           `json:"tokenUrl,omitempty" jsonschema:"for oauth2"`
	ClientID string           `json:"clientId,omitempty" jsonschema:"for oauth2"`
	Secret   string           `json:"clientSecret,omitempty" jsonschema:"for oauth2: a variable such as {{clientSecret}}"`
	Scope    string           `json:"scope,omitempty" jsonschema:"for oauth2"`
	// Typed says that the user typed a secret here, which is used but not given.
	Typed bool `json:"typedByUser,omitempty" jsonschema:"the user typed the secret themself; it is sent, but not shown"`
}

type details struct {
	Name    string `json:"name"`
	Method  string `json:"method"`
	URL     string `json:"url" jsonschema:"with its query"`
	Params  []row  `json:"params,omitempty" jsonschema:"query parameters that are off, which are not sent, or that have a description; to send one, put it in the url"`
	Headers []row  `json:"headers"`
	Body    body   `json:"body"`
	SignIn  signIn `json:"signIn"`
	Before  string `json:"beforeScript,omitempty" jsonschema:"runs before the request is sent"`
	Tests   string `json:"testsScript,omitempty" jsonschema:"runs on the response"`
}

func rowsOut(rows []storage.Row) []row {
	out := make([]row, 0, len(rows))
	for _, r := range rows {
		out = append(out, row{r.Key, r.Value, r.Description, r.Off, r.File})
	}
	return out
}

func detailsOf(r storage.Request) details {
	d := details{
		Name: r.Name, Method: r.Method, URL: r.URL, Params: rowsOut(r.Params), Headers: rowsOut(r.Headers), Before: r.Pre, Tests: r.Tests,
		Body: body{Type: r.Body.Type}, SignIn: signInOut(r.SignIn(), r.TypedSecret() != ""),
	}
	switch r.Body.Type {
	case storage.BodyNone:
	case storage.BodyURLEncoded:
		d.Body.Fields = rowsOut(r.Body.Form)
	case storage.BodyMultipart:
		d.Body.Fields = rowsOut(r.Body.Multipart)
	case storage.BodyBinary:
		d.Body.File = r.Body.File
	default:
		d.Body.Text, d.Body.Format = r.Body.Text, r.Body.Format
	}
	return d
}

// signInOut leaves out a typed secret: WithoutSecrets keeps only variables.
func signInOut(s storage.SignIn, typed bool) signIn {
	var r storage.Request
	r.SetSignIn(s)
	r = storage.WithoutSecrets(r)
	out := signIn{Type: r.Auth, Typed: typed}
	switch r.Auth {
	case storage.AuthBearer:
		out.Token = r.Bearer.Token
	case storage.AuthBasic:
		out.Username, out.Password = r.Basic.Username, r.Basic.Password
	case storage.AuthAPIKey:
		out.KeyName, out.KeyValue, out.In = r.APIKey.Name, r.APIKey.Value, string(r.APIKey.In)
	case storage.AuthOAuth2:
		out.TokenURL, out.ClientID, out.Secret = r.OAuth2.TokenURL, r.OAuth2.ClientID, r.OAuth2.ClientSecret
		out.Scope, out.In = r.OAuth2.Scope, string(r.OAuth2.In)
	}
	return out
}

// masked takes known secrets out of the parts that may hold one as it was typed.
func (d details) masked(m agentrules.Mask) details {
	hide := func(rows []row) []row {
		rows = slices.Clone(rows)
		for i := range rows {
			rows[i].Value, rows[i].Description = m.Text(rows[i].Value), m.Text(rows[i].Description)
		}
		return rows
	}
	d.URL, d.Before, d.Tests = m.Text(d.URL), m.Text(d.Before), m.Text(d.Tests)
	d.Params, d.Headers, d.Body.Fields, d.Body.Text = hide(d.Params), hide(d.Headers), hide(d.Body.Fields), m.Text(d.Body.Text)
	d.SignIn.Username, d.SignIn.ClientID, d.SignIn.TokenURL = m.Text(d.SignIn.Username), m.Text(d.SignIn.ClientID), m.Text(d.SignIn.TokenURL)
	d.SignIn.KeyName, d.SignIn.Scope = m.Text(d.SignIn.KeyName), m.Text(d.SignIn.Scope)
	return d
}

func maskedSteps(steps []runs.Step, m agentrules.Mask) []runs.Step {
	steps = slices.Clone(steps)
	for i := range steps {
		steps[i].Failure = m.Text(steps[i].Failure)
		steps[i].Tests = slices.Clone(steps[i].Tests)
		for j := range steps[i].Tests {
			t := &steps[i].Tests[j]
			t.Name, t.Error = m.Text(t.Name), m.Text(t.Error)
		}
	}
	return steps
}

// masked takes known secrets out of texts, such as why a file could not be read,
// which may quote it.
func masked(texts []string, m agentrules.Mask) []string {
	out := make([]string, 0, len(texts))
	for _, text := range texts {
		out = append(out, m.Text(text))
	}
	return out
}
