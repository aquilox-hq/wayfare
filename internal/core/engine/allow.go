// This file lets a caller say which servers a send may reach.

package engine

import (
	"net/http"
	"net/url"
)

// refusal is the error of a server that Allow did not take.
type refusal struct{ reason error }

func (r *refusal) Error() string { return r.reason.Error() }

func (r *refusal) Unwrap() error { return r.reason }

// guarded is a RoundTripper that asks before each request it carries. Every
// request passes a transport, those that follow a redirect or get a token
// included, so nothing goes around it.
type guarded struct {
	next  http.RoundTripper
	allow func(*url.URL) error
}

// guard puts the check of a request in front of a transport, if it has one.
func guard(r Request, next http.RoundTripper) http.RoundTripper {
	if r.Allow == nil {
		return next
	}
	return guarded{next, r.Allow}
}

// RoundTrip sends req, or fails if its server is not allowed.
func (g guarded) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := g.allow(req.URL); err != nil {
		if req.Body != nil {
			_ = req.Body.Close() // A RoundTripper must, even when it fails; nothing was read.
		}
		return nil, &refusal{err}
	}
	return g.next.RoundTrip(req)
}
