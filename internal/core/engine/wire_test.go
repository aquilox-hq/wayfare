package engine

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
)

// sentValue is the value of the first header a hop sent with this name, in
// any case.
func sentValue(hop Hop, name string) (string, bool) {
	for _, h := range hop.Sent {
		if strings.EqualFold(h.Key, name) {
			return h.Value, true
		}
	}
	return "", false
}

func TestRecordsTheHeadersAsWritten(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Answer", "yes")
	})

	response := mustSend(t, Request{
		Method:  "POST",
		URL:     server.URL + "/things",
		Headers: []Header{{"X-Mine", "1"}},
		Body:    "hello",
		Token:   "secret",
	})

	if len(response.Hops) != 1 {
		t.Fatalf("got %d hops, want 1", len(response.Hops))
	}
	hop := response.Hops[0]
	if hop.Method != "POST" || hop.URL != server.URL+"/things" || hop.Status != 200 || hop.Line != "200 OK" || hop.Protocol != "HTTP/1.1" {
		t.Errorf("got %+v", hop)
	}
	// What the user typed, what the sign-in adds, and what net/http adds.
	want := map[string]string{
		"X-Mine":          "1",
		"Authorization":   "Bearer secret",
		"User-Agent":      userAgent,
		"Host":            strings.TrimPrefix(server.URL, "http://"),
		"Content-Length":  "5",
		"Accept-Encoding": "gzip",
	}
	for name, value := range want {
		if got, ok := sentValue(hop, name); !ok || got != value {
			t.Errorf("%s: got %q, %v; want %q", name, got, ok, value)
		}
	}
	if !strings.EqualFold(hop.Sent[0].Key, "Host") {
		t.Errorf("Host is not written first: %+v", hop.Sent)
	}
	if got, _ := sentValue(Hop{Sent: hop.Headers}, "X-Answer"); got != "yes" {
		t.Errorf("answer headers: got %+v", hop.Headers)
	}
}

func TestRecordsEachRedirectWithItsCookies(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"})
			http.Redirect(w, r, "/end", http.StatusFound)
		}
	})
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	response := mustSend(t, Request{Method: "GET", URL: server.URL + "/start", Jar: jar})

	if len(response.Hops) != 2 {
		t.Fatalf("got %d hops, want 2: %+v", len(response.Hops), response.Hops)
	}
	first, second := response.Hops[0], response.Hops[1]
	if first.URL != server.URL+"/start" || first.Status != http.StatusFound {
		t.Errorf("first: got %+v", first)
	}
	if location, _ := sentValue(Hop{Sent: first.Headers}, "Location"); location != "/end" {
		t.Errorf("first answer headers: got %+v", first.Headers)
	}
	if _, ok := sentValue(first, "Cookie"); ok {
		t.Errorf("the first request had no cookie to send: %+v", first.Sent)
	}
	if second.URL != server.URL+"/end" || second.Status != http.StatusOK {
		t.Errorf("second: got %+v", second)
	}
	if cookie, _ := sentValue(second, "Cookie"); cookie != "session=abc" {
		t.Errorf("second sent: got %+v", second.Sent)
	}
}

func TestLeavesThePasswordOutOfAHopsURL(t *testing.T) {
	server := serve(t, func(http.ResponseWriter, *http.Request) {})

	response := mustSend(t, Request{Method: "GET", URL: strings.Replace(server.URL, "://", "://me:pass@", 1) + "/x"})

	if got := response.Hops[0].URL; got != server.URL+"/x" {
		t.Errorf("got %q", got)
	}
	// The password still goes, as Basic auth, as net/http sends it.
	if _, ok := sentValue(response.Hops[0], "Authorization"); !ok {
		t.Errorf("got %+v", response.Hops[0].Sent)
	}
}

func TestRecordsTheHeadersOfHTTP2(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.EnableHTTP2 = true
	server.StartTLS()
	t.Cleanup(server.Close)

	response := mustSend(t, Request{Method: "GET", URL: server.URL + "/", Headers: []Header{{"X-Mine", "1"}}, SkipVerify: true})

	hop := response.Hops[0]
	if hop.Protocol != "HTTP/2.0" {
		t.Fatalf("got %+v", hop)
	}
	if authority, _ := sentValue(hop, ":authority"); authority != strings.TrimPrefix(server.URL, "https://") {
		t.Errorf("got %+v", hop.Sent)
	}
	if mine, _ := sentValue(hop, "x-mine"); mine != "1" {
		t.Errorf("got %+v", hop.Sent)
	}
}

func TestKeepsTheHopsOfTheLastAttempt(t *testing.T) {
	calls := 0
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})

	response := mustSend(t, Request{Method: "GET", URL: server.URL, Retries: 1})

	if response.Attempts != 2 || len(response.Hops) != 1 || response.Hops[0].Status != http.StatusOK {
		t.Errorf("got %d attempts, hops %+v", response.Attempts, response.Hops)
	}
}

func TestAFailedSendKeepsWhatItCarried(t *testing.T) {
	// A server that has gone, so the connection is refused before anything is written.
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	response, err := new(Sender).Send(context.Background(), Request{
		Method:  "GET",
		URL:     server.URL + "/things",
		Headers: []Header{{"X-Mine", "1"}},
		Token:   "secret",
	})
	if err == nil {
		t.Fatal("sent to a closed server")
	}
	if len(response.Hops) != 1 {
		t.Fatalf("got %d hops, want 1", len(response.Hops))
	}
	hop := response.Hops[0]
	if hop.Method != "GET" || hop.URL != server.URL+"/things" || hop.Status != 0 {
		t.Errorf("got %+v", hop)
	}
	for name, value := range map[string]string{"X-Mine": "1", "Authorization": "Bearer secret"} {
		if got, ok := sentValue(hop, name); !ok || got != value {
			t.Errorf("%s: got %q, %v; want %q", name, got, ok, value)
		}
	}
}
