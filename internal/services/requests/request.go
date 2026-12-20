// Package requests is the service that sends the user's requests, with their
// scripts and cookies, and reads and writes curl commands.
package requests

import (
	"context"
	"errors"
	"strings"
	"time"

	"wayfare/internal/core/cookies"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/files"
	"wayfare/internal/store/environment"
)

// RequestService sends the user's requests.
type RequestService struct {
	sender       engine.Sender
	cookies      *cookies.Jars
	environments *environments.EnvironmentService // It is read and changed under its own lock.
	memory       script.Memory                    // It holds what scripts set that has no file.
	bodies       Bodies                           // It keeps the whole body of each response; nil keeps none.
	report       func(ConsoleEntry)               // It tells the console about each send; nil tells nothing.
}

// Bodies keeps the whole bodies of responses, and reads one back for a script.
type Bodies interface {
	engine.Keeper
	// Whole gives the whole of a body, if it is no longer than limit bytes.
	Whole(id string, limit int64) ([]byte, error)
}

// New makes the service. Its sends use the cookie jars, they read and change
// the environments, bodies keeps the whole body of each response, and report
// tells the console about each send (EmitConsole, in the app).
func New(jars *cookies.Jars, environments *environments.EnvironmentService, bodies Bodies, report func(ConsoleEntry)) *RequestService {
	return &RequestService{cookies: jars, environments: environments, bodies: bodies, report: report}
}

// ReleaseBody lets go of the whole body of a response no longer shown. It is
// for the run service, not the frontend, which releases bodies through the
// body service.
//
//wails:ignore
func (s *RequestService) ReleaseBody(id string) {
	if s.bodies != nil && id != "" {
		s.bodies.Release(id)
	}
}

// Environment reads an environment as it is on disk now. It is for the run
// service, not the frontend.
//
//wails:ignore
func (s *RequestService) Environment(id string) (environment.Environment, error) {
	return s.environments.Load(id)
}

// values are the variables of the environment with an ID.
func (s *RequestService) values(id string) (map[string]string, error) {
	e, err := s.environments.Load(id)
	if err != nil {
		return nil, err
	}
	return e.Values(), nil
}

// Send runs the Before script, fills in the variables, sends the request with
// the cookies of its collection, and runs the other script on the response.
// Cancelling the call in the frontend cancels ctx, which stops the request.
// A Before script that fails stops the send, and is reported as a failure.
func (s *RequestService) Send(ctx context.Context, collection, environmentID string, request engine.Request, scripts Scripts) (Sent, error) {
	env, err := s.environments.Load(environmentID)
	if err != nil {
		return Sent{}, err
	}
	scopes := s.Scopes(collection, env)
	return s.Execute(ctx, collection, env, request, scripts, &scopes, true)
}

// Execute is Send, with the variables to work on given, and left as the scripts
// changed them, so that a run can pass them from one request to the next. keep
// says whether what the scripts change is also saved, as a single send does. It
// is for the run service, not the frontend.
//
// Each send that ends, failed or not, is reported to the console, from here, as
// single sends and runs both come this way. A cancelled one is not.
//
//wails:ignore
func (s *RequestService) Execute(ctx context.Context, collection string, env environment.Environment, request engine.Request, scripts Scripts, scopes *script.Scopes, keep bool) (Sent, error) {
	at := time.Now()
	sent, filled, err := s.execute(ctx, collection, env, request, scripts, scopes, keep)
	// An error is not a send that ended: the screen reports it where the user
	// acted. A cancelled send returns nothing to report.
	if s.report != nil && err == nil && !cancelled(ctx) {
		s.report(consoleEntry(at, filled, sent))
	}
	return sent, err
}

// execute is Execute, and also returns the request as it was sent, with its
// variables filled, or as it was given if it was not sent.
func (s *RequestService) execute(ctx context.Context, collection string, env environment.Environment, request engine.Request, scripts Scripts, scopes *script.Scopes, keep bool) (Sent, engine.Request, error) {
	// Local variables last for one send.
	scopes.Local = map[string]string{}
	in := script.Input{Request: script.RequestOf(request), Scopes: *scopes, HasEnvironment: env.ID != ""}
	var sent Sent
	run := func(source string) *script.Result {
		result := script.Run(ctx, source, in)
		// A script stopped by a cancel did not finish, so what it changed
		// is not saved.
		if keep && !cancelled(ctx) {
			s.keep(collection, env, &result)
		}
		in.Scopes, *scopes = result.Scopes, result.Scopes
		return &result
	}

	if strings.TrimSpace(scripts.Pre) != "" {
		in.Event = script.Before
		result := run(scripts.Pre)
		if cancelled(ctx) {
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
	jar, err := s.cookies.Of(collection)
	if err != nil {
		return Sent{}, request, err
	}
	request.Jar = jar
	request.Keep = s.bodies
	response, err := s.sender.Send(ctx, request)
	if cancelled(ctx) {
		s.ReleaseBody(response.BodyID) // nobody will ask for it
		return Sent{}, request, nil
	}
	// The failure is returned as a value, not an error, so that the screen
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
				body, err := s.bodies.Whole(response.BodyID, script.MaxBody)
				return string(body), err
			}
		}
		sent.Tests = run(scripts.Tests)
		if cancelled(ctx) {
			s.ReleaseBody(response.BodyID)
			return Sent{}, request, nil
		}
	}
	return sent, request, nil
}

// cancelled says that the frontend cancelled the send. The frontend has then
// stopped listening, and a returned error would be logged on both sides as a
// failure, so a cancelled send returns nothing.
func cancelled(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled)
}

// ChooseFile asks the user for a file to send and returns its path, or "" if
// they chose none.
func (s *RequestService) ChooseFile() (string, error) {
	return files.PickToOpen("Choose a file to send", files.Kind{})
}
