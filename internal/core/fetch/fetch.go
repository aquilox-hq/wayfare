// Package fetch makes the HTTP client that downloads the app's own files. It
// knows nothing about what they are.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// ErrTooLarge is the error of a download that is larger than was asked for.
var ErrTooLarge = errors.New("the download is larger than expected")

// ErrNotThere is the error of a download that the server answered, but did not give.
var ErrNotThere = errors.New("the download is not there")

// Get downloads a file of at most most bytes. No more than that is read.
func Get(ctx context.Context, address string, most int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	res, err := Client(MaxSilence).Do(req)
	if err != nil {
		// The address in the error means nothing to the user.
		var failed *url.Error
		if errors.As(err, &failed) {
			err = failed.Err
		}
		return nil, fmt.Errorf("could not reach the server: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: the server answered %s", ErrNotThere, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, most+1))
	if err != nil {
		return nil, fmt.Errorf("the download stopped before its end: %w", err)
	}
	if int64(len(data)) > most {
		return nil, ErrTooLarge
	}
	return data, nil
}
