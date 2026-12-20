// This file holds the ways a request signs in, other than a bearer token.

package engine

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// BasicAuth is a user name and a password, sent as HTTP Basic authentication.
type BasicAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// KeyPlace says where an API key is sent.
type KeyPlace string

// The places an API key can be sent in.
const (
	InHeader KeyPlace = "header"
	InQuery  KeyPlace = "query"
)

// APIKey is a named secret, sent as a header or as a query parameter. With no
// name, nothing is sent.
type APIKey struct {
	Name  string   `json:"name"`
	Value string   `json:"value"`
	In    KeyPlace `json:"in"`
}

// WithKey returns a URL's query with the key added at its end, in place of any
// parameter of the same name. The rest of the query is kept as it is written.
func WithKey(query string, key APIKey) string {
	var pairs []string
	for pair := range strings.SplitSeq(query, "&") {
		name, _, _ := strings.Cut(pair, "=")
		if unescaped, err := url.QueryUnescape(name); err == nil {
			name = unescaped
		}
		if pair != "" && name != key.Name {
			pairs = append(pairs, pair)
		}
	}
	return strings.Join(append(pairs, url.QueryEscape(key.Name)+"="+url.QueryEscape(key.Value)), "&")
}

// withholdKey keeps an API key from a server it was not meant for. net/http
// drops Authorization on a redirect to another domain, but it knows nothing of
// a key: it copies a header of any other name, and it names the address it came
// from, query included, in Referer.
func withholdKey(next *http.Request, via []*http.Request, key APIKey) {
	home := via[0].URL.Hostname()
	// Once a redirect has left the domain, the key stays behind, even if a later
	// one leads back, as the other server chose that address.
	away := slices.ContainsFunc(append(slices.Clone(via), next), func(r *http.Request) bool {
		host := r.URL.Hostname()
		return !strings.EqualFold(host, home) && !strings.HasSuffix(strings.ToLower(host), "."+strings.ToLower(home))
	})
	if !away {
		return
	}
	if key.In == InQuery {
		next.Header.Del("Referer")
	} else {
		next.Header.Del(key.Name)
	}
}
