package agents

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wayfare/internal/core/cookies"
	"wayfare/internal/services/bodies"
	"wayfare/internal/services/collections"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/history"
	"wayfare/internal/services/requests"
	"wayfare/internal/services/runs"
	"wayfare/internal/services/settings"
	agentfile "wayfare/internal/store/agents"
	"wayfare/internal/store/appfolders"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/modified"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/storage"
	"wayfare/internal/store/typedsecrets"
)

// kit is the service in an app of its own, turned on, and an agent that uses it.
type kit struct {
	*AgentService
	t       *testing.T
	folders appfolders.Folders
	agent   *mcp.ClientSession

	consoleMu sync.Mutex
	console   []string // Who made each send, as the console is told.
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func newKit(t *testing.T) *kit {
	t.Helper()
	folders := appfolders.In(t.TempDir())
	lock := secrets.Key{File: folders.SecretsKey}
	jars := &cookies.Jars{}
	envs := environments.New(folders.Environments, folders.SecretsKey)
	kept := bodies.New()
	t.Cleanup(func() { _ = kept.ServiceShutdown() })
	sent := history.New(folders.History)
	k := &kit{t: t, folders: folders}
	sender := requests.New(jars, envs, kept, func(entry requests.ConsoleEntry) {
		k.consoleMu.Lock()
		defer k.consoleMu.Unlock()
		k.console = append(k.console, entry.Agent)
	})
	ran := runs.New(sender, folders.Runs)
	s := New(Services{
		Collections:  collections.New(folders.Collections, typedsecrets.Store{File: folders.TypedSecrets, Key: lock}, modified.Store{File: folders.Modified, Collections: folders.Collections}, jars, sent, ran, envs),
		Environments: envs, Requests: sender, Runs: ran, History: sent, Bodies: kept, Settings: settings.New(folders.Settings),
	}, agentfile.SetupStore{File: folders.Agents, Lock: lock}, agentfile.ChangesIn(folders), "test")
	s.emit = func(string, any) {}
	t.Cleanup(func() { _ = s.close() })
	k.AgentService = s
	k.must(s.SetPort(freePort(t)))
	return k
}

func (k *kit) must(err error) {
	k.t.Helper()
	if err != nil {
		k.t.Fatal(err)
	}
}

// on enables the server, turns it on and connects an agent to it.
func (k *kit) on() *kit {
	k.t.Helper()
	k.must(k.Enable(true))
	k.must(k.Turn(true))
	k.agent = k.connect("some-agent", "")
	return k
}

// withKey adds the key to each call.
type withKey struct{ key, program string }

func (w withKey) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+w.key)
	if w.program != "" {
		r.Header.Set("User-Agent", w.program)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func (k *kit) connect(name, title string) *mcp.ClientSession {
	k.t.Helper()
	key, err := k.Key(1)
	k.must(err)
	status, err := k.Status()
	k.must(err)
	client := mcp.NewClient(&mcp.Implementation{Name: name, Title: title, Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: status.Address, HTTPClient: &http.Client{Transport: withKey{key: key}}}, nil)
	k.must(err)
	k.t.Cleanup(func() { _ = session.Close() })
	return session
}

// try calls a tool as the agent, and returns the text of its answer, or of its
// error.
func (k *kit) try(tool string, in any) (text string, failed bool) {
	k.t.Helper()
	res, err := k.agent.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: in})
	if err != nil {
		return err.Error(), true
	}
	for _, c := range res.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			text += t.Text
		}
	}
	return text, res.IsError
}

// ask calls a tool that must work, and reads its answer into out.
func (k *kit) ask(tool string, in, out any) string {
	k.t.Helper()
	text, failed := k.try(tool, in)
	if failed {
		k.t.Fatalf("%s failed: %s", tool, text)
	}
	if out != nil {
		if err := json.Unmarshal([]byte(text), out); err != nil {
			k.t.Fatalf("%s gave %s: %v", tool, text, err)
		}
	}
	return text
}

// refused calls a tool that must fail for a reason.
func (k *kit) refused(tool string, in any, reason string) {
	k.t.Helper()
	if text, failed := k.try(tool, in); !failed || !strings.Contains(text, reason) {
		k.t.Errorf("%s: got %s, want it refused with %q", tool, text, reason)
	}
}

type args map[string]any

// environment saves an environment, protected or not.
func (k *kit) environment(name string, protected bool, variables ...environment.Variable) environment.Environment {
	k.t.Helper()
	e, err := k.app.Environments.Create(name)
	k.must(err)
	e.Protected, e.Variables = protected, variables
	k.must(k.app.Environments.Save(e))
	return e
}

func (k *kit) use(e environment.Environment) {
	k.t.Helper()
	current, err := k.app.Settings.Load()
	k.must(err)
	current.Environment = e.ID
	k.must(k.app.Settings.Save(current))
}

// save saves a request as the user does.
func (k *kit) save(folder string, r storage.Request) storage.Saved {
	k.t.Helper()
	library, err := k.app.Collections.List()
	k.must(err)
	if r.Method == "" {
		r.Method = "GET"
	}
	if r.Auth == "" {
		r.Auth = storage.AuthNone
	}
	if r.Body.Type == "" {
		r.Body.Type = storage.BodyNone
	}
	one, err := k.app.Collections.Create(library.Collections[0].Name, folder, r)
	k.must(err)
	return one
}

func TestOnlyTheKeyOpensTheDoor(t *testing.T) {
	k := newKit(t).on()
	status, err := k.Status()
	k.must(err)
	key, err := k.Key(1)
	k.must(err)
	post := func(edit func(*http.Request)) int {
		r, err := http.NewRequest(http.MethodPost, status.Address, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		k.must(err)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Authorization", "Bearer "+key)
		// Turning it off closes every connection, so none may be used again.
		r.Close = true
		edit(r)
		res, err := http.DefaultClient.Do(r)
		k.must(err)
		defer res.Body.Close()
		return res.StatusCode
	}
	for name, test := range map[string]struct {
		edit func(*http.Request)
		want int
	}{
		"no key":          {func(r *http.Request) { r.Header.Del("Authorization") }, http.StatusUnauthorized},
		"a wrong key":     {func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+key+"x") }, http.StatusUnauthorized},
		"an empty key":    {func(r *http.Request) { r.Header.Set("Authorization", "Bearer ") }, http.StatusUnauthorized},
		"another scheme":  {func(r *http.Request) { r.Header.Set("Authorization", key) }, http.StatusUnauthorized},
		"a web page":      {func(r *http.Request) { r.Header.Set("Origin", "https://evil.test") }, http.StatusForbidden},
		"a hidden origin": {func(r *http.Request) { r.Header.Set("Origin", "null") }, http.StatusForbidden},
		"a foreign name":  {func(r *http.Request) { r.Host = "evil.test" }, http.StatusForbidden},
		"a local page":    {func(r *http.Request) { r.Header.Set("Origin", "http://localhost:3000") }, http.StatusForbidden},
		"the key":         {func(*http.Request) {}, http.StatusOK},
	} {
		if got := post(test.edit); got != test.want {
			t.Errorf("%s: got %d, want %d", name, got, test.want)
		}
	}

	k.must(k.AddKey("Second"))
	second, err := k.Key(2)
	k.must(err)
	withSecond := func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+second) }
	if first, other := post(func(*http.Request) {}), post(withSecond); first != http.StatusOK || other != http.StatusOK {
		t.Errorf("with two keys: got %d and %d", first, other)
	}
	k.must(k.DeleteKey(1))
	if first, other := post(func(*http.Request) {}), post(withSecond); first != http.StatusUnauthorized || other != http.StatusOK {
		t.Errorf("with the first deleted: got %d and %d", first, other)
	}
	if err := k.DeleteKey(2); err == nil {
		t.Error("the last key was deleted")
	}
	k.must(k.Turn(false))
	if _, err := http.Post(status.Address, "application/json", nil); err == nil {
		t.Error("it answers though it is off")
	}
}

func TestLooksAtWhatIsSaved(t *testing.T) {
	k := newKit(t)
	one := k.save("Orders", storage.Request{
		Name: "List", URL: "https://api.test/{{id}}?key=hidden-value", Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "typed-token"},
		Headers: []storage.Row{{Key: "X-Trace", Value: "typed-token"}}, Tests: "wa.test('ok', () => {})",
	})
	k.environment("Local", false, environment.Variable{Key: "id", Value: "7"}, environment.Variable{Key: "secret", Value: "hidden-value", Secret: true})
	k.environment("Live", true, environment.Variable{Key: "id", Value: "live-id"})
	k.on()

	text := k.ask("list_requests", args{}, nil) + k.ask("get_request", args{"path": one.Path}, nil) + k.ask("get_environment", args{"name": "local"}, nil)
	for _, want := range []string{one.Path, "{{id}}", "[secret]", `"typedByUser":true`, `"value":"7"`, `"hasValue":true`, "wa.test"} {
		if !strings.Contains(text, want) {
			t.Errorf("%s is not in %s", want, text)
		}
	}
	for _, secret := range []string{"typed-token", "hidden-value"} {
		if strings.Contains(text, secret) {
			t.Errorf("%s was given away in %s", secret, text)
		}
	}
	k.refused("get_environment", args{"name": "Live"}, "protected")
	for _, path := range []string{"../mcp.json", "/etc/passwd", "None/a.yaml", ""} {
		k.refused("get_request", args{"path": path}, "there is no request")
	}
	if !strings.Contains(k.ask("script_guide", args{}, nil), "wa.expect") {
		t.Error("the guide is empty")
	}
}

func TestStartsWithTheServersThatAreUsed(t *testing.T) {
	k := newKit(t)
	k.save("", storage.Request{Name: "a", URL: "{{base}}/a"})
	k.save("", storage.Request{Name: "b", URL: "https://b.test/b", Auth: storage.AuthOAuth2})
	k.save("", storage.Request{Name: "c", URL: "https://live.test/c"})
	k.environment("Local", false, environment.Variable{Key: "base", Value: "https://a.test:8443"})
	k.environment("Live", true, environment.Variable{Key: "base", Value: "https://live.test/v1"})
	k.on()
	status, err := k.Status()
	k.must(err)
	if got := strings.Join(status.Servers, " "); got != "https://a.test:8443 https://b.test localhost" {
		t.Errorf("got %s", got)
	}

	k.must(k.Disallow("https://b.test"))
	k.must(k.Turn(false))
	k.must(k.Turn(true))
	if status, err = k.Status(); err != nil || strings.Contains(strings.Join(status.Servers, " "), "b.test") {
		t.Errorf("a server came back: %v, %v", status.Servers, err)
	}
}

func TestNamesTheAgent(t *testing.T) {
	k := newKit(t).on()
	for _, test := range []struct{ name, title, want string }{
		{"some-agent", "", "Some Agent"},
		{"x", "My  Agent\nof mine", "My Agent of mine"},
		{"x", strings.Repeat("a", 90), strings.Repeat("a", 39) + "…"},
	} {
		k.agent = k.connect(test.name, test.title)
		k.ask("script_guide", args{}, nil)
		status, err := k.Status()
		k.must(err)
		if status.Last.Agent != test.want {
			t.Errorf("got %q, want %q", status.Last.Agent, test.want)
		}
	}
	for program, want := range map[string]string{"cursor/1.2 (x)": "Cursor", "Go-http-client/1.1": noName, "": noName} {
		r := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{}, Extra: &mcp.RequestExtra{Header: http.Header{"User-Agent": {program}}}}
		if got := nameOf(r); got != want {
			t.Errorf("%q: got %q, want %q", program, got, want)
		}
	}
}

func TestEnablingDoesNotTurnItOn(t *testing.T) {
	k := newKit(t)
	if err := k.Turn(true); err == nil {
		t.Error("it was turned on though it is disabled")
	}
	k.must(k.Enable(true))
	status, err := k.Status()
	k.must(err)
	if !status.Enabled || status.On || status.Started || len(status.Servers) == 0 {
		t.Errorf("once enabled: %+v", status)
	}
	key, err := k.Key(1)
	k.must(err)
	if key == "" {
		t.Error("there is no key to set up an agent with")
	}
	if _, err := http.Post(status.Address, "application/json", nil); err == nil {
		t.Error("it answers though it was not turned on")
	}

	// What the user chose before the first start stays.
	k.must(k.Allow("https://mine.test"))
	k.on()
	if status, err = k.Status(); err != nil || !status.On || !status.Started || !strings.Contains(strings.Join(status.Servers, " "), "https://mine.test") {
		t.Errorf("once on: %+v, %v", status, err)
	}

	k.must(k.Enable(false))
	if _, err := http.Post(status.Address, "application/json", nil); err == nil {
		t.Error("it answers though it is disabled")
	}
	k.must(k.Enable(true))
	after, err := k.Status()
	k.must(err)
	if after.On || after.Port != status.Port || strings.Join(after.Servers, " ") != strings.Join(status.Servers, " ") {
		t.Errorf("enabled again: %+v, before: %+v", after, status)
	}
	if kept, err := k.Key(1); err != nil || kept != key {
		t.Errorf("the key changed: %v", err)
	}
}

func TestATakenPortIsSaidAndHarmsNothing(t *testing.T) {
	k := newKit(t)
	status, err := k.Status()
	k.must(err)
	l, err := net.Listen("tcp", addressOf(status.Port))
	k.must(err)
	defer l.Close()
	k.must(k.Enable(true))
	k.must(k.Turn(true))
	if status, err = k.Status(); err != nil || !status.On || status.Problem == "" {
		t.Errorf("got %+v, %v", status, err)
	}
}

func TestStartsAsItWasLeft(t *testing.T) {
	k := newKit(t).on()
	k.must(k.close())
	again := New(k.app, k.store, k.changes, "test")
	again.emit = func(string, any) {}
	again.Start()
	defer again.close()
	k.ask("script_guide", args{}, nil)
}
