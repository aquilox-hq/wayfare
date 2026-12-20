package storage

import "wayfare/internal/core/engine"

// BodyType says which of a request's bodies is sent.
type BodyType string

// The types of body a request can send.
const (
	BodyNone       BodyType = "none"
	BodyJSON       BodyType = "json"
	BodyRaw        BodyType = "raw"
	BodyURLEncoded BodyType = "urlencoded"
	BodyMultipart  BodyType = "multipart"
	BodyBinary     BodyType = "binary"
)

// RawFormat is what a raw body holds.
type RawFormat string

// The formats a raw body can hold.
const (
	RawText       RawFormat = "text"
	RawXML        RawFormat = "xml"
	RawHTML       RawFormat = "html"
	RawJavaScript RawFormat = "javascript"
)

// AuthType is how a request signs in.
type AuthType string

// The ways a request can sign in.
const (
	AuthNone   AuthType = "none"
	AuthBearer AuthType = "bearer"
	AuthBasic  AuthType = "basic"
	AuthAPIKey AuthType = "apikey"
	AuthOAuth2 AuthType = "oauth2" // With the client credentials grant.
	// AuthInherit takes the sign-in of the folder or collection around.
	AuthInherit AuthType = "inherit"
)

// Bearer is what a bearer sign-in sends.
type Bearer struct {
	Token string `json:"token" yaml:"token,omitempty"`
}

// Row is a line of a key/value table.
type Row struct {
	Key         string `json:"key" yaml:"key"`
	Value       string `json:"value" yaml:"value,omitempty"`
	Description string `json:"description" yaml:"description,omitempty"`
	Off         bool   `json:"off" yaml:"disabled,omitempty"`
	File        bool   `json:"file" yaml:"file,omitempty"` // File says that Value is the path of a file.
}

// Body holds every kind of body, so that changing the type loses nothing.
type Body struct {
	Type      BodyType  `json:"type" yaml:"type"`
	Format    RawFormat `json:"format" yaml:"format,omitempty"`
	Text      string    `json:"text" yaml:"text,omitempty"`
	Form      []Row     `json:"form" yaml:"form,omitempty"`
	Multipart []Row     `json:"multipart" yaml:"multipart,omitempty"`
	File      string    `json:"file" yaml:"file,omitempty"`
}

// Request is what a file holds. A secret typed into it is never written to
// these files, which people put in Git: see WithoutSecrets.
type Request struct {
	Name   string `json:"name" yaml:"name"`
	Method string `json:"method" yaml:"method"`
	URL    string `json:"url" yaml:"url"`
	// Params holds only what the URL cannot: rows that are switched off, and
	// descriptions.
	Params  []Row    `json:"params" yaml:"params,omitempty"`
	Headers []Row    `json:"headers" yaml:"headers,omitempty"`
	Body    Body     `json:"body" yaml:"body"`
	Auth    AuthType `json:"auth" yaml:"auth"`
	// Bearer, Basic and APIKey hold what the ways to sign in send. A file
	// without them reads as before, so the version stays the same.
	Bearer Bearer           `json:"bearer" yaml:"bearer,omitempty"`
	Basic  engine.BasicAuth `json:"basic" yaml:"basic,omitempty"`
	APIKey engine.APIKey    `json:"apiKey" yaml:"apikey,omitempty"`
	OAuth2 engine.OAuth2    `json:"oauth2" yaml:"oauth2,omitempty"`
	// Pre and Tests are scripts, run before a send and on its response (see
	// internal/core/script). A file without them reads as before, so the
	// version stays the same.
	Pre   string `json:"pre" yaml:"pre,omitempty"`
	Tests string `json:"tests" yaml:"tests,omitempty"`
}
