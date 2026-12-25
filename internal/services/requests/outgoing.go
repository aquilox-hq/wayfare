package requests

import (
	"wayfare/internal/core/engine"
	"wayfare/internal/store/storage"
)

// SendOptions are the user's settings that a send follows.
type SendOptions struct {
	NoRedirects bool `json:"noRedirects"`
	Retries     int  `json:"retries"`
	Reuse       bool `json:"reuse"`
	NoCookies   bool `json:"noCookies"`
	Timeout     int  `json:"timeout"` // Timeout is in seconds; zero sets no limit.
	SkipVerify  bool `json:"skipVerify"`
}

// Outgoing returns what the engine is given for a request of the frontend's. It
// holds the secrets typed in its tab, and signs in as it says itself: the
// frontend has already followed what it inherits.
func Outgoing(request storage.Request, options SendOptions) engine.Request {
	out := storage.Outgoing(request, request.SignIn())
	out.NoRedirects, out.Retries, out.Reuse = options.NoRedirects, options.Retries, options.Reuse
	out.NoCookies, out.Timeout, out.SkipVerify = options.NoCookies, options.Timeout, options.SkipVerify
	return out
}
