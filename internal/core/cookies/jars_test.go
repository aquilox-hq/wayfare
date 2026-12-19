package cookies

import (
	"net/http"
	"net/url"
	"testing"
)

func TestNoCookieForAWholeSuffix(t *testing.T) {
	jar, err := new(Jars).Of("First")
	if err != nil {
		t.Fatal(err)
	}
	at := func(host string) *url.URL { return &url.URL{Scheme: "http", Host: host} }
	jar.SetCookies(at("api.example.co.uk"), []*http.Cookie{
		{Name: "wide", Value: "1", Domain: "co.uk"},
		{Name: "site", Value: "2", Domain: "example.co.uk"},
	})
	if got := jar.Cookies(at("other.co.uk")); len(got) != 0 {
		t.Errorf("another site is sent %v", got)
	}
	if got := jar.Cookies(at("www.example.co.uk")); len(got) != 1 || got[0].Name != "site" {
		t.Errorf("the same site is sent %v", got)
	}
}
