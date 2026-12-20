package engine

import (
	"maps"
	"net/http"
	"net/http/httptrace"
	"slices"
	"sync"
)

// Hop is one request as it went on the wire, and the answer to it. A send that
// follows redirects makes one for each request.
type Hop struct {
	Method string `json:"method"`
	// URL is where the request went, without any user name or password.
	URL string `json:"url"`
	// Sent are the request's headers as they were written, in that order, the
	// ones net/http adds included (Host, Content-Length, Accept-Encoding, the
	// cookies). Over HTTP/2 their names are in lower case, and the
	// pseudo-headers, such as ":authority", come first. A request that failed
	// before its headers were written, as when no server has its name, holds
	// those it carried instead, sorted by name, without the ones net/http adds.
	Sent []Header `json:"sent"`
	// Protocol is the one the answer came in, such as "HTTP/1.1" or "HTTP/2.0".
	Protocol string `json:"protocol"`
	Status   int    `json:"status"`
	Line     string `json:"line"` // Line is the status line, such as "302 Found".
	// Headers are the answer's, sorted by name.
	Headers []Header `json:"headers"`
}

// wire is a RoundTripper that notes each request it carries, and the answer to
// it. It is made for one attempt at a send: the client calls it once for the
// request, and once more for each redirect it follows.
type wire struct {
	next http.RoundTripper

	// The transport writes a request's headers from its own goroutine, so the
	// hops are guarded.
	mu   sync.Mutex
	hops []*Hop
}

// RoundTrip sends req through the transport, noting what is written.
func (w *wire) RoundTrip(req *http.Request) (*http.Response, error) {
	hop := &Hop{Method: req.Method, URL: Address(req.URL), Sent: []Header{}, Headers: []Header{}}
	w.mu.Lock()
	w.hops = append(w.hops, hop)
	w.mu.Unlock()

	// This trace is added to the one that times the send, whose hooks still
	// run. It belongs to this request alone, so each hop gets its own headers.
	trace := &httptrace.ClientTrace{
		WroteHeaderField: func(key string, values []string) {
			w.mu.Lock()
			defer w.mu.Unlock()
			for _, value := range values {
				hop.Sent = append(hop.Sent, Header{key, value})
			}
		},
	}
	res, err := w.next.RoundTrip(req.WithContext(httptrace.WithClientTrace(req.Context(), trace)))
	if err != nil {
		w.mu.Lock()
		defer w.mu.Unlock()
		// Nothing was written, so what the request carried is all there is to show.
		if len(hop.Sent) == 0 {
			hop.Sent = headersOf(req.Header)
		}
		return nil, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	hop.Protocol = res.Proto
	hop.Status = res.StatusCode
	hop.Line = res.Status
	hop.Headers = headersOf(res.Header)
	return res, nil
}

// record returns the hops noted so far, in the order they were sent.
func (w *wire) record() []Hop {
	w.mu.Lock()
	defer w.mu.Unlock()
	hops := make([]Hop, 0, len(w.hops))
	for _, hop := range w.hops {
		hops = append(hops, *hop)
	}
	return hops
}

// headersOf lists headers sorted by name, a line for each value.
func headersOf(h http.Header) []Header {
	list := []Header{}
	for _, key := range slices.Sorted(maps.Keys(h)) {
		for _, value := range h[key] {
			list = append(list, Header{key, value})
		}
	}
	return list
}
