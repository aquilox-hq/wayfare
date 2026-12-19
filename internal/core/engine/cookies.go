package engine

import (
	"net/http"
	"net/url"
	"time"
)

// Cookie is a cookie that a response set.
type Cookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	// Domain is the one the cookie names, or else the host that set it. Path is
	// empty if it names none.
	Domain string `json:"domain"`
	Path   string `json:"path"`
	// Expires is in RFC 3339, or empty for a cookie with no end date.
	Expires  string `json:"expires"`
	Removed  bool   `json:"removed"` // The server asked for it to be deleted.
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"httpOnly"`
}

// cookieLog notes every cookie set during a send, those of redirects included,
// and passes them on to the jar. With no jar, none are kept or sent.
type cookieLog struct {
	jar http.CookieJar
	set []Cookie
}

// Cookies returns the cookies of the jar to send to an address, or none if
// there is no jar.
func (l *cookieLog) Cookies(u *url.URL) []*http.Cookie {
	if l.jar == nil {
		return nil
	}
	return l.jar.Cookies(u)
}

// SetCookies notes the cookies a response set, and passes them on to the jar
// if there is one.
func (l *cookieLog) SetCookies(u *url.URL, cookies []*http.Cookie) {
	if l.jar != nil {
		l.jar.SetCookies(u, cookies)
	}
	for _, c := range cookies {
		l.set = append(l.set, describe(u, c, time.Now()))
	}
}

func describe(u *url.URL, c *http.Cookie, now time.Time) Cookie {
	cookie := Cookie{
		Name:     c.Name,
		Value:    c.Value,
		Domain:   c.Domain,
		Path:     c.Path,
		Secure:   c.Secure,
		HTTPOnly: c.HttpOnly,
	}
	if cookie.Domain == "" {
		cookie.Domain = u.Hostname()
	}
	// Max-Age wins over Expires.
	expires := c.Expires
	if c.MaxAge > 0 {
		expires = now.Add(time.Duration(c.MaxAge) * time.Second)
	}
	switch {
	case c.MaxAge < 0, !expires.IsZero() && !expires.After(now):
		cookie.Removed = true
	case !expires.IsZero():
		cookie.Expires = expires.UTC().Format(time.RFC3339)
	}
	return cookie
}
