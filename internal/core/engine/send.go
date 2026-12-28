// Package engine sends HTTP requests and reports what happened. It knows
// nothing about the app, so a command line tool can use it too.
package engine

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"wayfare/internal/core/bodytools"
)

const (
	// PreviewBytes is how much of a response's body Body holds: what the
	// screen shows at first. The rest is read from the Keeper, a page at a time.
	PreviewBytes = 1536 << 10
	// MaxStored is the most of a body that a Keeper is given. The download
	// stops there, so that a server that keeps sending cannot fill the disk.
	MaxStored = 200 << 20
	// MaxRetries is the most times a request is sent again.
	MaxRetries = 5

	retryDelay = time.Second

	userAgent = "Wayfare"
)

// Header is one header line.
type Header struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Request is what to send.
type Request struct {
	Method  string   `json:"method"`
	URL     string   `json:"url"`
	Headers []Header `json:"headers"`
	// Encoding picks which of Body, Fields and File is sent. Empty means Body.
	Encoding Encoding `json:"encoding"`
	Body     string   `json:"body"`
	Fields   []Field  `json:"fields"`
	File     string   `json:"file"` // File is the path of a file.
	// Token, if set, is sent as a bearer token.
	Token string `json:"token"`
	// Basic and APIKey, if set, are the other ways to sign in.
	Basic  *BasicAuth `json:"basic"`
	APIKey *APIKey    `json:"apiKey"`
	// OAuth2, if set, has a token got for it, which is sent in Token's place.
	OAuth2 *OAuth2 `json:"oauth2"`
	// NoRedirects returns a redirect as the response instead of following it.
	NoRedirects bool `json:"noRedirects"`
	// Retries is how many more times to send after a failure: no complete
	// response, or a status of 429, 502, 503 or 504.
	Retries int `json:"retries"`
	// Timeout is how many seconds one attempt may take, redirects and body
	// included. Zero sets no limit.
	Timeout int `json:"timeout"`
	// SkipVerify accepts any TLS certificate, such as a self-signed one. Anyone
	// on the way can then pose as the server.
	SkipVerify bool `json:"skipVerify"`
	// Reuse sends over a connection kept open from an earlier request to the same
	// server, if there is one, and keeps this one's for the next.
	Reuse bool `json:"reuse"`
	// NoCookies leaves Jar alone: none of its cookies are sent, and none that
	// come back are kept.
	NoCookies bool `json:"noCookies"`
	// Jar holds the cookies to send and takes those that come back. The caller
	// sets it; with none, no cookies are kept.
	Jar http.CookieJar `json:"-"`
	// Keep, if set, is given the whole body, up to MaxStored, as it arrives.
	Keep Keeper `json:"-"`
	// Allow, if set, is asked before each request that goes out: the first, each
	// redirect, and the one that gets a token. An error from it stops the send.
	Allow func(*url.URL) error `json:"-"`
}

// Keeper keeps whole bodies, which Body holds only the start of.
type Keeper interface {
	// Keep reads r to its end and returns an id for what it read. If r fails,
	// it keeps nothing and returns the error.
	Keep(r io.Reader, contentType string) (id string, err error)
	// Release lets go of a body that is no longer needed.
	Release(id string)
}

// Response is what came back. Any status counts, 404 and 500 included.
type Response struct {
	Status  int      `json:"status"`
	Line    string   `json:"line"` // Line is the status line, such as "200 OK".
	Headers []Header `json:"headers"`
	// Cookies are those set on the way, by redirects as well as the response.
	Cookies []Cookie `json:"cookies"`
	Body    string   `json:"body"`
	// Host is the server that answered, after any redirects, and URL is the
	// address it answered at, without any user name or password.
	Host string `json:"host"`
	URL  string `json:"url"`
	// Size is the length of the whole body in bytes, after decompression.
	Size int64 `json:"size"`
	// Shown is how many bytes of the body Body holds, where the rest starts.
	// It is less than Size when Body holds only the start.
	Shown int64 `json:"shown"`
	// BodyID names the whole body, given to the request's Keeper; empty without one.
	BodyID string `json:"bodyId"`
	// Stopped says the body was longer than MaxStored, and the rest was not read.
	Stopped bool `json:"stopped"`
	// Kind says what the body is, from its first bytes and its type, and so how
	// the screen shows it.
	Kind bodytools.Kind `json:"kind"`
	// Duration is in milliseconds, from the start until the body was read.
	Duration float64  `json:"duration"`
	Timing   []Timing `json:"timing"`
	// Reused says the connection was already open, so DNS, TCP and TLS did not
	// happen and are not in Timing.
	Reused bool `json:"reused"`
	// Attempts is how many times the request was sent. Duration, Timing and
	// Hops are those of the last one.
	Attempts int `json:"attempts"`
	// Hops are the requests that went on the wire, the first and one for each
	// redirect, with the answer to each. A send that fails still returns those
	// that went, beside its error, so the console can show them; the last one
	// may have no answer.
	Hops []Hop `json:"hops"`
	// Failure is never set by Send, which returns it as its error. It is here
	// for a caller that passes on one value.
	Failure *Failure `json:"failure,omitempty"`
}

// Sender sends requests, and holds the connections kept for those that ask to
// reuse one. The zero value is ready to use.
type Sender struct {
	mu sync.Mutex
	// The kept transports are keyed by SkipVerify, because a connection opened
	// without checking the certificate must never carry a request that asked
	// for the check.
	kept map[bool]*http.Transport
	// tokens are those got for OAuth 2.0, kept in memory only.
	tokens map[tokenKey]keptToken
}

// Send sends the request, again if it fails and retries were asked for, and
// reads the response. The error means that no complete response arrived; the
// Response then holds only the Hops of the last attempt.
func (s *Sender) Send(ctx context.Context, r Request) (Response, error) {
	if r.OAuth2 == nil {
		return s.sendSigned(ctx, r)
	}
	// Getting the token is no part of the request's timing.
	token, err := s.Token(ctx, r)
	if err != nil {
		return Response{}, err
	}
	r.Token = token
	response, err := s.sendSigned(ctx, r)
	if response.Status == http.StatusUnauthorized {
		s.forgetToken(r)
	}
	return response, err
}

// sendSigned sends a request that has all it signs in with.
func (s *Sender) sendSigned(ctx context.Context, r Request) (Response, error) {
	if r.Reuse {
		return send(ctx, r, s.keptFor(r.SkipVerify))
	}
	transport := newTransport(r.SkipVerify)
	// A new connection every time, so that each send times every phase.
	transport.DisableKeepAlives = true
	return send(ctx, r, transport)
}

func (s *Sender) keptFor(skipVerify bool) *http.Transport {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.kept == nil {
		s.kept = map[bool]*http.Transport{}
	}
	if s.kept[skipVerify] == nil {
		s.kept[skipVerify] = newTransport(skipVerify)
	}
	return s.kept[skipVerify]
}

func newTransport(skipVerify bool) *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if skipVerify {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return transport
}

func send(ctx context.Context, r Request, transport http.RoundTripper) (Response, error) {
	retries := min(r.Retries, MaxRetries)
	for attempt := 1; ; attempt++ {
		response, retry, err := sendOnce(ctx, r, transport)
		if !retry || attempt > retries {
			var failure *Failure
			if errors.As(err, &failure) {
				failure.Attempts = attempt
			}
			response.Attempts = attempt
			return response, err
		}
		// This attempt's body is not the one returned.
		if response.BodyID != "" {
			r.Keep.Release(response.BodyID)
		}
		select {
		case <-ctx.Done():
			return Response{}, ctx.Err()
		case <-time.After(retryDelay):
		}
	}
}

// sendOnce makes one attempt. retry says that another one might do better.
func sendOnce(ctx context.Context, r Request, transport http.RoundTripper) (_ Response, retry bool, _ error) {
	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(r.Timeout)*time.Second)
		defer cancel()
	}

	trace := newRecorder()
	req, err := build(httptrace.WithClientTrace(ctx, trace.hooks()), r)
	if err != nil {
		return Response{}, false, err
	}

	cookies := &cookieLog{jar: r.Jar, set: []Cookie{}}
	if r.NoCookies {
		cookies.jar = nil
	}
	wire := &wire{next: transport}
	client := &http.Client{Transport: guard(r, wire), Jar: cookies, CheckRedirect: followRedirect(r.APIKey)}
	if r.NoRedirects {
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	res, err := client.Do(req)
	if err != nil {
		failure := explain(ctx, err, r.Timeout)
		// The same certificate would come again, and so would a refusal.
		again := failure.Kind != FailureCertificate && failure.Kind != FailureRefused
		return Response{Hops: wire.record()}, again, failure
	}
	defer res.Body.Close()

	read, err := readBody(res, r.Keep)
	if err != nil {
		return Response{Hops: wire.record()}, true, explain(ctx, err, r.Timeout)
	}
	timing, duration, reused := trace.finish()
	// Where the body goes on, the start is cut at a whole character, and the
	// rest is read from there. A whole body is kept as it is: its last bytes may
	// not be UTF-8, and nothing comes after them.
	shown := read.start.Bytes()
	if read.size > int64(len(shown)) {
		shown = bodytools.WholeRunes(shown)
	}

	response := Response{
		Status:   res.StatusCode,
		Line:     res.Status,
		Headers:  headersOf(res.Header),
		Cookies:  cookies.set,
		Body:     string(shown),
		Shown:    int64(len(shown)),
		Host:     res.Request.URL.Host,
		URL:      Address(res.Request.URL),
		Size:     read.size,
		BodyID:   read.id,
		Stopped:  read.stopped,
		Kind:     bodytools.KindOf(read.start.Bytes(), res.Header.Get("Content-Type")),
		Duration: duration,
		Timing:   timing,
		Reused:   reused,
		Hops:     wire.record(),
	}
	return response, isTemporary(res.StatusCode), nil
}

// read is what readBody found.
type read struct {
	start   bytes.Buffer // the first PreviewBytes
	size    int64        // how many bytes were read, the whole body unless stopped
	id      string       // the Keeper's id for the whole body
	stopped bool         // the body went on past MaxStored
}

// Write keeps the start of what it is given, and counts all of it.
func (b *read) Write(p []byte) (int, error) {
	if room := PreviewBytes - b.start.Len(); room > 0 {
		b.start.Write(p[:min(room, len(p))])
	}
	b.size += int64(len(p))
	return len(p), nil
}

// readBody reads a response's body, up to MaxStored. Its start is kept as
// text, and with a Keeper, the whole of it is kept there as it is read.
func readBody(res *http.Response, keep Keeper) (*read, error) {
	got := &read{}
	limited := io.LimitReader(res.Body, MaxStored)
	var err error
	if keep != nil {
		got.id, err = keep.Keep(io.TeeReader(limited, got), res.Header.Get("Content-Type"))
	} else {
		_, err = io.Copy(got, limited)
	}
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	// One byte more says the body went on; the rest of it is never read.
	if got.size == MaxStored {
		var more [1]byte
		n, _ := io.ReadFull(res.Body, more[:])
		got.stopped = n > 0
	}
	return got, nil
}

func isTemporary(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

var variable = regexp.MustCompile(`\{\{[^{}]*\}\}`)

func build(ctx context.Context, r Request) (*http.Request, error) {
	// A variable that Fill had no value for is never sent as written. The body is
	// left alone, where braces may be meant.
	parts := []string{r.URL, r.Token}
	for _, h := range r.Headers {
		parts = append(parts, h.Key, h.Value)
	}
	if r.Basic != nil {
		parts = append(parts, r.Basic.Username, r.Basic.Password)
	}
	if r.APIKey != nil {
		parts = append(parts, r.APIKey.Name, r.APIKey.Value)
	}
	if failure := unfilled(parts...); failure != nil {
		return nil, failure
	}

	u, err := ParseURL(r.URL)
	if err != nil {
		return nil, &Unsent{"the address is not valid", err}
	}
	u.RawQuery = EscapeQuery(u.RawQuery)
	if key := r.APIKey; key != nil && key.Name != "" && key.In == InQuery {
		u.RawQuery = WithKey(u.RawQuery, *key)
	}

	body, contentType, err := encodeBody(r)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &Unsent{"a file to send is not there", err}
	}
	if err != nil {
		return nil, &Unsent{"a file to send is not chosen, cannot be read, or is larger than 100 MB", err}
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, u.String(), body)
	if err != nil {
		return nil, &Unsent{"the request is not valid", fmt.Errorf("invalid request: %w", err)}
	}

	for _, h := range r.Headers {
		switch {
		case h.Key == "":
		case strings.EqualFold(h.Key, "Host"):
			req.Host = h.Value // net/http ignores a Host header, so it is set here.
		default:
			req.Header.Add(h.Key, h.Value)
		}
	}
	// A multipart body can only be read with the boundary it was built with, so
	// its type replaces any the headers give.
	if contentType != "" && (r.Encoding == EncodingMultipart || req.Header.Get("Content-Type") == "") {
		req.Header.Set("Content-Type", contentType)
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", userAgent)
	}
	if r.Token != "" {
		req.Header.Set("Authorization", "Bearer "+r.Token)
	}
	if r.Basic != nil {
		req.SetBasicAuth(r.Basic.Username, r.Basic.Password)
	}
	if key := r.APIKey; key != nil && key.Name != "" && key.In != InQuery {
		req.Header.Set(key.Name, key.Value)
	}
	return req, nil
}

// unfilled says that one of the parts still names a variable.
func unfilled(parts ...string) *Failure {
	for _, part := range parts {
		if name := variable.FindString(part); name != "" {
			return &Failure{
				Kind:    FailureVariable,
				Title:   "Variable has no value",
				Message: name + " is not in the environment in use.",
			}
		}
	}
	return nil
}

// Address is u as it is shown: without any user name or password, which go in
// an Authorization header and are never shown in an address.
func Address(u *url.URL) string {
	shown := *u
	shown.User = nil
	return shown.String()
}

// ParseURL reads an address as it is typed, where the scheme may be left out.
func ParseURL(address string) (*url.URL, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return nil, errors.New("enter a URL")
	}
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return nil, errors.New("the URL has no host")
	}
	return u, nil
}

// EscapeQuery encodes the bytes that cannot go on the wire, such as spaces,
// and keeps everything else as the user typed it.
func EscapeQuery(query string) string {
	var b strings.Builder
	for _, c := range []byte(query) {
		if c <= ' ' || c >= 0x7f {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}
