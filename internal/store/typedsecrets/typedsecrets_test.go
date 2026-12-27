package typedsecrets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/storage"
)

const at = "Shop/list.yaml"

func newStore(t *testing.T) Store {
	t.Helper()
	dir := t.TempDir()
	return Store{File: filepath.Join(dir, "request-secrets.json"), Key: secrets.Key{File: filepath.Join(dir, "secrets.key")}}
}

func bearer(url, token string) storage.Request {
	return storage.Request{URL: url, Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: token}}
}

func keep(t *testing.T, s Store, path string, r storage.Request) {
	t.Helper()
	if err := s.Keep(path, r); err != nil {
		t.Fatal(err)
	}
}

// filled is a request as the app reads it: from its file, with its secret put back.
func filled(t *testing.T, s Store, path string, r storage.Request) storage.Saved {
	t.Helper()
	all := []storage.Saved{{Path: path, Request: storage.WithoutSecrets(r)}}
	if err := s.Fill(all); err != nil {
		t.Fatal(err)
	}
	return all[0]
}

func TestKeepsTheSecretOfEachWayToSignIn(t *testing.T) {
	for _, r := range []storage.Request{
		bearer("https://api.test/a", "hidden"),
		{Auth: storage.AuthBasic, Basic: engine.BasicAuth{Username: "me", Password: "hidden"}},
		{Auth: storage.AuthAPIKey, APIKey: engine.APIKey{Name: "X-Key", Value: "hidden"}},
		{Auth: storage.AuthOAuth2, OAuth2: engine.OAuth2{TokenURL: "https://auth.test", ClientSecret: "hidden"}},
	} {
		s := newStore(t)
		keep(t, s, at, r)
		if data, err := os.ReadFile(s.File); err != nil || strings.Contains(string(data), "hidden") {
			t.Errorf("%s: the file holds %s, %v", r.Auth, data, err)
		}
		if got := filled(t, s, at, r).Request; got.TypedSecret() != "hidden" {
			t.Errorf("%s: got %+v", r.Auth, got)
		}
		if got := filled(t, s, "Shop/other.yaml", r).Request; got.TypedSecret() != "" {
			t.Errorf("%s: another request got it", r.Auth)
		}
	}
}

func TestGivesASecretOnlyToWhatItWasTypedFor(t *testing.T) {
	s := newStore(t)
	keep(t, s, at, bearer("https://api.test/a", "hidden"))
	if got := filled(t, s, at, bearer("https://api.test/b?page=2", "")); got.Request.Bearer.Token != "hidden" {
		t.Error("another path of the same server did not get it")
	}
	for _, changed := range []storage.Request{
		bearer("https://other.test/a", ""),
		bearer("http://api.test/a", ""),
		bearer("https://api.test@other.test/a", ""),
		bearer("{{baseUrl}}/a", ""),
		{URL: "https://api.test/a", Auth: storage.AuthBasic},
	} {
		if got := filled(t, s, at, changed); got.Request.TypedSecret() != "" || got.SecretLocked {
			t.Errorf("%s %s got it", changed.Auth, changed.URL)
		}
	}
	if got := filled(t, s, at, bearer("https://api.test/a", "{{token}}")); got.Request.Bearer.Token != "{{token}}" {
		t.Errorf("a variable became %q", got.Request.Bearer.Token)
	}

	oauth := storage.Request{URL: "https://api.test", Auth: storage.AuthOAuth2, OAuth2: engine.OAuth2{TokenURL: "https://auth.test", ClientSecret: "hidden"}}
	keep(t, s, at, oauth)
	oauth.OAuth2.TokenURL = "https://other.test"
	if got := filled(t, s, at, oauth); got.Request.TypedSecret() != "" {
		t.Error("another token URL got it")
	}
}

func TestForgetsASecretThatIsCleared(t *testing.T) {
	for _, now := range []storage.Request{bearer("https://api.test", ""), bearer("https://api.test", "{{token}}"), {URL: "https://api.test", Auth: storage.AuthNone}} {
		s := newStore(t)
		keep(t, s, at, bearer("https://api.test", "hidden"))
		keep(t, s, at, now)
		if got := filled(t, s, at, bearer("https://api.test", "")); got.Request.Bearer.Token != "" {
			t.Errorf("%+v did not clear it", now)
		}
	}
}

func TestMakesNoFileWithNothingToKeep(t *testing.T) {
	s := newStore(t)
	keep(t, s, at, bearer("https://api.test", "{{token}}"))
	if err := s.Drop("Shop"); err != nil {
		t.Error(err)
	}
	for _, name := range []string{s.File, s.Key.File} {
		if _, err := os.Stat(name); err == nil {
			t.Errorf("it made %s", name)
		}
	}
}

func TestFollowsWhatIsMovedAndDeleted(t *testing.T) {
	s := newStore(t)
	r := bearer("https://api.test", "hidden")
	has := func(path string) bool { return filled(t, s, path, r).Request.Bearer.Token != "" }
	for _, path := range []string{"Shop/a.yaml", "Shop/Sub/b.yaml", "Shop 2/c.yaml"} {
		keep(t, s, path, r)
	}
	for _, move := range [][2]string{{"Shop/a.yaml", "Shop/Sub/a.yaml"}, {"Shop/Sub", "Shop/New"}, {"Shop", "Store"}} {
		if err := s.Move(move[0], move[1]); err != nil {
			t.Fatal(err)
		}
	}
	if !has("Store/New/a.yaml") || !has("Store/New/b.yaml") || !has("Shop 2/c.yaml") || has("Shop/a.yaml") {
		t.Error("the secrets did not follow")
	}
	if err := s.Drop("Store/New"); err != nil {
		t.Fatal(err)
	}
	if has("Store/New/a.yaml") || has("Store/New/b.yaml") || !has("Shop 2/c.yaml") {
		t.Error("the wrong secrets were forgotten")
	}
}

func TestASecretThatCannotBeDecryptedIsSaidAndKept(t *testing.T) {
	s := newStore(t)
	r := bearer("https://api.test", "hidden")
	keep(t, s, at, r)
	other := s
	other.Key.File = filepath.Join(t.TempDir(), "secrets.key")
	if got := filled(t, other, at, r); !got.SecretLocked || got.Request.Bearer.Token != "" {
		t.Errorf("got %+v", got)
	}
	keep(t, other, at, bearer("https://api.test", "")) // Saved for another reason.
	if got := filled(t, s, at, r); got.Request.Bearer.Token != "hidden" {
		t.Error("it was lost")
	}
	keep(t, other, at, bearer("https://api.test", "new"))
	if got := filled(t, other, at, r); got.SecretLocked || got.Request.Bearer.Token != "new" {
		t.Errorf("got %+v", got)
	}
}

func TestADamagedFileIsNotReplaced(t *testing.T) {
	for _, text := range []string{"damaged", `{"version": 2}`} {
		s := newStore(t)
		if err := os.WriteFile(s.File, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if s.Fill(nil) == nil || s.Keep(at, bearer("https://api.test", "hidden")) == nil || s.Move("Shop", "Store") == nil || s.Drop("Shop") == nil {
			t.Error("it was not reported")
		}
		if err := s.Keep(at, bearer("https://api.test", "")); err != nil {
			t.Errorf("it stops a save with no secret: %v", err)
		}
		if got, _ := os.ReadFile(s.File); string(got) != text {
			t.Errorf("the file is now %q", got)
		}
	}
}
