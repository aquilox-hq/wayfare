// Package cookies keeps the cookies that responses set, in a jar for each
// collection, in memory only. It knows nothing about the app.
package cookies

import (
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"

	"golang.org/x/net/publicsuffix"

	"wayfare/internal/core/engine"
)

// SiteOf is the domain that cookies are grouped under: example.co.uk for
// api.example.co.uk, and the host itself for localhost or an IP address.
func SiteOf(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	if net.ParseIP(host) == nil {
		if site, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
			return site
		}
	}
	return host
}

// SiteJar is a cookie jar that can also forget one site's cookies. A
// cookiejar.Jar cannot list what it holds, so SiteJar notes what was set.
type SiteJar struct {
	*cookiejar.Jar
	mu  sync.Mutex
	set map[string]map[string]setCookie // The cookies set, by site and then by what tells them apart.
}

type setCookie struct {
	from   url.URL
	cookie http.Cookie
}

func newSiteJar() (*SiteJar, error) {
	// The list stops a server setting a cookie for a whole suffix, such as co.uk.
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		return nil, fmt.Errorf("make a cookie jar: %w", err)
	}
	return &SiteJar{Jar: jar, set: map[string]map[string]setCookie{}}, nil
}

// SetCookies keeps the cookies a response from an address set, and notes them
// under their site.
func (j *SiteJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Jar.SetCookies(u, cookies)
	site := SiteOf(u)
	if j.set[site] == nil {
		j.set[site] = map[string]setCookie{}
	}
	for _, c := range cookies {
		key := strings.Join([]string{u.Host, u.Path, c.Name, c.Domain, c.Path}, "\n")
		j.set[site][key] = setCookie{*u, *c}
	}
}

// Forget removes a site's cookies by setting each one again as expired.
func (j *SiteJar) Forget(site string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, s := range j.set[site] {
		s.cookie.MaxAge = -1
		j.Jar.SetCookies(&s.from, []*http.Cookie{&s.cookie})
	}
	delete(j.set, site)
}

// Remove forgets the cookies of a name that are sent to an address, and keeps
// those of the same name that are sent elsewhere.
func (j *SiteJar) Remove(u *url.URL, name string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	site := SiteOf(u)
	for key, s := range j.set[site] {
		if s.cookie.Name != name {
			continue
		}
		// A jar that holds only this cookie tells whether it is sent to the address.
		alone, err := newSiteJar()
		if err != nil {
			return err
		}
		cookie := s.cookie
		alone.Jar.SetCookies(&s.from, []*http.Cookie{&cookie})
		if len(alone.Cookies(u)) == 0 {
			continue
		}
		cookie.MaxAge = -1
		j.Jar.SetCookies(&s.from, []*http.Cookie{&cookie})
		delete(j.set[site], key)
	}
	return nil
}

// Jars holds one cookie jar for each collection. They are kept in memory
// only, as cookies often carry session tokens. A nil *Jars keeps none.
type Jars struct {
	mu   sync.Mutex
	jars map[string]*SiteJar
}

// Of returns a collection's jar, and makes it the first time it is asked for.
func (c *Jars) Of(collection string) (http.CookieJar, error) {
	if c == nil {
		return nil, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if jar, ok := c.jars[collection]; ok {
		return jar, nil
	}
	jar, err := newSiteJar()
	if err != nil {
		return nil, err
	}
	if c.jars == nil {
		c.jars = map[string]*SiteJar{}
	}
	c.jars[collection] = jar
	return jar, nil
}

// Applying returns a collection's jar and the address, if the jar has cookies
// to send there. The address may be only partly typed.
func (c *Jars) Applying(collection, address string) (*SiteJar, *url.URL) {
	u, err := engine.ParseURL(address)
	if c == nil || err != nil {
		return nil, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	jar, ok := c.jars[collection]
	if !ok || len(jar.Cookies(u)) == 0 {
		return nil, nil
	}
	return jar, u
}

// Rename keeps a collection's cookies with it under its new name.
func (c *Jars) Rename(from, to string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	jar, ok := c.jars[from]
	delete(c.jars, from)
	if ok {
		c.jars[to] = jar
	}
}

// Drop forgets a deleted collection's cookies, so that a later one of the same
// name does not get them.
func (c *Jars) Drop(collection string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.jars, collection)
}
