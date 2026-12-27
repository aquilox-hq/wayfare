// This file says which secrets may be written to disk.

package storage

import (
	"regexp"

	"wayfare/internal/core/engine"
)

// onlyVariables matches one or more variables, which may follow the word that
// says what kind of token they are.
var onlyVariables = regexp.MustCompile(`^\s*((?i:bearer|basic|token)\s+)?(\{\{[^{}]*\}\}\s*)+$`)

// OnlyVariables says whether a value holds no secret of its own: it is made of
// {{names}} alone, and the name of a variable is not a secret.
func OnlyVariables(value string) bool {
	return onlyVariables.MatchString(value)
}

// SecretField is where a request holds the secret of its way to sign in, or nil if
// that has none.
func (r *Request) SecretField() *string {
	switch r.Auth {
	case AuthBearer:
		return &r.Bearer.Token
	case AuthBasic:
		return &r.Basic.Password
	case AuthAPIKey:
		return &r.APIKey.Value
	case AuthOAuth2:
		return &r.OAuth2.ClientSecret
	}
	return nil
}

// TypedSecret is the secret typed in a request, which its file does not hold, or
// "" if there is none.
func (r Request) TypedSecret() string {
	if field := r.SecretField(); field != nil && !OnlyVariables(*field) {
		return *field
	}
	return ""
}

// WithoutSecrets returns a request as it may be written down.
func WithoutSecrets(r Request) Request {
	r.SetSignIn(r.SignIn().withoutSecrets())
	return r
}

// withoutSecrets keeps a password, a key's value and a token only if they name
// variables, as these files are put in Git. Of the ways to sign in, only the
// chosen one is kept.
func (s SignIn) withoutSecrets() SignIn {
	secret := func(value string) string {
		if OnlyVariables(value) {
			return value
		}
		return ""
	}
	kept := SignIn{Auth: s.Auth}
	switch s.Auth {
	case AuthBearer:
		kept.Bearer.Token = secret(s.Bearer.Token)
	case AuthBasic:
		kept.Basic = engine.BasicAuth{Username: s.Basic.Username, Password: secret(s.Basic.Password)}
	case AuthAPIKey:
		kept.APIKey = engine.APIKey{Name: s.APIKey.Name, Value: secret(s.APIKey.Value), In: s.APIKey.In}
	case AuthOAuth2:
		kept.OAuth2 = s.OAuth2
		kept.OAuth2.ClientSecret = secret(s.OAuth2.ClientSecret)
	}
	return kept
}
