package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
)

func TestNeverWritesATypedSecret(t *testing.T) {
	for _, auth := range []AuthType{AuthBearer, AuthBasic, AuthAPIKey, AuthOAuth2} {
		s := Store{Dir: t.TempDir()}
		if _, err := s.List(); err != nil {
			t.Fatal(err)
		}
		saved, err := s.Create(DefaultCollection, "", Request{
			Name: "r", Auth: auth,
			Bearer: Bearer{"s3cret"},
			Basic:  engine.BasicAuth{Username: "amit", Password: "s3cret"},
			APIKey: engine.APIKey{Name: "X-Api-Key", Value: "s3cret", In: engine.InHeader},
			OAuth2: engine.OAuth2{TokenURL: "a.test/token", ClientID: "amit", ClientSecret: "s3cret"},
		})
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(s.Dir, saved.Path))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "s3cret") {
			t.Errorf("%s wrote the secret:\n%s", auth, data)
		}
	}
}

func TestKeepsSignInThatNamesVariables(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if _, err := s.List(); err != nil {
		t.Fatal(err)
	}
	basic := engine.BasicAuth{Username: "amit", Password: "{{password}}"}
	saved, err := s.Create(DefaultCollection, "", Request{Name: "r", Auth: AuthBasic, Basic: basic, Bearer: Bearer{"{{token}}"}})
	if err != nil {
		t.Fatal(err)
	}
	all, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	// The block of a way to sign in that is not chosen is not written.
	if got := all.Requests[0].Request; got.Basic != basic || got.Bearer != (Bearer{}) {
		t.Errorf("%s: got %+v", saved.Path, got)
	}
}
