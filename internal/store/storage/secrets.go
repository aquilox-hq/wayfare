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

// WithoutSecrets returns a request as it may be written down. A password, a
// key's value and a token stay only if they name variables, as these files are
// put in Git. Of the ways to sign in, only the chosen one is kept.
func WithoutSecrets(r Request) Request {
	secret := func(value string) string {
		if OnlyVariables(value) {
			return value
		}
		return ""
	}
	bearer, basic, key := r.Bearer, r.Basic, r.APIKey
	r.Bearer, r.Basic, r.APIKey = Bearer{}, engine.BasicAuth{}, engine.APIKey{}
	switch r.Auth {
	case AuthBearer:
		r.Bearer.Token = secret(bearer.Token)
	case AuthBasic:
		r.Basic = engine.BasicAuth{Username: basic.Username, Password: secret(basic.Password)}
	case AuthAPIKey:
		r.APIKey = engine.APIKey{Name: key.Name, Value: secret(key.Value), In: key.In}
	}
	return r
}
