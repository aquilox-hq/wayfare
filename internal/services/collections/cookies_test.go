package collections

import (
	"net/http"
	"net/url"
	"path/filepath"
	"testing"

	"wayfare/internal/core/cookies"
	"wayfare/internal/store/typedsecrets"
)

func TestCookiesFollowTheirCollection(t *testing.T) {
	jars := &cookies.Jars{}
	s := New(filepath.Join(t.TempDir(), "collections"), typedsecrets.Store{}, noMarks(t), jars, nil, nil, nil)
	u := &url.URL{Scheme: "http", Host: "example.test"}
	count := func(collection string) int {
		t.Helper()
		jar, err := jars.Of(collection)
		if err != nil {
			t.Fatal(err)
		}
		return len(jar.Cookies(u))
	}

	first, err := s.CreateCollection("First")
	if err != nil {
		t.Fatal(err)
	}
	jar, err := jars.Of(first)
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "abc"}})
	if count("Other") != 0 {
		t.Error("another collection sees the cookie")
	}

	second, err := s.RenameCollection(first, "Second")
	if err != nil {
		t.Fatal(err)
	}
	if count(second) != 1 || count(first) != 0 {
		t.Error("the cookie did not move with the collection")
	}

	if err := s.DeleteCollection(second); err != nil {
		t.Fatal(err)
	}
	if count(second) != 0 {
		t.Error("the cookie outlived its collection")
	}
}
