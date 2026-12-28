// Package agentrules holds the rules that AI agents are kept to: which servers
// they may send to, how much, and which values are taken out of what they are
// given. It knows nothing about the app.
package agentrules

import (
	"net"
	"net/url"
	"slices"
	"strings"
)

// LocalServer stands for this computer in a list of servers, at any port.
const LocalServer = "localhost"

// defaultPorts are left out of a server's name, as they are of an address.
var defaultPorts = map[string]string{"http": "80", "https": "443"}

// HostOf is the host of an address in one spelling, without its port. This
// computer has many names, such as 127.0.0.1 and ::1, and each gives LocalServer.
func HostOf(u *url.URL) string {
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return LocalServer
	}
	return host
}

// ServerOf names the server of an address as a list of servers holds it:
// LocalServer, or a scheme and a host, with the port if it is not the usual
// one. The scheme is part of it, so that what is allowed over HTTPS is not sent
// in the open.
func ServerOf(u *url.URL) string {
	host, scheme := HostOf(u), strings.ToLower(u.Scheme)
	if host == LocalServer {
		return LocalServer
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]" // An IPv6 address.
	}
	if port := u.Port(); port != "" && port != defaultPorts[scheme] {
		host += ":" + port
	}
	return scheme + "://" + host
}

// Verdict says whether agents may send to a server.
type Verdict int

// The verdicts.
const (
	Allowed   Verdict = iota
	Unlisted          // The user has not allowed the server.
	Protected         // It belongs to a protected environment, so the list does not count.
)

// Servers are those that agents may send to, and those they never may.
type Servers struct {
	Listed []string
	// Protected are the hosts found in protected environments, as HostOf gives
	// them. The port and the scheme do not matter for these.
	Protected []string
}

// Judge says whether agents may send to an address. A host in an unusual
// spelling, such as an IP address written as one number, is on no list, and so
// is refused.
func (s Servers) Judge(u *url.URL) Verdict {
	switch {
	case slices.Contains(s.Protected, HostOf(u)):
		return Protected
	case slices.Contains(s.Listed, ServerOf(u)):
		return Allowed
	}
	return Unlisted
}
