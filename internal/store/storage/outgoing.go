// This file says what a saved request sends.

package storage

import (
	"path"
	"strings"

	"wayfare/internal/core/engine"
)

const contentType = "Content-Type"

// SignInFor returns how a request in a directory (collection, or
// collection/folder) signs in: as it says itself or, if it inherits, as the
// nearest directory outwards that sets a sign-in of its own. If none does, it
// signs in with nothing.
func (l Library) SignInFor(r Request, dir string) SignIn {
	if r.Auth != AuthInherit {
		return r.SignIn()
	}
	for ; dir != "." && dir != ""; dir = path.Dir(dir) {
		if signIn, set := l.SignIns[dir]; set && signIn.Auth != AuthInherit {
			return signIn
		}
	}
	return SignIn{Auth: AuthNone}
}

// Outgoing returns what a request sends: the rows that are on, the body of its
// type, and what it signs in with, which for one that inherits is what
// SignInFor returns. A text body with no Content-Type is given one here; the
// engine does it for forms and files. The settings of the send, such as its
// timeout, are left for the caller.
func Outgoing(r Request, signIn SignIn) engine.Request {
	out := engine.Request{
		Method:   r.Method,
		URL:      r.URL, // It holds the params that are on.
		Headers:  []engine.Header{},
		Encoding: engine.EncodingRaw,
		Fields:   []engine.Field{},
	}
	typed := false
	for _, row := range ticked(r.Headers) {
		out.Headers = append(out.Headers, engine.Header{Key: row.Key, Value: row.Value})
		typed = typed || strings.EqualFold(row.Key, contentType)
	}

	switch r.Body.Type {
	case BodyNone:
	case BodyURLEncoded:
		out.Encoding, out.Fields = engine.EncodingURL, fields(r.Body.Form)
	case BodyMultipart:
		out.Encoding, out.Fields = engine.EncodingMultipart, fields(r.Body.Multipart)
	case BodyBinary:
		out.Encoding, out.File = engine.EncodingFile, r.Body.File
	default:
		out.Body = r.Body.Text
		if out.Body != "" && !typed {
			out.Headers = append(out.Headers, engine.Header{Key: contentType, Value: textType(r.Body)})
		}
	}

	switch signIn.Auth {
	case AuthBearer:
		out.Token = signIn.Bearer.Token
	case AuthBasic:
		out.Basic = &signIn.Basic
	case AuthAPIKey:
		if signIn.APIKey.In != engine.InQuery {
			signIn.APIKey.In = engine.InHeader
		}
		out.APIKey = &signIn.APIKey
	case AuthOAuth2:
		if signIn.OAuth2.In != engine.ClientInBody {
			signIn.OAuth2.In = engine.ClientInHeader
		}
		out.OAuth2 = &signIn.OAuth2
	}
	return out
}

// ticked returns the rows that are sent: those that are on and have a key.
func ticked(rows []Row) []Row {
	var on []Row
	for _, row := range rows {
		if !row.Off && row.Key != "" {
			on = append(on, row)
		}
	}
	return on
}

func fields(rows []Row) []engine.Field {
	sent := []engine.Field{}
	for _, row := range ticked(rows) {
		sent = append(sent, engine.Field{Key: row.Key, Value: row.Value, IsFile: row.File})
	}
	return sent
}

// textType is the Content-Type of a body that is text. A body of a type that is
// not known is taken for JSON, as the screen shows it.
func textType(b Body) string {
	if b.Type != BodyRaw {
		return "application/json"
	}
	switch b.Format {
	case RawXML:
		return "application/xml"
	case RawHTML:
		return "text/html"
	case RawJavaScript:
		return "application/javascript"
	default:
		return "text/plain"
	}
}

// MissingSecret says what a sign-in has no secret for, to follow the name of
// the request, or returns "" if nothing is missing. A request's file
// never holds a typed secret, so one read from it may lack it.
func MissingSecret(s SignIn) string {
	switch {
	case s.Auth == AuthBearer && strings.TrimSpace(s.Bearer.Token) == "":
		return "sends a bearer token, and has none"
	case s.Auth == AuthBasic && s.Basic.Password == "":
		return "signs in with Basic auth, and has no password"
	case s.Auth == AuthAPIKey && s.APIKey.Value == "":
		return "sends an API key, and it has no value"
	case s.Auth == AuthOAuth2 && s.OAuth2.ClientSecret == "":
		return "signs in with OAuth 2.0, and has no client secret"
	}
	return ""
}
