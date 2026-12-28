// Package requests is the service that sends the user's requests, with their
// scripts and cookies, and reads and writes curl commands.
package requests

import (
	"context"
	"time"

	"wayfare/internal/core/cookies"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
	"wayfare/internal/core/sending"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/files"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// RequestService sends the user's requests.
type RequestService struct {
	client       sending.Client
	environments *environments.EnvironmentService // It is read and changed under its own lock.
	memory       script.Memory                    // It holds what scripts set that has no file.
	report       func(ConsoleEntry)               // It tells the console about each send; nil tells nothing.
}

// New makes the service. Its sends use the cookie jars, they read and change
// the environments, bodies keeps the whole body of each response, and report
// tells the console about each send (EmitConsole, in the app).
func New(jars *cookies.Jars, environments *environments.EnvironmentService, bodies sending.Bodies, report func(ConsoleEntry)) *RequestService {
	return &RequestService{client: sending.Client{Jars: jars, Bodies: bodies}, environments: environments, report: report}
}

// ReleaseBody lets go of the whole body of a response no longer shown. It is
// for the run service, not the frontend, which releases bodies through the
// body service.
//
//wails:ignore
func (s *RequestService) ReleaseBody(id string) {
	s.client.Release(id)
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
func (s *RequestService) Send(ctx context.Context, collection, environmentID string, request storage.Request, options SendOptions) (sending.Sent, error) {
	return s.send(ctx, collection, environmentID, Outgoing(request, options), sending.Scripts{Pre: request.Pre, Tests: request.Tests})
}

func (s *RequestService) send(ctx context.Context, collection, environmentID string, request engine.Request, scripts sending.Scripts) (sending.Sent, error) {
	env, err := s.environments.Load(environmentID)
	if err != nil {
		return sending.Sent{}, err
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
func (s *RequestService) Execute(ctx context.Context, collection string, env environment.Environment, request engine.Request, scripts sending.Scripts, scopes *script.Scopes, keep bool) (sending.Sent, error) {
	at := time.Now()
	with := sending.Context{Collection: collection, HasEnvironment: env.ID != "", Scopes: scopes}
	if keep {
		with.Changed = func(result *script.Result) { s.keep(collection, env, result) }
	}
	sent, filled, err := s.client.Send(ctx, request, scripts, with)
	// An error is not a send that ended: the screen reports it where the user
	// acted. A cancelled send returns nothing to report.
	if s.report != nil && err == nil && !sending.Cancelled(ctx) {
		entry := consoleEntry(at, filled, sent)
		entry.Agent, _ = ctx.Value(agentKey{}).(string)
		s.report(entry)
	}
	return sent, err
}

// ChooseFile asks the user for a file to send and returns its path, or "" if
// they chose none.
func (s *RequestService) ChooseFile() (string, error) {
	return files.PickToOpen("Choose a file to send", files.Kind{})
}
