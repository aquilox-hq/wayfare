// This file turns the spec's security into a sign-in. No value is taken from
// the file: each is a variable, left empty in the environment for the user.

package openapi

import (
	"net/url"
	"strings"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/storage"
)

func variableName(name string) string { return "{{" + name + "}}" }

// signIn is what a security list asks for. The list offers choices, and the
// first that Wayfare has is taken. An empty one asks for nothing.
func (r *reader) signIn(security node, server string) storage.SignIn {
	for _, choice := range security.items() {
		needed := choice.pairs()
		if len(needed) == 0 {
			continue // Signing in is optional, so another choice is better.
		}
		// A choice can need two schemes at once, which a request cannot send.
		if len(needed) > 1 {
			r.notes.Add(lostAuth)
		}
		scheme := r.resolve(r.root.get("components").get("securitySchemes").get(needed[0].key))
		if out, ok := r.scheme(scheme, needed[0].value, server); ok {
			return out
		}
		r.notes.Add(lostAuth)
	}
	return storage.SignIn{Auth: storage.AuthNone}
}

func (r *reader) scheme(scheme, scopes node, server string) (storage.SignIn, bool) {
	switch scheme.get("type").text() {
	case "http":
		switch strings.ToLower(scheme.get("scheme").text()) {
		case "bearer":
			r.variable(token, "", true)
			return storage.SignIn{Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: variableName(token)}}, true
		case "basic":
			r.variable(username, "", false)
			r.variable(password, "", true)
			return storage.SignIn{Auth: storage.AuthBasic,
				Basic: engine.BasicAuth{Username: variableName(username), Password: variableName(password)}}, true
		}
	case "apiKey":
		place := engine.KeyPlace(scheme.get("in").text())
		if place != engine.InHeader && place != engine.InQuery {
			return storage.SignIn{}, false
		}
		r.variable(apiKey, "", true)
		return storage.SignIn{Auth: storage.AuthAPIKey,
			APIKey: engine.APIKey{Name: scheme.get("name").text(), Value: variableName(apiKey), In: place}}, true
	case "oauth2":
		flow := scheme.get("flows").get("clientCredentials")
		if !flow.exists() {
			return storage.SignIn{}, false
		}
		wanted := []string{}
		for _, scope := range scopes.items() {
			wanted = append(wanted, scope.text())
		}
		r.variable(clientID, "", false)
		r.variable(clientSecret, "", true)
		return storage.SignIn{Auth: storage.AuthOAuth2, OAuth2: engine.OAuth2{
			TokenURL: absolute(server, flow.get("tokenUrl").text()),
			ClientID: variableName(clientID), ClientSecret: variableName(clientSecret),
			Scope: strings.Join(wanted, " "), In: engine.ClientInHeader,
		}}, true
	}
	return storage.SignIn{}, false
}

// absolute completes an address that the spec gives relative to its server.
func absolute(server, address string) string {
	base, err := url.Parse(server + "/")
	if err != nil {
		return address
	}
	relative, err := url.Parse(address)
	if err != nil {
		return address
	}
	return base.ResolveReference(relative).String()
}
