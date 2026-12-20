package engine

import (
	"errors"
	"net/http"
)

// MethodQuery is the QUERY method. It asks for data as GET does, but carries
// its question in the body (RFC 10008).
const MethodQuery = "QUERY"

const maxRedirects = 10

// followRedirect returns the check that net/http makes before each redirect.
//
// It keeps a QUERY request a QUERY, with its body, through a 301, 302, 307 or
// 308, as RFC 10008 asks; a 303 turns it into a GET. Left to itself, net/http
// would also turn it into a GET on a 301 or 302, and once it has dropped the
// body, it never sends it again.
func followRedirect(key *APIKey) func(*http.Request, []*http.Request) error {
	return func(next *http.Request, via []*http.Request) error {
		// This is the limit net/http has, which this function replaces.
		if len(via) >= maxRedirects {
			return errors.New("stopped after 10 redirects")
		}
		if key != nil && key.Name != "" {
			withholdKey(next, via, *key)
		}
		return keepQuery(next, via)
	}
}

func keepQuery(next *http.Request, via []*http.Request) error {
	first, last := via[0], via[len(via)-1]
	if last.Method != MethodQuery || next.Response.StatusCode == http.StatusSeeOther {
		return nil
	}
	next.Method = MethodQuery
	if first.GetBody == nil {
		return nil
	}
	body, err := first.GetBody()
	if err != nil {
		return err
	}
	next.Body, next.GetBody, next.ContentLength = body, first.GetBody, first.ContentLength
	for _, header := range []string{"Content-Type", "Content-Encoding", "Content-Language"} {
		if values := first.Header.Values(header); len(values) > 0 {
			next.Header[header] = values
		}
	}
	return nil
}
