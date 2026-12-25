package requests

import (
	"net/url"

	"wayfare/internal/core/cookies"
	"wayfare/internal/core/engine"
)

// StoredCookie is a cookie that is kept. The jar tells nothing more about it.
type StoredCookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// StoredCookies are the cookies that would be sent to an address.
type StoredCookies struct {
	Site    string         `json:"site"` // Site is their domain, or empty if there are none.
	Cookies []StoredCookie `json:"cookies"`
}

// applying is cookies.Jars.Applying for an address that may hold variables.
func (s *RequestService) applying(collection, environmentID, address string) (*cookies.SiteJar, *url.URL, error) {
	values, err := s.values(environmentID)
	if err != nil {
		return nil, nil, err
	}
	jar, u := s.client.Jars.Applying(collection, engine.FillText(address, values))
	return jar, u, nil
}

// Cookies says what a collection's jar would send to an address.
func (s *RequestService) Cookies(collection, environmentID, address string) (StoredCookies, error) {
	stored := StoredCookies{Cookies: []StoredCookie{}}
	jar, u, err := s.applying(collection, environmentID, address)
	if jar != nil {
		stored.Site = cookies.SiteOf(u)
		for _, c := range jar.Cookies(u) {
			stored.Cookies = append(stored.Cookies, StoredCookie{c.Name, c.Value})
		}
	}
	return stored, err
}

// RemoveCookie forgets the cookies of one name that would be sent to an address.
func (s *RequestService) RemoveCookie(collection, environmentID, address, name string) error {
	jar, u, err := s.applying(collection, environmentID, address)
	if jar != nil {
		return jar.Remove(u, name)
	}
	return err
}

// ClearCookies forgets a collection's cookies for the domain of an address.
func (s *RequestService) ClearCookies(collection, environmentID, address string) error {
	jar, u, err := s.applying(collection, environmentID, address)
	if jar != nil {
		jar.Forget(cookies.SiteOf(u))
	}
	return err
}
