package engine

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
)

// FailureKind is the way a send failed, for what to suggest about it.
type FailureKind string

// The kinds of failure that are told apart.
const (
	FailureTimeout     FailureKind = "timeout"
	FailureCertificate FailureKind = "certificate"
	FailureHost        FailureKind = "host"     // No server has that name.
	FailureConnect     FailureKind = "connect"  // The server could not be reached.
	FailureClosed      FailureKind = "closed"   // The connection was cut short.
	FailureVariable    FailureKind = "variable" // A {{name}} has no value.
	FailureToken       FailureKind = "token"    // No OAuth 2.0 token could be got.
	FailureRefused     FailureKind = "refused"  // The caller does not allow the server (Request.Allow).
	FailureOther       FailureKind = "other"
)

// Failure says why no complete response arrived, in plain words.
type Failure struct {
	Kind    FailureKind `json:"kind"`
	Title   string      `json:"title"`
	Message string      `json:"message"`
	// Detail is the technical reason, if it adds something.
	Detail string `json:"detail"`
	// Attempts is how many times the request was sent.
	Attempts int `json:"attempts"`
	cause    error
}

// Error gives the message, with the technical detail after it if there is one.
func (f *Failure) Error() string {
	if f.Detail != "" {
		return f.Message + " (" + f.Detail + ")"
	}
	return f.Message
}

// Unwrap returns the error the failure was made from, for errors.Is and
// errors.As.
func (f *Failure) Unwrap() error { return f.cause }

// explain puts the common ways a send fails into plain words. ctx is the
// context of the attempt, and seconds is its time limit, if it had one.
func explain(ctx context.Context, err error, seconds int) *Failure {
	fail := func(kind FailureKind, title, detail, format string, args ...any) *Failure {
		return &Failure{Kind: kind, Title: title, Message: fmt.Sprintf(format, args...), Detail: detail, cause: err}
	}

	// The error from net/http starts with the method and the URL, which are
	// already on screen, so only its cause is used.
	cause, host := err, "the server"
	var request *url.Error
	if errors.As(err, &request) {
		cause = request.Err
		if u, parseError := url.Parse(request.URL); parseError == nil && u.Host != "" {
			host = u.Host
		}
	}

	var certificate *tls.CertificateVerificationError
	var name *net.DNSError
	var network *net.OpError
	var refused *refusal
	switch {
	case errors.As(err, &refused):
		return fail(FailureRefused, "Server not allowed", "", "%s", refused.Error())
	// This is the attempt's own time limit, not a shorter one inside net/http.
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		within := ""
		if seconds > 0 {
			within = " within " + limit(seconds)
		}
		return fail(FailureTimeout, "Request timed out", "", "No complete response from %s%s.", host, within)
	case errors.As(err, &certificate):
		return fail(FailureCertificate, "Certificate not trusted", certificate.Err.Error(), "The certificate of %s could not be verified.", host)
	case errors.As(err, &name) && name.IsNotFound:
		return fail(FailureHost, "Server not found", "", "No server is called %s. Check the address.", name.Name)
	case errors.As(err, &network) && network.Op == "dial":
		return fail(FailureConnect, "Could not connect", network.Err.Error(), "%s could not be reached. Check that the server is running.", host)
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return fail(FailureClosed, "Connection closed", "", "The connection closed before a complete response arrived.")
	}
	return fail(FailureOther, "Request failed", cause.Error(), "No complete response from %s.", host)
}

func limit(seconds int) string {
	if seconds%60 == 0 {
		return fmt.Sprintf("%d min", seconds/60)
	}
	return fmt.Sprintf("%d s", seconds)
}
