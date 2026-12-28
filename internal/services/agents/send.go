// This file holds the tools that send a request and read what came back.

package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/core/bodytools"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/runner"
	"wayfare/internal/core/script"
	"wayfare/internal/core/sending"
	"wayfare/internal/services/requests"
	"wayfare/internal/store/environment"
	historylog "wayfare/internal/store/history"
	"wayfare/internal/store/storage"
)

const (
	// maxText is how much of a body an agent is given at once, in bytes.
	maxText = 100 << 10
	// maxWhole is the longest body that is read by pages: the whole of it is
	// needed to find the secrets in it. Any other is read with a JSONPath.
	maxWhole = 10 << 20
	// maxBodies is how many bodies are kept for agents to read more of.
	maxBodies = 20
	// shortestCookie is the length of the shortest cookie taken for a secret. A
	// shorter one is a choice, such as "dark", more often than a session.
	shortestCookie = 8
)

// sentBody is a response's body that an agent can read more of.
type sentBody struct {
	id      string
	kind    bodytools.Kind
	secrets []string // They are what the send itself carried, such as a token.
}

type sendIn struct {
	Path        string `json:"path,omitempty" jsonschema:"the path of a saved request to send"`
	Request     *edit  `json:"request,omitempty" jsonschema:"a request to send without saving it, in place of path"`
	Collection  string `json:"collection,omitempty" jsonschema:"for a request that is not saved: the collection whose cookies and history it uses"`
	Environment string `json:"environment,omitempty" jsonschema:"the name of an environment; the one in use in the app if left out"`
}

type header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type testOut struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Skipped bool   `json:"skipped,omitempty"`
	Error   string `json:"error,omitempty"`
}

type change struct {
	Name    string       `json:"name"`
	Scope   script.Scope `json:"scope"`
	Removed bool         `json:"removed,omitempty"`
}

type sendOut struct {
	Failure  string    `json:"failure,omitempty" jsonschema:"why it could not be sent, or a script failed"`
	Status   int       `json:"status" jsonschema:"0 if no response came"`
	Duration float64   `json:"duration" jsonschema:"in milliseconds"`
	Size     int64     `json:"size" jsonschema:"of the whole body, in bytes"`
	Kind     string    `json:"kind,omitempty" jsonschema:"what the body is: text, binary, image or pdf; only text is given"`
	Headers  []header  `json:"headers,omitempty"`
	Body     string    `json:"body,omitempty"`
	More     bool      `json:"more,omitempty" jsonschema:"the body goes on; read_response gives the rest"`
	Response string    `json:"response,omitempty" jsonschema:"names the response for read_response"`
	Tests    []testOut `json:"tests,omitempty"`
	Changed  []change  `json:"changedVariables,omitempty" jsonschema:"the variables that scripts set or removed"`
}

type readIn struct {
	Response string `json:"response" jsonschema:"what send_request gave as response"`
	JSONPath string `json:"jsonPath,omitempty" jsonschema:"picks values of a JSON body, such as $.items[*].id; no filters like [?()]"`
	Offset   int    `json:"offset,omitempty" jsonschema:"where to start: the next that the last call gave"`
}

type readOut struct {
	Text string `json:"text"`
	Next int    `json:"next,omitempty" jsonschema:"the offset of what follows; left out at the end"`
}

type cookiesIn struct {
	Collection  string `json:"collection" jsonschema:"the name of a collection"`
	URL         string `json:"url" jsonschema:"an address of the site whose cookies are forgotten"`
	Environment string `json:"environment,omitempty" jsonschema:"fills the variables in url; the one in use in the app if left out"`
}

type doneOut struct {
	Done string `json:"done"`
}

func (s *AgentService) addSend(server *mcp.Server) {
	tool(s, server, &mcp.Tool{Name: "send_request", Annotations: &mcp.ToolAnnotations{Title: "Send a request", OpenWorldHint: yes()},
		Description: "Send a saved request, or one that is not saved, with its scripts, variables and cookies, and get the response and test results. What the server does cannot be undone."}, s.sendRequest)
	tool(s, server, &mcp.Tool{Name: "read_response", Annotations: reads("Read a response"),
		Description: "Read more of the body of one of the newest responses, or pick values from it with a JSONPath."}, s.readResponse)
	tool(s, server, &mcp.Tool{Name: "clear_cookies", Annotations: &mcp.ToolAnnotations{Title: "Clear cookies", DestructiveHint: no(), IdempotentHint: true, OpenWorldHint: no()},
		Description: "Forget the cookies that a collection keeps for a site, as to log out."}, s.clearCookies)
}

// options are the user's settings, as every send follows them.
func (s *AgentService) options() (requests.SendOptions, error) {
	now, err := s.app.Settings.Load()
	return requests.SendOptions{
		NoRedirects: !now.FollowRedirects, Retries: now.Retries, Reuse: now.ReuseConnections,
		NoCookies: !now.Cookies, Timeout: now.Timeout, SkipVerify: !now.VerifyTLS,
	}, err
}

// chosen returns the request to send, signing in as it really does, and its
// collection.
func (s *AgentService) chosen(in sendIn) (storage.Request, string, error) {
	library, collection, err := s.library(in.Collection)
	if err != nil {
		return storage.Request{}, "", err
	}
	var request storage.Request
	dir := collection.Name
	switch {
	case (in.Path == "") == (in.Request == nil):
		return request, "", errors.New("give either path or request")
	case in.Path != "":
		one, err := saved(library, in.Path)
		if err != nil {
			return request, "", err
		}
		request, dir, collection.Name = one.Request, dirOf(one), one.Collection
	case in.Collection == "":
		return request, "", errors.New("name the collection whose cookies and history the request uses")
	default:
		mask, err := s.mask()
		if err != nil {
			return request, "", err
		}
		if request, err = in.Request.apply(request, mask); err != nil {
			return request, "", err
		}
	}
	request.SetSignIn(library.SignInFor(request, dir))
	if missing := storage.MissingSecret(request.SignIn()); missing != "" {
		return request, "", fmt.Errorf("the request %s; name a variable for it, or ask the user to type it in Wayfare", missing)
	}
	return request, collection.Name, nil
}

func (s *AgentService) sendRequest(ctx context.Context, c *call, in sendIn) (sendOut, error) {
	request, collection, err := s.chosen(in)
	if err != nil {
		return sendOut{}, err
	}
	c.on(strings.TrimSpace(request.Method + " " + request.Name))
	env, err := s.environmentNamed(in.Environment)
	if err != nil {
		return sendOut{}, err
	}
	options, err := s.options()
	if err != nil {
		return sendOut{}, err
	}
	// A script may replace a secret, and the response may hold the one before it.
	before, err := s.secrets()
	if err != nil {
		return sendOut{}, err
	}
	if err := s.limit.Take(time.Now(), 1); err != nil {
		return sendOut{}, err
	}

	at := time.Now()
	outgoing := requests.Outgoing(request, options)
	outgoing.Allow = s.allow
	scopes := s.app.Requests.Scopes(collection, env)
	sent, err := s.app.Requests.Execute(requests.ByAgent(ctx, c.agent), collection, env, outgoing, sending.Scripts{Pre: request.Pre, Tests: request.Tests}, &scopes, true)
	if err != nil {
		var unsent *engine.Unsent
		if errors.As(err, &unsent) {
			return sendOut{}, errors.New(unsent.Reason)
		}
		return sendOut{}, err
	}
	if ctx.Err() != nil {
		return sendOut{}, ctx.Err()
	}

	carried := append(before, carriedBy(sent.Response.Hops)...)
	s.remember(carried)
	s.keepBody(sentBody{sent.Response.BodyID, sent.Response.Kind, carried})
	if err := s.app.History.Add(collection, historylog.Entry{At: at.UnixMilli(), Request: request, Status: sent.Response.Status, Duration: sent.Response.Duration}); err != nil {
		return sendOut{}, fmt.Errorf("the request was sent, but could not be recorded in the history: %w", err)
	}
	s.emit(ChangedEvent, Changed{History: true, Environments: changesFile(sent)})
	return s.answer(sent, carried)
}

// changesFile says whether a script changed a variable of the environment.
func changesFile(sent sending.Sent) bool {
	return slices.ContainsFunc(changesOf(sent), func(c change) bool { return c.Scope == script.ScopeEnvironment })
}

func changesOf(sent sending.Sent) []change {
	var all []change
	for _, result := range runner.Outcome(sent).Results() {
		for _, c := range result.Changes {
			all = append(all, change{c.Name, c.Scope, c.Removed})
		}
	}
	return all
}

// answer is what the agent is told of a send. What was sent is not in it, nor the
// lines a script logged, as both hold what the variables are filled with.
func (s *AgentService) answer(sent sending.Sent, carried []string) (sendOut, error) {
	mask, err := s.mask(carried...)
	if err != nil {
		return sendOut{}, err
	}
	response := sent.Response
	out := sendOut{
		Failure: mask.Text(failureOf(sent)), Status: response.Status, Duration: response.Duration, Size: response.Size,
		Kind: string(response.Kind), Response: response.BodyID, Changed: changesOf(sent),
	}
	for _, h := range response.Headers {
		if strings.EqualFold(h.Key, "Set-Cookie") {
			h.Value = withoutCookie(h.Value)
		}
		out.Headers = append(out.Headers, header{h.Key, mask.Text(h.Value)})
	}
	if response.Kind == bodytools.KindText {
		// The secrets go before the cut, which could leave half of one.
		text := mask.Text(response.Body)
		out.Body = cut(text, maxText)
		out.More = len(out.Body) < len(text) || response.Shown < response.Size
	}
	out.Tests = testsOf(sent, mask)
	return out, nil
}

// testsOf are the tests that both scripts ran.
func testsOf(sent sending.Sent, mask agentrules.Mask) []testOut {
	var all []testOut
	for _, result := range runner.Outcome(sent).Results() {
		for _, t := range result.Tests {
			all = append(all, testOut{mask.Text(t.Name), t.Passed, t.Skipped, mask.Text(t.Error)})
		}
	}
	return all
}

// failureOf says why a send failed, as a report does. A refused server is named
// too: the agent must know which one to ask the user for.
func failureOf(sent sending.Sent) string {
	if f := sent.Response.Failure; f != nil && f.Kind == engine.FailureRefused {
		return f.Title + ": " + f.Message
	}
	outcome := runner.Outcome(sent)
	return runner.Step{Outcome: &outcome}.Failure()
}

// setBy are the values that scripts gave to the Secret variables of an
// environment, which a run may use without saving them.
func setBy(sent sending.Sent, env environment.Environment) []string {
	var all []string
	for _, result := range runner.Outcome(sent).Results() {
		for _, v := range env.Variables {
			if v.Secret {
				all = append(all, result.Scopes.Environment[v.Key])
			}
		}
	}
	return all
}

// carriedBy are the secrets that went with a send and that no file holds: what it
// signed in with, such as a fetched token, and the cookies of a session.
func carriedBy(hops []engine.Hop) []string {
	var all []string
	cookie := func(value string) {
		if len(value) >= shortestCookie {
			all = append(all, value)
		}
	}
	for _, hop := range hops {
		for _, h := range hop.Sent {
			switch http.CanonicalHeaderKey(h.Key) {
			case "Authorization":
				_, credential, _ := strings.Cut(h.Value, " ")
				all = append(all, credential)
			case "Cookie":
				for pair := range strings.SplitSeq(h.Value, ";") {
					_, value, _ := strings.Cut(strings.TrimSpace(pair), "=")
					cookie(value)
				}
			}
		}
		for _, h := range hop.Headers {
			if strings.EqualFold(h.Key, "Set-Cookie") {
				pair, _, _ := strings.Cut(h.Value, ";")
				_, value, _ := strings.Cut(pair, "=")
				cookie(value)
			}
		}
	}
	return all
}

// withoutCookie hides the value that a Set-Cookie header sets.
func withoutCookie(line string) string {
	pair, rest, more := strings.Cut(line, ";")
	name, _, _ := strings.Cut(pair, "=")
	if more {
		rest = ";" + rest
	}
	return name + "=" + agentrules.Hidden + rest
}

// cut keeps the start of a text, up to a number of bytes, in whole characters.
func cut(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return string(bodytools.WholeRunes([]byte(text[:limit])))
}

// keepBody keeps a body for read_response, and lets go of the oldest.
func (s *AgentService) keepBody(body sentBody) {
	if body.id == "" {
		return
	}
	s.mu.Lock()
	s.recent = append(s.recent, body)
	var old []sentBody
	if extra := len(s.recent) - maxBodies; extra > 0 {
		old, s.recent = s.recent[:extra], slices.Clone(s.recent[extra:])
	}
	s.mu.Unlock()
	s.release(old)
}

func (s *AgentService) release(bodies []sentBody) {
	for _, body := range bodies {
		s.app.Requests.ReleaseBody(body.id)
	}
}

func (s *AgentService) readResponse(ctx context.Context, _ *call, in readIn) (readOut, error) {
	s.mu.Lock()
	at := slices.IndexFunc(s.recent, func(b sentBody) bool { return b.id == in.Response })
	var body sentBody
	if at >= 0 {
		body = s.recent[at]
	}
	s.mu.Unlock()
	// Only what agents sent for is theirs to read, not a response in the user's tabs.
	if at < 0 {
		return readOut{}, fmt.Errorf("that response is no longer kept, only the newest %d are; send the request again", maxBodies)
	}
	if body.kind != bodytools.KindText {
		return readOut{}, fmt.Errorf("the body is not text but %s, which is not given", body.kind)
	}
	mask, err := s.mask(body.secrets...)
	if err != nil {
		return readOut{}, err
	}
	var text string
	if in.JSONPath != "" {
		if text, err = s.app.Bodies.Filter(ctx, body.id, in.JSONPath); err != nil {
			return readOut{}, err
		}
	} else {
		whole, err := s.app.Bodies.Whole(body.id, maxWhole)
		if err != nil {
			return readOut{}, fmt.Errorf("the body cannot be read in whole; if it is JSON, pick what you need with jsonPath: %w", err)
		}
		text = string(whole)
	}
	// The offsets are those of the text without its secrets, which each call makes
	// the same.
	text = mask.Text(text)
	if in.Offset < 0 || in.Offset > len(text) {
		return readOut{}, fmt.Errorf("the body ends at %d", len(text))
	}
	out := readOut{Text: cut(text[in.Offset:], maxText)}
	if next := in.Offset + len(out.Text); next < len(text) {
		out.Next = next
	}
	return out, nil
}

func (s *AgentService) clearCookies(_ context.Context, c *call, in cookiesIn) (doneOut, error) {
	if _, _, err := s.library(in.Collection); err != nil {
		return doneOut{}, err
	}
	c.on(in.Collection)
	env, err := s.environmentNamed(in.Environment)
	if err != nil {
		return doneOut{}, err
	}
	if err := s.app.Requests.ClearCookies(in.Collection, env.ID, in.URL); err != nil {
		return doneOut{}, err
	}
	return doneOut{"The cookies are forgotten."}, nil
}
