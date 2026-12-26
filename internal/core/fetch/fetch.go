// Package fetch makes the HTTP client that downloads the app's own files. It
// knows nothing about what they are.
package fetch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// MaxSilence is how long a download waits for the server to send something.
const MaxSilence = 30 * time.Second

// ErrSilent is the error of a request whose server sent nothing for too long.
var ErrSilent = errors.New("the server sent nothing for too long")

// Client returns a client that gives up when the server sends nothing for the
// given time. The whole of a download has no limit, as a slow connection may need
// long.
func Client(silence time.Duration) *http.Client {
	return &http.Client{Transport: patient{silence: silence}}
}

type patient struct{ silence time.Duration }

func (p patient) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(req.Context())
	timer := time.AfterFunc(p.silence, func() { cancel(ErrSilent) })
	res, err := http.DefaultTransport.RoundTrip(req.WithContext(ctx))
	if err != nil {
		timer.Stop()
		err = orSilent(ctx, err)
		cancel(nil)
		return nil, err
	}
	res.Body = &heard{ReadCloser: res.Body, ctx: ctx, cancel: cancel, timer: timer, silence: p.silence}
	return res, nil
}

// orSilent returns ErrSilent if that is what ended the request, or else err.
func orSilent(ctx context.Context, err error) error {
	if errors.Is(context.Cause(ctx), ErrSilent) {
		return ErrSilent
	}
	return err
}

// heard is a body that starts the wait for the server again each time that some
// of it arrives.
type heard struct {
	io.ReadCloser
	ctx     context.Context
	cancel  context.CancelCauseFunc
	timer   *time.Timer
	silence time.Duration
}

func (h *heard) Read(p []byte) (int, error) {
	n, err := h.ReadCloser.Read(p)
	if n > 0 {
		h.timer.Reset(h.silence)
	}
	if err != nil && err != io.EOF {
		err = orSilent(h.ctx, err)
	}
	return n, err
}

func (h *heard) Close() error {
	h.timer.Stop()
	err := h.ReadCloser.Close()
	h.cancel(nil)
	return err
}
