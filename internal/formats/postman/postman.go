// Package postman reads and writes collections in Postman's Collection v2.1
// format. It knows nothing about the app.
//
// This file holds the JSON types; encode.go writes them, and decode.go reads
// them.
package postman

import (
	"encoding/json"
	"strings"
)

const schema = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"

// These are the values of "mode", "type" and "language" that are used here.
const (
	modeRaw        = "raw"
	modeURLEncoded = "urlencoded"
	modeFormData   = "formdata"
	modeFile       = "file"

	listenBefore = "prerequest"
	listenAfter  = "test"

	authBearer = "bearer"
	authBasic  = "basic"
	authAPIKey = "apikey"
	authOAuth2 = "oauth2"

	// The one OAuth 2.0 grant Wayfare has.
	grantClient = "client_credentials"
	authNone    = "noauth"

	typeText = "text"
	typeFile = "file"

	languageJSON = "json"
)

type collection struct {
	Info     info              `json:"info"`
	Item     []item            `json:"item"`
	Auth     *auth             `json:"auth,omitempty"`
	Event    []json.RawMessage `json:"event,omitempty"`
	Variable []json.RawMessage `json:"variable,omitempty"`
}

type info struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
}

// item is a request, or else a folder of items.
type item struct {
	Name    string   `json:"name"`
	Item    *[]item  `json:"item,omitempty"`
	Request *request `json:"request,omitempty"`
	Auth    *auth    `json:"auth,omitempty"`
	Event   []event  `json:"event,omitempty"`
}

// event is a script, and says when it runs: "prerequest" or "test".
type event struct {
	Listen string `json:"listen"`
	Script script `json:"script"`
}

type script struct {
	Type string `json:"type,omitempty"`
	Exec lines  `json:"exec"`
}

// lines are the lines of a script. Some tools write one string instead.
type lines []string

// UnmarshalJSON reads the lines as a list or as one string.
func (l *lines) UnmarshalJSON(data []byte) error {
	var only string
	if json.Unmarshal(data, &only) == nil {
		*l = strings.Split(only, "\n")
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		*l = nil // A script written in any other way is not a script.
		return nil
	}
	*l = many
	return nil
}

type request struct {
	Method string  `json:"method"`
	Header headers `json:"header"`
	URL    address `json:"url"`
	Body   *body   `json:"body,omitempty"`
	Auth   *auth   `json:"auth,omitempty"`
}

// UnmarshalJSON also takes the short form, which is the URL alone.
func (r *request) UnmarshalJSON(data []byte) error {
	var only string
	if json.Unmarshal(data, &only) == nil {
		*r = request{URL: address{Raw: only}}
		return nil
	}
	type full request
	return json.Unmarshal(data, (*full)(r))
}

type headers []pair

// UnmarshalJSON drops the old form, which has all the headers in one string.
func (h *headers) UnmarshalJSON(data []byte) error {
	var old string
	if json.Unmarshal(data, &old) == nil {
		for _, line := range strings.Split(old, "\n") {
			if key, value, found := strings.Cut(line, ":"); found {
				*h = append(*h, pair{Key: strings.TrimSpace(key), Value: text(strings.TrimSpace(value))})
			}
		}
		return nil
	}
	return json.Unmarshal(data, (*[]pair)(h))
}

type address struct {
	Raw      string            `json:"raw"`
	Protocol string            `json:"protocol,omitempty"`
	Host     parts             `json:"host,omitempty"`
	Port     string            `json:"port,omitempty"`
	Path     parts             `json:"path,omitempty"`
	Query    []pair            `json:"query,omitempty"`
	Hash     string            `json:"hash,omitempty"`
	Variable []json.RawMessage `json:"variable,omitempty"`
}

// UnmarshalJSON also takes a URL given as a string.
func (a *address) UnmarshalJSON(data []byte) error {
	var only string
	if json.Unmarshal(data, &only) == nil {
		*a = address{Raw: only}
		return nil
	}
	type full address
	return json.Unmarshal(data, (*full)(a))
}

// parts is a host or a path, either split into parts or whole.
type parts []string

// UnmarshalJSON reads the parts as a list or as one string.
func (p *parts) UnmarshalJSON(data []byte) error {
	var only string
	if json.Unmarshal(data, &only) == nil {
		*p = parts{only}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(p))
}

// text is a string that other tools may have written as something else.
type text string

// UnmarshalJSON reads a string, a description object or any other value.
func (t *text) UnmarshalJSON(data []byte) error {
	var s string
	if json.Unmarshal(data, &s) == nil {
		*t = text(s)
		return nil
	}
	// This is a description with a type of its own.
	var described struct {
		Content string `json:"content"`
	}
	if json.Unmarshal(data, &described) == nil {
		*t = text(described.Content)
		return nil
	}
	*t = text(data) // The value is a number, or true or false.
	return nil
}

type pair struct {
	Key         string `json:"key"`
	Value       text   `json:"value"`
	Description text   `json:"description,omitempty"`
	Disabled    bool   `json:"disabled,omitempty"`
	Type        string `json:"type,omitempty"`
}

type body struct {
	Mode       string    `json:"mode"`
	Raw        string    `json:"raw,omitempty"`
	URLEncoded []pair    `json:"urlencoded,omitempty"`
	FormData   []pair    `json:"formdata,omitempty"`
	File       *filePart `json:"file,omitempty"`
	Options    *options  `json:"options,omitempty"`
}

// MarshalJSON writes a form's file fields as Postman does, with src in place of
// value.
func (b body) MarshalJSON() ([]byte, error) {
	type field struct {
		Key         string `json:"key"`
		Value       text   `json:"value,omitempty"`
		Src         text   `json:"src,omitempty"`
		Description text   `json:"description,omitempty"`
		Disabled    bool   `json:"disabled,omitempty"`
		Type        string `json:"type"`
	}
	type full body
	out := struct {
		full
		FormData []field `json:"formdata,omitempty"`
	}{full: full(b)}
	for _, p := range b.FormData {
		f := field{Key: p.Key, Value: p.Value, Description: p.Description, Disabled: p.Disabled, Type: p.Type}
		if p.Type == typeFile {
			f.Value, f.Src = "", p.Value
		}
		out.FormData = append(out.FormData, f)
	}
	return json.Marshal(out)
}

type filePart struct {
	Src text `json:"src"`
}

type options struct {
	Raw struct {
		Language string `json:"language"`
	} `json:"raw"`
}

type auth struct {
	Type   string          `json:"type"`
	Bearer json.RawMessage `json:"bearer,omitempty"`
	Basic  json.RawMessage `json:"basic,omitempty"`
	APIKey json.RawMessage `json:"apikey,omitempty"`
	OAuth2 json.RawMessage `json:"oauth2,omitempty"`
}

// The names of the values a sign-in holds.
const (
	authToken    = "token"
	authUsername = "username"
	authPassword = "password"
	authKey      = "key"
	authValue    = "value"
	authPlace    = "in"

	authGrant        = "grant_type"
	authTokenURL     = "accessTokenUrl"
	authClientID     = "clientId"
	authClientSecret = "clientSecret"
	authScope        = "scope"
	authClientPlace  = "client_authentication"
)
