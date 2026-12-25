// Package sending sends a request with its scripts, variables and cookies: the
// one way a request goes out, whether it is sent alone or in a run.
package sending

import (
	"context"
	"errors"
	"strings"

	"wayfare/internal/core/cookies"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
)

// Scripts are the two scripts of a request.
type Scripts struct {
	Pre   string `json:"pre"`   // Pre runs before the request is sent.
	Tests string `json:"tests"` // Tests runs on the response.
}

// Sent is what a send brought back: the response, and what each script found.
// A script that was not given, or not run, is nil.
type Sent struct {
	Response engine.Response `json:"response"`
	Pre      *script.Result  `json:"pre"`
	Tests    *script.Result  `json:"tests"`
}

// Bodies keeps the whole bodies of responses, and reads one back for a script.
type Bodies interface {
	engine.Keeper
	// Whole gives the whole of a body, if it is no longer than limit bytes.
	Whole(id string, limit int64) ([]byte, error)
}

// Client sends requests, and holds what lasts from one send to the next.
type Client struct {
	Sender engine.Sender
	Jars   *cookies.Jars
	Bodies Bodies // It keeps the whole body of each response; nil keeps none.
}

// Context is what a send works in: whose cookies it uses, and the variables.
type Context struct {
	Collection string
	// HasEnvironment says that scripts may set an environment's variables.
	HasEnvironment bool
	// Scopes are the variables, left as the scripts changed them, so that a run
	// can pass them from one request to the next.
	Scopes *script.Scopes
	// Changed, if set, is given the result of each script that ran to its end,
	// to keep the variables it changed.
	Changed func(*script.Result)
}

// Send runs the Before script, fills in the variables, sends the request with
// the cookies of its collection, and runs the other script on the response. It
// also returns the request as it was sent, with its variables filled, or as it
// was given if it was not sent.
//
// A failure to send, or a Before script that fails, is in the response, not
// the error; an error means that the request could not be tried at all. A
// cancelled send returns nothing, and no error (see Cancelled).
func (c *Client) Send(ctx context.Context, request engine.Request, scripts Scripts, with Context) (Sent, engine.Request, error) {
	// Local variables last for one send.
	with.Scopes.Local = map[string]string{}
	in := script.Input{Request: script.RequestOf(request), Scopes: *with.Scopes, HasEnvironment: with.HasEnvironment}
	var sent Sent
	run := func(source string) *script.Result {
		result := script.Run(ctx, source, in)
		// A script stopped by a cancel did not finish, so what it changed
		// is not kept.
		if with.Changed != nil && !Cancelled(ctx) {
			with.Changed(&result)
		}
		in.Scopes, *with.Scopes = result.Scopes, result.Scopes
		return &result
	}

	if strings.TrimSpace(scripts.Pre) != "" {
		in.Event = script.Before
		result := run(scripts.Pre)
		if Cancelled(ctx) {
			return Sent{}, request, nil
		}
		sent.Pre = result
		if result.Error != "" {
			sent.Response = engine.Response{Failure: &engine.Failure{
				Kind: engine.FailureOther, Title: "The Before request script failed", Message: result.Error,
			}}
			return sent, request, nil
		}
	}

	request = engine.Fill(request, in.Scopes.Merged())
	jar, err := c.Jars.Of(with.Collection)
	if err != nil {
		return Sent{}, request, err
	}
	request.Jar = jar
	request.Keep = c.Bodies
	response, err := c.Sender.Send(ctx, request)
	if Cancelled(ctx) {
		c.Release(response.BodyID) // nobody will ask for it
		return Sent{}, request, nil
	}
	// The failure is returned as a value, not an error, so that the caller
	// receives its parts separately and not as one line. The requests that
	// went before it failed stay, for the console.
	var failure *engine.Failure
	if errors.As(err, &failure) {
		sent.Response = engine.Response{Failure: failure, Hops: response.Hops}
		return sent, request, nil
	}
	sent.Response = response
	if err != nil {
		return sent, request, err
	}

	if strings.TrimSpace(scripts.Tests) != "" {
		// The script sees the request as it was sent, with its variables filled.
		in.Event, in.Request, in.Response = script.After, script.RequestOf(request), &response
		if response.BodyID != "" {
			in.ReadBody = func() (string, error) {
				body, err := c.Bodies.Whole(response.BodyID, script.MaxBody)
				return string(body), err
			}
		}
		sent.Tests = run(scripts.Tests)
		if Cancelled(ctx) {
			c.Release(response.BodyID)
			return Sent{}, request, nil
		}
	}
	return sent, request, nil
}

// Release lets go of the whole body of a response that is no longer needed.
func (c *Client) Release(id string) {
	if c.Bodies != nil && id != "" {
		c.Bodies.Release(id)
	}
}

// Cancelled says that the caller cancelled the send. In the app, the frontend
// has then stopped listening, and a returned error would be logged on both
// sides as a failure, so a cancelled send returns nothing.
func Cancelled(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled)
}
