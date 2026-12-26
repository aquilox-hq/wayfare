package fetch

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientGivesUpOnlyOnASilentServer(t *testing.T) {
	const silence = 300 * time.Millisecond
	for name, c := range map[string]struct {
		send   string
		hangs  bool
		silent bool
	}{
		"no answer":        {"", true, true},
		"stops in between": {"the", true, true},
		"slow but steady":  {"the program", false, false}, // Longer than the silence in all.
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, letter := range []byte(c.send) {
				_, _ = w.Write([]byte{letter})
				_ = http.NewResponseController(w).Flush()
				time.Sleep(silence / 6)
			}
			if c.hangs {
				<-r.Context().Done()
			}
		}))
		var data []byte
		res, err := Client(silence).Get(server.URL)
		if err == nil {
			data, err = io.ReadAll(res.Body)
			res.Body.Close()
		}
		server.Close()
		if errors.Is(err, ErrSilent) != c.silent || (!c.silent && (err != nil || string(data) != c.send)) {
			t.Errorf("%s: got %q, %v", name, data, err)
		}
	}
}

func TestGetTakesNoMoreThanItsLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("12345"))
	}))
	defer server.Close()
	if data, err := Get(t.Context(), server.URL, 5); err != nil || string(data) != "12345" {
		t.Errorf("got %q, %v", data, err)
	}
	if data, err := Get(t.Context(), server.URL, 4); !errors.Is(err, ErrTooLarge) || data != nil {
		t.Errorf("got %q, %v", data, err)
	}
}

func TestGetLeavesTheAddressOutOfItsError(t *testing.T) {
	server := httptest.NewServer(nil)
	address := server.URL
	server.Close()
	if _, err := Get(t.Context(), address+"/index.json", 5); err == nil || strings.Contains(err.Error(), "index.json") {
		t.Errorf("got %v", err)
	}
}
