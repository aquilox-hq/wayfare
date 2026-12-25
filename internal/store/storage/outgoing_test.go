package storage

import (
	"encoding/json"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
)

// The cases are shared with the frontend (request/outgoing.test.ts), which must
// give the same, so that the app and Go send a request alike.
func TestWhatASavedRequestSends(t *testing.T) {
	data, err := os.ReadFile("testdata/outgoing.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name    string
		Path    string
		Request Request
		SignIns map[string]SignIn
		Sends   engine.Request
		Missing string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("there are no cases")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			signIn := Library{SignIns: c.SignIns}.SignInFor(c.Request, path.Dir(c.Path))
			if got := Outgoing(c.Request, signIn); !reflect.DeepEqual(got, c.Sends) {
				t.Errorf("sends %s\nnot %s", asJSON(t, got), asJSON(t, c.Sends))
			}
			// the frontend adds what to do about it, after a colon
			want, _, _ := strings.Cut(c.Missing, ":")
			if got := MissingSecret(signIn); got != want {
				t.Errorf("missing %q, not %q", got, want)
			}
		})
	}
}

func asJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestOutgoingLeavesTheRequestAlone(t *testing.T) {
	r := Request{Auth: AuthAPIKey, APIKey: engine.APIKey{Name: "X-Key", Value: "k"}}
	Outgoing(r, r.SignIn()).APIKey.Value = "changed"
	if r.APIKey.Value != "k" || r.APIKey.In != "" {
		t.Errorf("the request became %+v", r.APIKey)
	}
}
