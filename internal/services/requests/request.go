package requests

import (
	"context"
	"errors"
	"net/url"
	"strings"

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
	environments *environments.EnvironmentService // read and changed under its lock
	memory       script.Memory                    // what scripts set that has no file
}

// New makes the service. Its sends use the cookie jars, and read and change the
// environments.
func New(jars *cookies.Jars, environments *environments.EnvironmentService) *RequestService {
	return &RequestService{cookies: jars, environments: environments}
}

// Environment reads an environment as it is on disk now. It is for the run
// service, not the frontend.
//
//wails:ignore
func (s *RequestService) Environment(id string) (environment.Environment, error) {
	return s.environments.Load(id)
}

// values are the variables of an environment, given by its ID.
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
// A Before script that fails stops the send, and says so as a failure.
func (s *RequestService) Send(ctx context.Context, collection, environmentID string, request engine.Request, scripts Scripts) (Sent, error) {
	env, err := s.environments.Load(environmentID)
	if err != nil {
		return Sent{}, err
	}
	scopes := s.Scopes(collection, env)
	return s.Execute(ctx, collection, env, request, scripts, &scopes, true)
}

// Execute is Send with the variables to work on given, and left as the scripts
// changed them, so that a run can hand them from one request to the next. keep
// says whether what the scripts change is also saved, as a lone send does. It
// is for the run service, not the frontend.
//
//wails:ignore
func (s *RequestService) Execute(ctx context.Context, collection string, env environment.Environment, request engine.Request, scripts Scripts, scopes *script.Scopes, keep bool) (Sent, error) {
	// local variables last for one send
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
			return Sent{}, nil
		}
		sent.Pre = result
		if result.Error != "" {
			sent.Response = engine.Response{Failure: &engine.Failure{
				Kind: engine.FailureOther, Title: "The Before request script failed", Message: result.Error,
			}}
			return sent, nil
		}
	}

	request = engine.Fill(request, in.Scopes.Merged())
	jar, err := s.cookies.Of(collection)
	if err != nil {
		return Sent{}, err
	}
	request.Jar = jar
	response, err := s.sender.Send(ctx, request)
	if cancelled(ctx) {
		return Sent{}, nil
	}
	// returned as a value, so that the screen gets its parts and not one line
	var failure *engine.Failure
	if errors.As(err, &failure) {
		sent.Response = engine.Response{Failure: failure}
		return sent, nil
	}
	sent.Response = response
	if err != nil {
		return sent, err
	}

	if strings.TrimSpace(scripts.Tests) != "" {
		// the request as it went out, with its variables filled
		in.Event, in.Request, in.Response = script.After, script.RequestOf(request), &response
		sent.Tests = run(scripts.Tests)
		if cancelled(ctx) {
			return Sent{}, nil
		}
	}
	return sent, nil
}

// cancelled says that the frontend cancelled the send. It has stopped
// listening then, and an error returned would be logged on both sides as a
// failure, so a cancelled send returns nothing.
func cancelled(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled)
}

// StoredCookie is one that is kept; the jar tells no more about it.
type StoredCookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// StoredCookies are those that would be sent to an address.
type StoredCookies struct {
	Site    string         `json:"site"` // their domain, empty if there are none
	Cookies []StoredCookie `json:"cookies"`
}

// applying is cookieJars.applying for an address that may hold variables.
func (s *RequestService) applying(collection, environmentID, address string) (*cookies.SiteJar, *url.URL, error) {
	values, err := s.values(environmentID)
	if err != nil {
		return nil, nil, err
	}
	jar, u := s.cookies.Applying(collection, engine.FillText(address, values))
	return jar, u, nil
}

// Cookies says what a collection's jar would send to an address.
func (s *RequestService) Cookies(collection, environmentID, address string) (StoredCookies, error) {
	stored := StoredCookies{Cookies: []StoredCookie{}}
	jar, u, err := s.applying(collection, environmentID, address)
	if jar != nil {
		stored.Site = cookies.SiteOf(u)
		for _, c := range jar.Cookies(u) {
			stored.Cookies = append(stored.Cookies, StoredCookie{c.Name, c.Value})
		}
	}
	return stored, err
}

// RemoveCookie forgets the cookies of one name that would be sent to an address.
func (s *RequestService) RemoveCookie(collection, environmentID, address, name string) error {
	jar, u, err := s.applying(collection, environmentID, address)
	if jar != nil {
		return jar.Remove(u, name)
	}
	return err
}

// ClearCookies forgets a collection's cookies for the domain of an address.
func (s *RequestService) ClearCookies(collection, environmentID, address string) error {
	jar, u, err := s.applying(collection, environmentID, address)
	if jar != nil {
		jar.Forget(cookies.SiteOf(u))
	}
	return err
}

// ChooseFile asks the user for a file to send and returns its path, or "" if
// they chose none.
func (s *RequestService) ChooseFile() (string, error) {
	return files.PickToOpen("Choose a file to send", files.Kind{})
}
