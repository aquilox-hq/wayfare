// This file turns what an agent writes into a request, under the rules for
// secrets and files.

package agents

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/core/engine"
	"wayfare/internal/store/storage"
)

// edit is what an agent changes in a request. What is nil stays as it is.
type edit struct {
	Name    *string `json:"name,omitempty"`
	Method  *string `json:"method,omitempty" jsonschema:"such as GET or POST; GET if a new request has none"`
	URL     *string `json:"url,omitempty" jsonschema:"with its query; {{name}} is replaced with a variable"`
	Headers *[]row  `json:"headers,omitempty" jsonschema:"all the headers: those left out are removed"`
	Body    *body   `json:"body,omitempty"`
	SignIn  *signIn `json:"signIn,omitempty"`
	Before  *string `json:"beforeScript,omitempty" jsonschema:"runs before the request is sent; see script_guide"`
	Tests   *string `json:"testsScript,omitempty" jsonschema:"runs on the response; see script_guide"`
}

// editor makes the change to a request. It keeps the first problem it finds.
type editor struct {
	mask agentrules.Mask
	err  error
}

func (e *editor) fail(format string, args ...any) {
	if e.err == nil {
		e.err = fmt.Errorf(format, args...)
	}
}

// text returns what a field becomes. An agent reads a known secret as
// agentrules.Hidden, so a field that it gives back as it read it stays as it was,
// and the mark is never saved in place of the secret.
func (e *editor) text(field, was string, now *string) string {
	switch {
	case now == nil:
		return was
	case !strings.Contains(*now, agentrules.Hidden):
		return *now
	case *now == e.mask.Text(was):
		return was
	}
	e.fail("%s holds %s, which stands for a value that is not shown to you; leave it as it was, or use a {{variable}}", field, agentrules.Hidden)
	return was
}

// rows returns what a table becomes. A row that is given back as it was read keeps
// its value. Rows with one name and different secrets look the same to an agent, so
// each is given back once, in their order.
func (e *editor) rows(field string, was []storage.Row, now []row) []storage.Row {
	var out []storage.Row
	left := slices.Clone(was) // The rows that were not given back yet.
	for _, r := range now {
		at := slices.IndexFunc(left, func(old storage.Row) bool {
			return old.Key == r.Name && old.File == r.File && e.mask.Text(old.Value) == r.Value
		})
		var old storage.Row
		value := r.Value
		switch {
		case at >= 0:
			old = left[at]
			value = old.Value
			left = slices.Delete(left, at, at+1)
		case r.File:
			e.fail("%s: only the user can choose a file to send, in Wayfare", field)
		default:
			value = e.text(field, "", &r.Value)
		}
		description := e.text("the description of "+field, old.Description, &r.Description)
		out = append(out, storage.Row{Key: r.Name, Value: value, Description: description, Off: r.Off, File: r.File})
	}
	// If only some of the rows that look the same came back, it is not known which.
	for _, gone := range left {
		if slices.ContainsFunc(out, func(kept storage.Row) bool {
			return kept.Key == gone.Key && kept.File == gone.File && kept.Value != gone.Value && e.mask.Text(kept.Value) == e.mask.Text(gone.Value)
		}) {
			e.fail("%s: there are several named %s whose values are not shown to you, so give back all of them or none", field, gone.Key)
		}
	}
	return out
}

// body changes the part of the type that is sent. The others stay, as they do on
// the screen.
func (e *editor) body(was storage.Body, now body) storage.Body {
	out := was
	out.Type = now.Type
	switch now.Type {
	case "", storage.BodyNone:
		out.Type = storage.BodyNone
	case storage.BodyURLEncoded:
		out.Form = e.rows("the body", was.Form, now.Fields)
	case storage.BodyMultipart:
		out.Multipart = e.rows("the body", was.Multipart, now.Fields)
	case storage.BodyBinary:
		if now.File != was.File {
			e.fail("the body: only the user can choose a file to send, in Wayfare")
		}
	case storage.BodyRaw:
		out.Text, out.Format = e.text("the body", was.Text, &now.Text), now.Format
		if out.Format == "" {
			out.Format = storage.RawText
		}
		if !slices.Contains([]storage.RawFormat{storage.RawText, storage.RawXML, storage.RawHTML, storage.RawJavaScript}, out.Format) {
			e.fail("a raw body has no format %q; use text, xml, html or javascript", now.Format)
		}
	case storage.BodyJSON:
		out.Text = e.text("the body", was.Text, &now.Text)
	default:
		e.fail("there is no body type %q; use none, json, raw, urlencoded, multipart or binary", now.Type)
	}
	return out
}

// secret returns what the secret of a sign-in becomes. An agent may only name a
// variable, as what it types would stand in its own log. A secret that the user
// typed stays if the agent gives none.
func (e *editor) secret(was, now string) string {
	if now == "" {
		return was
	}
	if !storage.OnlyVariables(now) {
		e.fail("write the secret of a sign-in as a variable, such as {{token}}, and give it its value with set_variables")
	}
	return now
}

func (e *editor) signIn(was storage.SignIn, now signIn) storage.SignIn {
	if now.Type != was.Auth {
		was = storage.SignIn{} // The secret of one way to sign in is not that of another.
	}
	out := storage.SignIn{Auth: now.Type}
	switch now.Type {
	case "":
		out.Auth = storage.AuthNone
	case storage.AuthNone, storage.AuthInherit:
	case storage.AuthBearer:
		out.Bearer.Token = e.secret(was.Bearer.Token, now.Token)
	case storage.AuthBasic:
		out.Basic = engine.BasicAuth{Username: e.text("the username", was.Basic.Username, &now.Username), Password: e.secret(was.Basic.Password, now.Password)}
	case storage.AuthAPIKey:
		out.APIKey = engine.APIKey{Name: e.text("the name of the key", was.APIKey.Name, &now.KeyName), Value: e.secret(was.APIKey.Value, now.KeyValue), In: engine.InHeader}
		if now.In == string(engine.InQuery) {
			out.APIKey.In = engine.InQuery
		}
	case storage.AuthOAuth2:
		out.OAuth2 = engine.OAuth2{
			TokenURL: e.text("the token URL", was.OAuth2.TokenURL, &now.TokenURL), ClientID: e.text("the client ID", was.OAuth2.ClientID, &now.ClientID),
			ClientSecret: e.secret(was.OAuth2.ClientSecret, now.Secret), Scope: e.text("the scope", was.OAuth2.Scope, &now.Scope), In: engine.ClientInHeader,
		}
		if now.In == string(engine.ClientInBody) {
			out.OAuth2.In = engine.ClientInBody
		}
	default:
		e.fail("there is no sign-in type %q; use none, inherit, bearer, basic, apikey or oauth2", now.Type)
	}
	return out
}

// paramsBeside turns on the parameters that were off and that a new URL holds, so
// that none is there twice. One that is on is kept only for its description, as
// its value is in the URL.
func paramsBeside(address string, params []storage.Row) []storage.Row {
	address, _, _ = strings.Cut(address, "#")
	_, query, _ := strings.Cut(address, "?")
	sent := map[string]bool{}
	for part := range strings.SplitSeq(query, "&") {
		name, _, _ := strings.Cut(part, "=")
		if plain, err := url.QueryUnescape(name); err == nil {
			name = plain
		}
		sent[name] = true
	}
	var out []storage.Row
	for _, p := range params {
		if p.Off && sent[p.Key] {
			if p.Description == "" {
				continue
			}
			p.Off = false
		}
		out = append(out, p)
	}
	return out
}

// apply returns a request with the changes of an agent. The zero request is a new
// one.
func (e edit) apply(r storage.Request, mask agentrules.Mask) (storage.Request, error) {
	if r.Method == "" {
		r.Method, r.Auth, r.Body.Type = "GET", storage.AuthNone, storage.BodyNone
	}
	to := editor{mask: mask}
	r.Name = to.text("the name", r.Name, e.Name)
	r.URL = to.text("the URL", r.URL, e.URL)
	if e.URL != nil {
		r.Params = paramsBeside(r.URL, r.Params)
	}
	if e.Method != nil {
		r.Method = strings.ToUpper(strings.TrimSpace(*e.Method))
		if r.Method == "" {
			to.fail("the method is empty")
		}
	}
	if e.Headers != nil {
		r.Headers = to.rows("a header", r.Headers, *e.Headers)
	}
	if e.Body != nil {
		r.Body = to.body(r.Body, *e.Body)
	}
	if e.SignIn != nil {
		r.SetSignIn(to.signIn(r.SignIn(), *e.SignIn))
	}
	r.Pre = to.text("the before script", r.Pre, e.Before)
	r.Tests = to.text("the tests script", r.Tests, e.Tests)
	if to.err == nil && strings.TrimSpace(r.URL) == "" {
		return r, errors.New("the request has no URL")
	}
	return r, to.err
}
