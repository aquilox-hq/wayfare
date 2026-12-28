package agentrules

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSendsOnlyToListedServers(t *testing.T) {
	s := Servers{Listed: []string{LocalServer, "https://api.test", "https://shop.test", "http://box.test:8080"}, Protected: []string{"shop.test"}}
	for address, want := range map[string]Verdict{
		"https://api.test/a?b=c":       Allowed,
		"https://API.Test:443":         Allowed,
		"https://api.test.":            Allowed, // The same host.
		"http://box.test:8080":         Allowed,
		"http://localhost:3000":        Allowed,
		"http://127.0.0.1:9":           Allowed,
		"http://[::1]:9":               Allowed,
		"http://api.test":              Unlisted, // Not over HTTPS.
		"https://api.test:8443":        Unlisted,
		"https://api.test@evil.test":   Unlisted,
		"https://api.test.evil.test":   Unlisted,
		"http://2130706433":            Unlisted, // 127.0.0.1 as one number.
		"http://localhost.evil.test":   Unlisted,
		"https://shop.test/orders":     Protected,
		"http://SHOP.test.:81/orders":  Protected,
		"https://api.test@shop.test/x": Protected,
	} {
		u, err := url.Parse(address)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Judge(u); got != want {
			t.Errorf("%s: got %d, want %d", address, got, want)
		}
	}
	for _, name := range []string{"localhost:3000", "127.0.0.1", "127.0.0.2:9", "[::1]:3000", "LOCALHOST."} {
		protected, _ := url.Parse("http://" + name)
		for _, other := range []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://[::1]:3000"} {
			u, _ := url.Parse(other)
			if got := (Servers{Listed: []string{LocalServer}, Protected: []string{HostOf(protected)}}).Judge(u); got != Protected {
				t.Errorf("%s, with %s protected: got %d", other, name, got)
			}
		}
	}
	local, _ := url.Parse("http://localhost:3000")
	if got := (Servers{}).Judge(local); got != Unlisted {
		t.Errorf("localhost taken off the list: got %d", got)
	}
}

func TestTakesOutSecretsInEveryForm(t *testing.T) {
	m := NewMask([]string{`p&ss "word"`, "tok", "token-123", "token-123-long", "a/word x"})
	for _, text := range []string{
		`p&ss "word"`, "p%26ss+%22word%22", "p&ss%20%22word%22", `{"a":"p\u0026ss \"word\""}`, "Basic cCZzcyAid29yZCI=",
		"token-123", "token-123-long", `p&ss \"word\"`, "a%2fword+x", "a/word%20x", `a\/word x`,
	} {
		got := m.Text("before " + text + " after")
		if !strings.Contains(got, Hidden) || strings.Contains(got, "word") || strings.Contains(got, "123") || strings.Contains(got, "long") {
			t.Errorf("%s: got %s", text, got)
		}
	}
	if got := m.Text("a token to keep"); got != "a token to keep" {
		t.Errorf("a short secret spoils the text: %s", got)
	}
	if got := (Mask{}).Text("same"); got != "same" {
		t.Errorf("got %s", got)
	}
}

func TestStopsALoop(t *testing.T) {
	var l Limit
	start := time.Unix(0, 0)
	if err := l.Take(start, MaxPerHour-1); err != nil {
		t.Fatal(err)
	}
	if err := l.Take(start.Add(time.Minute), 2); err == nil || !strings.Contains(err.Error(), "1 are left") {
		t.Errorf("got %v", err)
	}
	if err := l.Take(start.Add(time.Minute), 1); err != nil {
		t.Error(err)
	}
	if err := l.Take(start.Add(time.Hour), 100); err != nil {
		t.Errorf("an hour later: %v", err)
	}
	if err := l.Take(start.Add(time.Hour), MaxPerHour); err == nil {
		t.Error("the limit was passed")
	}
	l.GiveBack(start.Add(time.Hour), 60)
	if got := l.Sent(start.Add(time.Hour)); got != 41 {
		t.Errorf("after 60 of 101 were given back: got %d", got)
	}
	l.Reset()
	l.GiveBack(start.Add(time.Hour), 40)
	if got := l.Sent(start.Add(time.Hour)); got != 0 {
		t.Errorf("given back after a reset: got %d", got)
	}
	if err := l.Take(start.Add(time.Hour), MaxPerHour); err != nil {
		t.Errorf("after a reset: %v", err)
	}
}
