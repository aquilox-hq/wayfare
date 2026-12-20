package engine

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// tokens is a token address that gives token-1, token-2 and so on, to the
// client amit with the secret s3:cret. It counts what it gave.
func tokens(t *testing.T, expiresIn int) (string, *atomic.Int32) {
	given := &atomic.Int32{}
	return serve(t, func(w http.ResponseWriter, r *http.Request) {
		id, secret, inHeader := r.BasicAuth()
		if !inHeader {
			id, secret = r.PostFormValue("client_id"), r.PostFormValue("client_secret")
		} else {
			secret = strings.ReplaceAll(secret, "%3A", ":")
		}
		if id != "amit" || secret != "s3:cret" || r.PostFormValue("grant_type") != "client_credentials" {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"error":"invalid_client","error_description":"Unknown client."}`)
			return
		}
		fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"Bearer","expires_in":%d}`, given.Add(1), expiresIn)
	}).URL, given
}

// echo answers with the Authorization header it was sent, with 401 on /no.
func echo(t *testing.T) string {
	return serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/no" {
			w.WriteHeader(http.StatusUnauthorized)
		}
		fmt.Fprint(w, r.Header.Get("Authorization"))
	}).URL
}

func TestSendsAKeptTokenWhileItLasts(t *testing.T) {
	address, given := tokens(t, 3600)
	server := echo(t)
	for _, place := range []ClientPlace{ClientInHeader, ClientInBody} {
		given.Store(0)
		var sender Sender
		send := func(path string) string {
			res, err := sender.Send(context.Background(), Request{Method: "GET", URL: server + path,
				OAuth2: &OAuth2{TokenURL: address, ClientID: "amit", ClientSecret: "s3:cret", In: place}})
			if err != nil {
				t.Fatal(err)
			}
			return res.Body
		}
		if got := send("/") + ", " + send("/no") + ", " + send("/"); got != "Bearer token-1, Bearer token-1, Bearer token-2" {
			t.Errorf("%s: got %s", place, got)
		}
	}
}

func TestDoesNotKeepAShortToken(t *testing.T) {
	address, given := tokens(t, 0)
	var sender Sender
	r := Request{Method: "GET", URL: echo(t), OAuth2: &OAuth2{TokenURL: address, ClientID: "amit", ClientSecret: "s3:cret"}}
	for range 2 {
		if _, err := sender.Send(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
	if given.Load() != 2 {
		t.Errorf("got %d tokens", given.Load())
	}
}

func TestSaysWhyThereIsNoToken(t *testing.T) {
	address, _ := tokens(t, 3600)
	elsewhere := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, address, http.StatusTemporaryRedirect)
	}).URL
	page := serve(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "<html>") }).URL
	for name, test := range map[string]struct {
		client OAuth2
		kind   FailureKind
		says   string
	}{
		"a wrong secret":   {OAuth2{TokenURL: address, ClientID: "amit"}, FailureToken, "invalid_client Unknown client."},
		"a redirect":       {OAuth2{TokenURL: elsewhere, ClientID: "amit", ClientSecret: "s3:cret"}, FailureToken, "307"},
		"not a token":      {OAuth2{TokenURL: page}, FailureToken, "no access token"},
		"no address":       {OAuth2{}, FailureToken, "cannot be used"},
		"an unfilled name": {OAuth2{TokenURL: address, ClientSecret: "{{secret}}"}, FailureVariable, "{{secret}}"},
	} {
		var sender Sender
		_, err := sender.Send(context.Background(), Request{Method: "GET", URL: "http://127.0.0.1:1", OAuth2: &test.client})
		var failure *Failure
		if !errors.As(err, &failure) || failure.Kind != test.kind || !strings.Contains(failure.Message, test.says) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
