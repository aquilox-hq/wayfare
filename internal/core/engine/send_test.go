package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"wayfare/internal/core/bodytools"
)

func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func mustSend(t *testing.T, r Request) Response {
	t.Helper()
	response, err := new(Sender).Send(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func phases(timing []Timing) []Phase {
	var names []Phase
	for _, t := range timing {
		names = append(names, t.Phase)
	}
	return names
}

func TestSendsWhatWasAsked(t *testing.T) {
	var got *http.Request
	var body []byte
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		body, _ = io.ReadAll(r.Body)
		w.Header().Add("X-Two", "a")
		w.Header().Add("X-Two", "b")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "made")
	})

	response := mustSend(t, Request{
		Method: "POST",
		URL:    server.URL + "/things?name=a b&tag=x%20y",
		Headers: []Header{
			{"Content-Type", "text/plain"},
			{"Host", "example.test"},
			{"", "ignored"},
		},
		Body:  "hello {{kept}}",
		Token: "secret",
	})

	if got.Method != "POST" || got.URL.Path != "/things" || string(body) != "hello {{kept}}" {
		t.Errorf("sent %s %s %q", got.Method, got.URL.Path, body)
	}
	if want := "name=a%20b&tag=x%20y"; got.URL.RawQuery != want {
		t.Errorf("query %q, want %q", got.URL.RawQuery, want)
	}
	for key, want := range map[string]string{"Content-Type": "text/plain", "Authorization": "Bearer secret", "User-Agent": userAgent} {
		if got.Header.Get(key) != want {
			t.Errorf("%s: %q, want %q", key, got.Header.Get(key), want)
		}
	}
	if got.Host != "example.test" {
		t.Errorf("host %q", got.Host)
	}

	// who answered is the address, whatever the Host header asked for
	if want := strings.TrimPrefix(server.URL, "http://"); response.Host != want {
		t.Errorf("answered by %q, want %q", response.Host, want)
	}
	if want := server.URL + "/things?name=a%20b&tag=x%20y"; response.URL != want {
		t.Errorf("answered at %q, want %q", response.URL, want)
	}
	if response.Line != "201 Created" || response.Body != "made" || response.Size != 4 || response.Shown != response.Size {
		t.Errorf("response %+v", response)
	}
	if !slices.Contains(response.Headers, Header{"X-Two", "a"}) || !slices.Contains(response.Headers, Header{"X-Two", "b"}) {
		t.Errorf("headers %v", response.Headers)
	}
}

func TestEncodesForms(t *testing.T) {
	var got *http.Request
	var body []byte
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
			}
			return
		}
		body, _ = io.ReadAll(r.Body)
	})

	mustSend(t, Request{Method: "POST", URL: server.URL, Encoding: EncodingURL, Fields: []Field{{Key: "z", Value: "a b&c"}, {Key: "a", Value: "1"}}})
	if string(body) != "z=a+b%26c&a=1" || got.Header.Get("Content-Type") != formType {
		t.Errorf("sent %q as %q", body, got.Header.Get("Content-Type"))
	}

	path := filepath.Join(t.TempDir(), "note.json")
	if err := os.WriteFile(path, []byte(`{"n":1}`), 0o600); err != nil {
		t.Fatal(err)
	}

	mustSend(t, Request{
		Method:   "POST",
		URL:      server.URL,
		Headers:  []Header{{"Content-Type", "multipart/form-data"}}, // has no boundary
		Encoding: EncodingMultipart,
		Fields:   []Field{{Key: "title", Value: "hello"}, {Key: "doc", Value: path, IsFile: true}},
	})
	files := got.MultipartForm.File["doc"]
	if got.FormValue("title") != "hello" || len(files) != 1 || files[0].Filename != "note.json" || files[0].Size != 7 {
		t.Errorf("form %+v", got.MultipartForm)
	}

	mustSend(t, Request{Method: "PUT", URL: server.URL, Encoding: EncodingFile, File: path})
	if string(body) != `{"n":1}` || got.Header.Get("Content-Type") != "application/json" || got.ContentLength != 7 {
		t.Errorf("sent %q as %q", body, got.Header.Get("Content-Type"))
	}

	for _, r := range []Request{
		{URL: server.URL, Encoding: EncodingFile},
		{URL: server.URL, Encoding: EncodingFile, File: path + ".gone"},
		{URL: server.URL, Encoding: EncodingMultipart, Fields: []Field{{Key: "doc", Value: path + ".gone", IsFile: true}}},
	} {
		if _, err := new(Sender).Send(context.Background(), r); err == nil {
			t.Errorf("sent %+v", r)
		}
	}
}

func TestRefusesAFileLargerThanTheLimit(t *testing.T) {
	var asked bool
	server := serve(t, func(http.ResponseWriter, *http.Request) { asked = true })
	path := filepath.Join(t.TempDir(), "big.bin")
	// a sparse file: as large as the limit says, without writing it out
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, MaxUpload+1); err != nil {
		t.Fatal(err)
	}

	for _, r := range []Request{
		{URL: server.URL, Encoding: EncodingFile, File: path},
		{URL: server.URL, Encoding: EncodingMultipart, Fields: []Field{{Key: "doc", Value: path, IsFile: true}}},
	} {
		_, err := new(Sender).Send(context.Background(), r)
		if err == nil || !strings.Contains(err.Error(), "larger than 100 MB") {
			t.Errorf("%s: got %v", r.Encoding, err)
		}
	}
	if asked {
		t.Error("the server was asked")
	}
}

func TestErrorStatusIsAResponse(t *testing.T) {
	server := serve(t, http.NotFound)
	// no scheme: http is assumed
	response := mustSend(t, Request{URL: strings.TrimPrefix(server.URL, "http://")})
	if response.Status != http.StatusNotFound {
		t.Errorf("status %d", response.Status)
	}
}

func TestTimesThePhasesOfTheLastRequest(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/new", http.StatusFound)
		}
	}))
	t.Cleanup(server.Close)
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true

	response, err := send(context.Background(), Request{URL: server.URL + "/old"}, transport)
	if err != nil {
		t.Fatal(err)
	}

	// no DNS: the server is an IP address
	want := []Phase{PhaseTCP, PhaseTLS, PhaseWaiting, PhaseDownload}
	if got := phases(response.Timing); !slices.Equal(got, want) {
		t.Fatalf("phases %v, want %v", got, want)
	}
	last := 0.0
	for _, timing := range response.Timing {
		if timing.Start < last || timing.End < timing.Start || timing.End > response.Duration {
			t.Errorf("out of order: %+v in %v ms", response.Timing, response.Duration)
		}
		last = timing.End
	}
}

func TestCanLeaveARedirectAlone(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/new", http.StatusFound)
	})
	response := mustSend(t, Request{URL: server.URL, NoRedirects: true})
	if response.Status != http.StatusFound {
		t.Errorf("status %d", response.Status)
	}
}

func TestRetriesATemporaryFailure(t *testing.T) {
	var bodies []string
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		if len(bodies) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	response := mustSend(t, Request{Method: "POST", URL: server.URL, Body: "hello", Retries: 3})
	if response.Status != http.StatusOK || response.Attempts != 2 {
		t.Errorf("status %d after %d attempts", response.Status, response.Attempts)
	}
	if !slices.Equal(bodies, []string{"hello", "hello"}) {
		t.Errorf("bodies %q", bodies)
	}
}

func TestGivesUpAfterTheRetries(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close() // nothing listens now

	_, err := new(Sender).Send(context.Background(), Request{URL: server.URL, Retries: 1})
	var failure *Failure
	if err == nil || !errors.As(err, &failure) || failure.Attempts != 2 {
		t.Errorf("error %v", err)
	}
}

func TestKeepsOnlyTheStartOfALargeBody(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(make([]byte, PreviewBytes+10))
	})
	response := mustSend(t, Request{URL: server.URL})
	if len(response.Body) != PreviewBytes || response.Shown != PreviewBytes || response.Size != PreviewBytes+10 {
		t.Errorf("kept %d of %d, shown %d", len(response.Body), response.Size, response.Shown)
	}
}

func TestSaysWhetherABodyIsData(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/data" {
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte{0x50, 0x4b, 0x03, 0x04, 0x00, 0xff})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"a":1}`))
	})
	if response := mustSend(t, Request{URL: server.URL + "/data"}); response.Kind != bodytools.KindBinary {
		t.Error("data was taken for text")
	}
	if response := mustSend(t, Request{URL: server.URL + "/json"}); response.Kind != bodytools.KindText {
		t.Error("JSON was taken for data")
	}
}

func TestRefusesWhatCannotBeSent(t *testing.T) {
	for want, r := range map[string]Request{
		"enter a URL":                      {URL: "  "},
		"{{baseUrl}} is not in":            {URL: "{{baseUrl}}/v1"},
		"{{token}} is not in":              {URL: "localhost", Headers: []Header{{"Authorization", "Bearer {{token}}"}}},
		`unsupported scheme "ftp"`:         {URL: "ftp://example.test"},
		"the URL has no host":              {URL: "http:///path"},
		"invalid request: net/http: inval": {URL: "localhost", Method: "NOT OK"},
	} {
		_, err := new(Sender).Send(context.Background(), r)
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%q: got %v, want %s", r.URL, err, want)
		}
	}
}

func TestSendsHeadAndOptions(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Method", r.Method)
		// the answer to a HEAD gives the length of a body that it does not send
		w.Header().Set("Content-Length", "5")
		_, _ = io.WriteString(w, "hello")
	})
	for method, body := range map[string]string{"HEAD": "", "OPTIONS": "hello"} {
		got := mustSend(t, Request{Method: method, URL: server.URL})
		if got.Status != http.StatusOK || got.Body != body || !slices.Contains(got.Headers, Header{"X-Method", method}) {
			t.Errorf("%s: %d %q %v", method, got.Status, got.Body, got.Headers)
		}
	}
}

func TestSaysWhenTheConnectionIsCutShort(t *testing.T) {
	for name, sent := range map[string]string{
		"before the response": "",
		"within the body":     "HTTP/1.1 200 OK\r\nContent-Length: 10\r\n\r\nhalf",
	} {
		server := serve(t, func(w http.ResponseWriter, r *http.Request) {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_, _ = io.WriteString(conn, sent)
			conn.Close()
		})
		_, err := new(Sender).Send(context.Background(), Request{URL: server.URL})
		if err == nil || !strings.HasPrefix(err.Error(), "The connection closed") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestStopsWhenCancelledOrOutOfTime(t *testing.T) {
	release := make(chan struct{})
	server := serve(t, func(w http.ResponseWriter, r *http.Request) { <-release })
	t.Cleanup(func() { close(release) }) // runs before the server closes

	cancelled, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	if _, err := new(Sender).Send(cancelled, Request{URL: server.URL}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancel: %v", err)
	}

	late, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	_, err := new(Sender).Send(late, Request{URL: server.URL})
	if !errors.Is(err, context.DeadlineExceeded) || !strings.HasPrefix(err.Error(), "No complete response") {
		t.Errorf("timeout: %v", err)
	}
}

func TestReusesAConnectionOnlyWhenAsked(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.RemoteAddr) })
	sender := new(Sender)
	send := func(reuse bool) Response {
		t.Helper()
		response, err := sender.Send(context.Background(), Request{URL: server.URL, Reuse: reuse})
		if err != nil {
			t.Fatal(err)
		}
		return response
	}

	first, second := send(true), send(true)
	if first.Reused || !second.Reused || first.Body != second.Body {
		t.Errorf("reused %v then %v, from %s and %s", first.Reused, second.Reused, first.Body, second.Body)
	}
	if want := []Phase{PhaseWaiting, PhaseDownload}; !slices.Equal(phases(second.Timing), want) {
		t.Errorf("phases %v, want %v", phases(second.Timing), want)
	}
	if fresh := send(false); fresh.Reused || fresh.Body == first.Body || !slices.Contains(phases(fresh.Timing), PhaseTCP) {
		t.Errorf("not a new connection: %+v", fresh)
	}
}

// keeper keeps bodies in memory, and says what it was given and let go of.
type keeper struct {
	kept     map[string][]byte
	released []string
	fail     error
}

func (k *keeper) Keep(r io.Reader, contentType string) (string, error) {
	if k.fail != nil {
		return "", k.fail
	}
	body, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	if k.kept == nil {
		k.kept = map[string][]byte{}
	}
	id := fmt.Sprintf("%d:%s", len(k.kept), contentType)
	k.kept[id] = body
	return id, nil
}

func (k *keeper) Release(id string) {
	k.released = append(k.released, id)
}

func TestKeepsTheWholeBody(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(make([]byte, PreviewBytes+10))
	})
	k := &keeper{}
	response := mustSend(t, Request{URL: server.URL, Keep: k})
	if len(k.kept[response.BodyID]) != PreviewBytes+10 || response.BodyID != "0:image/png" {
		t.Errorf("kept %d bytes as %q", len(k.kept[response.BodyID]), response.BodyID)
	}
	if len(response.Body) != PreviewBytes || response.Size != PreviewBytes+10 || response.Stopped {
		t.Errorf("shown %d of %d, stopped %v", len(response.Body), response.Size, response.Stopped)
	}
}

func TestReleasesTheBodyOfAnAttemptThatIsTriedAgain(t *testing.T) {
	tries := 0
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		tries++
		if tries == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_, _ = fmt.Fprintf(w, "try %d", tries)
	})
	k := &keeper{}
	response := mustSend(t, Request{URL: server.URL, Retries: 1, Keep: k})
	if string(k.kept[response.BodyID]) != "try 2" || !slices.Equal(k.released, []string{"0:text/plain; charset=utf-8"}) {
		t.Errorf("returned %q, released %v", k.kept[response.BodyID], k.released)
	}
}

func TestFailsWhenTheBodyCannotBeKept(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("x"))
	})
	_, err := new(Sender).Send(context.Background(), Request{URL: server.URL, Keep: &keeper{fail: errors.New("disk full")}})
	if err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Errorf("error %v", err)
	}
}

func TestStopsAtTheMostThatIsKept(t *testing.T) {
	if testing.Short() {
		t.Skip("sends 200 MB")
	}
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		chunk := make([]byte, 1<<20)
		for range MaxStored>>20 + 1 {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	})
	response := mustSend(t, Request{URL: server.URL})
	if !response.Stopped || response.Size != MaxStored {
		t.Errorf("stopped %v at %d", response.Stopped, response.Size)
	}
}

func TestKeepsTheLastByteOfABodyThatIsNotUTF8(t *testing.T) {
	// "café" in Latin-1 ends in a byte that would start a longer character in UTF-8
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=latin1")
		_, _ = w.Write([]byte("caf\xe9"))
	})
	response := mustSend(t, Request{URL: server.URL})
	if response.Body != "caf\xe9" || response.Shown != response.Size {
		t.Errorf("shown %q, %d of %d", response.Body, response.Shown, response.Size)
	}
}
