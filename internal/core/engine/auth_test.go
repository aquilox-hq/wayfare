package engine

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// signIn says how a request that arrived was signed in.
func signIn(t *testing.T) string {
	return serve(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%q %q %q %q", r.Header.Get("Authorization"), r.Header.Get("X-Api-Key"), r.URL.RawQuery, r.Referer())
	}).URL
}

func TestSignsInTheWayAsked(t *testing.T) {
	server := signIn(t)
	for name, test := range map[string]struct {
		request Request
		want    string
	}{
		"basic": {
			Request{Basic: &BasicAuth{"amit", "s3cret"}},
			`"Basic YW1pdDpzM2NyZXQ=" "" "" ""`,
		},
		"basic over a header": {
			Request{Basic: &BasicAuth{"a", "b"}, Headers: []Header{{"Authorization", "typed"}}},
			`"Basic YTpi" "" "" ""`,
		},
		"key in a header": {
			Request{APIKey: &APIKey{"X-Api-Key", "k1", InHeader}, Headers: []Header{{"x-api-key", "typed"}}},
			`"" "k1" "" ""`,
		},
		"key in the query": {
			Request{URL: "?a=1&key=typed", APIKey: &APIKey{"key", "a b&c", InQuery}},
			`"" "" "a=1&key=a+b%26c" ""`,
		},
		"key with no name": {
			Request{APIKey: &APIKey{"", "k1", InHeader}},
			`"" "" "" ""`,
		},
	} {
		r := test.request
		r.Method, r.URL = "GET", server+"/"+r.URL
		if got := mustSend(t, r).Body; got != test.want {
			t.Errorf("%s: got %s, want %s", name, got, test.want)
		}
	}
}

func TestKeepsAKeyFromAnotherDomain(t *testing.T) {
	end := signIn(t)
	// The same machine under another name is another domain.
	elsewhere := strings.Replace(end, "127.0.0.1", "localhost", 1)
	redirect := func(to string) string {
		return serve(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, to, http.StatusFound)
		}).URL
	}
	for _, key := range []APIKey{{"X-Api-Key", "s3cret", InHeader}, {"key", "s3cret", InQuery}} {
		send := func(to string) string {
			return mustSend(t, Request{Method: "GET", URL: redirect(to), APIKey: &key}).Body
		}
		if got := send(elsewhere); strings.Contains(got, "s3cret") {
			t.Errorf("%s reached another domain: %s", key.In, got)
		}
		if got := send(end); key.In == InHeader && !strings.Contains(got, "s3cret") {
			t.Errorf("%s did not follow on the same domain: %s", key.In, got)
		}
	}
}

func TestFillsSignInAndLeavesTheOriginal(t *testing.T) {
	given := Request{Basic: &BasicAuth{"{{user}}", "{{password}}"}, APIKey: &APIKey{"{{name}}", "{{value}}", InQuery}}
	filled := Fill(given, map[string]string{"user": "u", "password": "p", "name": "n", "value": "v"})
	if *filled.Basic != (BasicAuth{"u", "p"}) || *filled.APIKey != (APIKey{"n", "v", InQuery}) {
		t.Errorf("got %+v %+v", *filled.Basic, *filled.APIKey)
	}
	if given.Basic.Username != "{{user}}" || given.APIKey.Value != "{{value}}" {
		t.Errorf("the original was changed: %+v %+v", *given.Basic, *given.APIKey)
	}
}
