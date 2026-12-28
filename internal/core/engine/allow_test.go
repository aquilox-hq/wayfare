package engine

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// only allows the server at an address.
func only(address string) func(*url.URL) error {
	return func(u *url.URL) error {
		if u.Scheme+"://"+u.Host == address {
			return nil
		}
		return errors.New("not allowed: " + u.Host)
	}
}

func refused(t *testing.T, err error) {
	t.Helper()
	var failure *Failure
	if !errors.As(err, &failure) || failure.Kind != FailureRefused || failure.Attempts > 1 {
		t.Errorf("got %+v, want a refusal that is not tried again", err)
	}
}

func TestSendsOnlyToAnAllowedServer(t *testing.T) {
	reached := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached++ }))
	defer other.Close()
	allowed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/away" {
			http.Redirect(w, r, other.URL, http.StatusFound)
		}
	}))
	defer allowed.Close()
	s := new(Sender)
	send := func(r Request) error {
		r.Allow, r.Retries = only(allowed.URL), 2
		_, err := s.Send(context.Background(), r)
		return err
	}

	if err := send(Request{URL: allowed.URL}); err != nil {
		t.Error(err)
	}
	refused(t, send(Request{URL: other.URL}))
	refused(t, send(Request{URL: allowed.URL + "/away"}))
	refused(t, send(Request{URL: allowed.URL, OAuth2: &OAuth2{TokenURL: other.URL}}))
	if reached != 0 {
		t.Errorf("the other server was reached %d times", reached)
	}
}
