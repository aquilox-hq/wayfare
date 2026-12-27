package requests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wayfare/internal/core/bodytools"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
	"wayfare/internal/core/sending"
	"wayfare/internal/services/environments"
)

// reporting is a service whose console entries are collected.
func reporting() (*RequestService, *[]ConsoleEntry) {
	entries := &[]ConsoleEntry{}
	s := New(nil, environments.New("", ""), nil, func(e ConsoleEntry) { *entries = append(*entries, e) })
	return s, entries
}

func TestReportsWhatWasReallySent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello"))
	}))
	defer server.Close()
	s, entries := reporting()
	request := engine.Request{Method: "POST", URL: "{{base}}/things", Body: `{"id": "{{id}}"}`}
	scripts := sending.Scripts{
		Pre:   `pm.variables.set('base', '` + server.URL + `'); pm.variables.set('id', 7); console.log('before');`,
		Tests: `console.warn('after'); pm.test('is ok', () => {}); pm.test('is not', () => { throw new Error('no'); });`,
	}

	if _, err := s.send(context.Background(), "", "", request, scripts); err != nil {
		t.Fatal(err)
	}

	if len(*entries) != 1 {
		t.Fatalf("got %d entries", len(*entries))
	}
	e := (*entries)[0]
	if e.Method != "POST" || e.URL != server.URL+"/things" || e.Body != `{"id": "7"}` || e.BodySize != len(e.Body) {
		t.Errorf("request: got %+v", e)
	}
	if e.Response.Status != 200 || e.Response.Body != "hello" || len(e.Response.Hops) != 1 {
		t.Errorf("response: got %+v", e.Response)
	}
	if len(e.Pre) != 1 || e.Pre[0] != (script.Log{Level: script.LevelLog, Text: "before"}) {
		t.Errorf("pre: got %+v", e.Pre)
	}
	if len(e.Tests) != 1 || e.Tests[0] != (script.Log{Level: script.LevelWarn, Text: "after"}) {
		t.Errorf("tests: got %+v", e.Tests)
	}
	if len(e.Results) != 2 || !e.Results[0].Passed || e.Results[1].Passed {
		t.Errorf("results: got %+v", e.Results)
	}
	if e.At == 0 {
		t.Error("no time")
	}
}

func TestReportsASendThatFailed(t *testing.T) {
	s, entries := reporting()

	_, err := s.send(context.Background(), "", "", engine.Request{Method: "GET", URL: "http://x.test"}, sending.Scripts{Pre: `throw new Error('no')`})
	if err != nil {
		t.Fatal(err)
	}

	if len(*entries) != 1 {
		t.Fatalf("got %d entries", len(*entries))
	}
	e := (*entries)[0]
	if e.Response.Failure == nil || !strings.Contains(e.Response.Failure.Message, "no") || e.URL != "http://x.test" {
		t.Errorf("got %+v", e)
	}
}

func TestReportsNothingWhenCancelled(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer server.Close()
	defer close(release) // runs before the server closes
	s := New(nil, environments.New("", ""), nil, func(ConsoleEntry) { t.Error("reported a cancelled send") })

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	if _, err := s.send(ctx, "", "", engine.Request{URL: server.URL}, sending.Scripts{}); err != nil {
		t.Error(err)
	}
}

func TestDescribesTheBodySent(t *testing.T) {
	fields := []engine.Field{{Key: "name", Value: "a b"}, {Key: "photo", Value: "/home/me/cat.png", IsFile: true}}
	tests := []struct {
		name    string
		request engine.Request
		want    string
	}{
		{"raw", engine.Request{Body: "text"}, "text"},
		{"form", engine.Request{Encoding: engine.EncodingURL, Fields: fields[:1]}, "name=a+b"},
		{"multipart", engine.Request{Encoding: engine.EncodingMultipart, Fields: fields}, "name: a b\nphoto: file cat.png"},
		{"file", engine.Request{Encoding: engine.EncodingFile, File: "/home/me/data.bin"}, "File data.bin"},
		{"no file", engine.Request{Encoding: engine.EncodingFile}, ""},
	}
	for _, tt := range tests {
		if got := sentBody(tt.request); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestKeepsOnlyTheStartOfABody(t *testing.T) {
	// A two-byte character sits across the limit, so it is left out whole.
	long := strings.Repeat("a", MaxConsoleBody-1) + "é" + "more"
	response := engine.Response{Kind: bodytools.KindText, Body: long, Size: int64(len(long)), Shown: int64(len(long)), BodyID: "kept"}

	e := consoleEntry(time.Now(), engine.Request{Body: long}, sending.Sent{Response: response})

	if e.Body != strings.Repeat("a", MaxConsoleBody-1) || e.BodySize != len(long) {
		t.Errorf("request body: %d bytes of %d", len(e.Body), e.BodySize)
	}
	if e.Response.Body != e.Body || e.Response.Shown != int64(len(e.Body)) || e.Response.Size != int64(len(long)) {
		t.Errorf("response body: shown %d of %d", e.Response.Shown, e.Response.Size)
	}
	if e.Response.BodyID != "" {
		t.Error("the entry names a body that will be released")
	}
}

func TestLeavesOutABodyThatIsNotText(t *testing.T) {
	response := engine.Response{Kind: bodytools.KindImage, Body: "\x89PNG", Size: 4}

	e := consoleEntry(time.Now(), engine.Request{}, sending.Sent{Response: response})

	if e.Response.Body != "" || e.Response.Size != 4 {
		t.Errorf("got %+v", e.Response)
	}
}

func TestLeavesThePasswordOutOfTheURL(t *testing.T) {
	e := consoleEntry(time.Now(), engine.Request{URL: "https://me:secret@api.test/x"}, sending.Sent{})

	if e.URL != "https://api.test/x" {
		t.Errorf("got %q", e.URL)
	}
}
