package requests

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
	"wayfare/internal/core/sending"
	"wayfare/internal/services/environments"
	"wayfare/internal/store/bodies"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

func TestCancellingIsNotAFailure(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer server.Close()
	defer close(release) // runs before the server closes

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)

	if _, err := New(nil, environments.New("", ""), nil, nil).send(ctx, "", "", engine.Request{URL: server.URL}, sending.Scripts{}); err != nil {
		t.Error(err)
	}
}

func TestSendsAnEnvironmentsVariables(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.URL.Path + " " + r.Header.Get("Authorization")
	}))
	defer server.Close()
	store := environment.Store{Dir: t.TempDir()}
	local, err := store.Create("Local")
	if err != nil {
		t.Fatal(err)
	}
	local.Variables = []environment.Variable{{Key: "base", Value: server.URL}, {Key: "token", Value: "abc"}}
	if err := store.Save(local); err != nil {
		t.Fatal(err)
	}
	s := New(nil, environments.New(store.Dir, ""), nil, nil)
	request := engine.Request{URL: "{{base}}/users", Token: "{{token}}"}

	if _, err := s.send(context.Background(), "", local.ID, request, sending.Scripts{}); err != nil || got != "/users Bearer abc" {
		t.Errorf("sent %q, %v", got, err)
	}
	got = ""
	sent, err := s.send(context.Background(), "", "", request, sending.Scripts{})
	if err != nil || got != "" || sent.Response.Failure == nil || sent.Response.Failure.Kind != engine.FailureVariable {
		t.Errorf("with no environment: sent %q, failure %v, %v", got, sent.Response.Failure, err)
	}
}

// scripted is a service with an environment, and a server that says what it was asked.
func scripted(t *testing.T) (s *RequestService, env environment.Environment, server *httptest.Server, asked *[]string) {
	t.Helper()
	asked = new([]string)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"from-server"}`))
	}))
	t.Cleanup(server.Close)
	store := environment.Store{Dir: t.TempDir()}
	env, err := store.Create("Local")
	if err != nil {
		t.Fatal(err)
	}
	env.Variables = []environment.Variable{{Key: "base", Value: server.URL}, {Key: "kept", Value: "1"}}
	if err := store.Save(env); err != nil {
		t.Fatal(err)
	}
	return New(nil, environments.New(store.Dir, ""), nil, nil), env, server, asked
}

func TestBeforeScriptFillsInVariables(t *testing.T) {
	s, env, _, asked := scripted(t)
	request := engine.Request{Method: "GET", URL: "{{base}}/users/{{id}}?by={{who}}"}
	scripts := sending.Scripts{Pre: `pm.variables.set('id', 7); pm.environment.set('who', 'me');`}

	sent, err := s.send(context.Background(), "c", env.ID, request, scripts)
	if err != nil || sent.Response.Failure != nil || sent.Pre == nil || sent.Pre.Error != "" {
		t.Fatalf("%+v, %v", sent, err)
	}
	if len(*asked) != 1 || (*asked)[0] != "/users/7?by=me" {
		t.Errorf("asked %q", *asked)
	}
	// the environment's variable was saved; the local one was not
	got, err := s.environments.Load(env.ID)
	if err != nil || got.Values()["who"] != "me" || got.Values()["kept"] != "1" || got.Values()["id"] != "" {
		t.Errorf("environment = %+v, %v", got.Variables, err)
	}
}

func TestAfterScriptReadsTheResponseAndSavesAToken(t *testing.T) {
	s, env, _, _ := scripted(t)
	scripts := sending.Scripts{Tests: `
		wa.test('has a token', () => pm.expect(pm.response.json().token).to.be.a('string'));
		wa.test('the url was filled in', () => pm.expect(pm.request.url.toString()).to.include('http://'));
		pm.environment.set('token', pm.response.json().token);
		pm.environment.unset('kept');
	`}
	sent, err := s.send(context.Background(), "c", env.ID, engine.Request{URL: "{{base}}/login"}, scripts)
	if err != nil || sent.Tests == nil || sent.Tests.Error != "" || len(sent.Tests.Tests) != 2 {
		t.Fatalf("%+v, %v", sent, err)
	}
	for _, test := range sent.Tests.Tests {
		if !test.Passed {
			t.Errorf("%+v", test)
		}
	}
	got, _ := s.environments.Load(env.ID)
	if got.Values()["token"] != "from-server" || got.Values()["base"] == "" {
		t.Errorf("environment = %+v", got.Variables)
	}
	if _, kept := got.Values()["kept"]; kept {
		t.Errorf("unset variable was kept: %+v", got.Variables)
	}
	if len(sent.Tests.Changes) != 2 {
		t.Errorf("changes = %+v", sent.Tests.Changes)
	}
}

func TestSendsAtOnceKeepEveryEnvironmentChange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	envs := environments.New(t.TempDir(), "")
	env, err := envs.Create("Local")
	if err != nil {
		t.Fatal(err)
	}
	s := New(nil, envs, nil, nil)

	// Each send sets its own variable. Without one lock around reading and
	// writing the file, one send's save writes over another's.
	const sends = 20
	var wg sync.WaitGroup
	for i := range sends {
		wg.Go(func() {
			scripts := sending.Scripts{Pre: fmt.Sprintf("pm.environment.set('v%d', 'set');", i)}
			sent, err := s.send(context.Background(), "c", env.ID, engine.Request{URL: server.URL}, scripts)
			if err != nil || sent.Pre == nil || sent.Pre.Error != "" {
				t.Errorf("send %d: %+v, %v", i, sent.Pre, err)
			}
		})
	}
	wg.Wait()

	got, err := envs.Load(env.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range sends {
		if got.Values()[fmt.Sprintf("v%d", i)] != "set" {
			t.Errorf("v%d was lost: %+v", i, got.Variables)
		}
	}
}

func TestScriptedVariablesWithoutAFileLastTheSession(t *testing.T) {
	s, env, _, asked := scripted(t)
	first := sending.Scripts{Pre: `pm.collectionVariables.set('page', '2'); pm.globals.set('who', 'everyone');`}
	if _, err := s.send(context.Background(), "c", env.ID, engine.Request{URL: "{{base}}/a"}, first); err != nil {
		t.Fatal(err)
	}
	// another request of the same collection, with no script
	if _, err := s.send(context.Background(), "c", env.ID, engine.Request{URL: "{{base}}/b?page={{page}}&who={{who}}"}, sending.Scripts{}); err != nil {
		t.Fatal(err)
	}
	// another collection has no page, but the same globals
	other, err := s.send(context.Background(), "d", env.ID, engine.Request{URL: "{{base}}/c?page={{page}}"}, sending.Scripts{})
	if err != nil || other.Response.Failure == nil || other.Response.Failure.Kind != engine.FailureVariable {
		t.Errorf("%+v, %v", other.Response.Failure, err)
	}
	if len(*asked) != 2 || (*asked)[1] != "/b?page=2&who=everyone" {
		t.Errorf("asked %q", *asked)
	}
	// none of it reached the environment's file
	got, _ := s.environments.Load(env.ID)
	if len(got.Variables) != 2 {
		t.Errorf("environment = %+v", got.Variables)
	}
}

func TestFailingBeforeScriptStopsTheSend(t *testing.T) {
	s, env, _, asked := scripted(t)
	scripts := sending.Scripts{Pre: `throw new Error('no good');`, Tests: `wa.test('x', () => {})`}
	sent, err := s.send(context.Background(), "c", env.ID, engine.Request{URL: "{{base}}/a"}, scripts)
	if err != nil || len(*asked) != 0 {
		t.Fatalf("asked %q, %v", *asked, err)
	}
	if sent.Response.Failure == nil || sent.Response.Failure.Message != "no good" || sent.Pre == nil || sent.Tests != nil {
		t.Errorf("%+v", sent)
	}
}

func TestCancellingStopsTheBeforeScriptAndKeepsNothing(t *testing.T) {
	s, env, _, asked := scripted(t)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	scripts := sending.Scripts{Pre: `pm.environment.set('half', 'done'); while (true) {}`}

	start := time.Now()
	sent, err := s.send(ctx, "c", env.ID, engine.Request{URL: "{{base}}/a"}, scripts)
	if took := time.Since(start); took > time.Second {
		t.Errorf("stopped after %s", took)
	}
	if err != nil || sent.Pre != nil || len(*asked) != 0 {
		t.Errorf("sent %+v, asked %q, %v", sent, *asked, err)
	}
	if got, _ := s.environments.Load(env.ID); got.Values()["half"] != "" {
		t.Errorf("a cancelled script's change was saved: %+v", got.Variables)
	}
}

func TestSettingAnEnvironmentVariableNeedsAnEnvironment(t *testing.T) {
	s, _, server, asked := scripted(t)
	scripts := sending.Scripts{Pre: `pm.environment.set('a', '1');`}
	sent, err := s.send(context.Background(), "c", "", engine.Request{URL: server.URL}, scripts)
	if err != nil || len(*asked) != 0 || sent.Response.Failure == nil || !strings.Contains(sent.Response.Failure.Message, "nowhere to save") {
		t.Errorf("asked %q, %+v, %v", *asked, sent, err)
	}
}

func TestTestsDoNotRunWithoutAResponse(t *testing.T) {
	s, env, _, _ := scripted(t)
	sent, err := s.send(context.Background(), "c", env.ID, engine.Request{URL: "{{missing}}"}, sending.Scripts{Tests: `wa.test('x', () => {})`})
	if err != nil || sent.Response.Failure == nil || sent.Tests != nil {
		t.Errorf("%+v, %v", sent, err)
	}
}

func TestExportsAndImportsScripts(t *testing.T) {
	request := storage.Request{
		Name: "Login", Method: "POST", URL: "{{base}}/login", Auth: storage.AuthBearer,
		Body:  storage.Body{Type: storage.BodyNone, Format: storage.RawText},
		Pre:   "pm.variables.set('a', 1);",
		Tests: "pm.test('ok', () => pm.response.to.be.ok);",
	}
	path := filepath.Join(t.TempDir(), "login.json")
	done, err := exportRequestTo(request, path)
	if err != nil || len(done.Notes) != 0 {
		t.Fatalf("%+v, %v", done, err)
	}
	// a script written for Wayfare does not run in Postman
	request.Tests = "wa.test('ok', () => {});"
	if done, err := exportRequestTo(request, filepath.Join(t.TempDir(), "wa.json")); err != nil || len(done.Notes) != 1 {
		t.Errorf("%+v, %v", done, err)
	}
	request.Tests = "pm.test('ok', () => pm.response.to.be.ok);"
	// the name matches, whatever the case; so does the only request in a file
	for _, name := range []string{"login", "Another name"} {
		got, err := importScriptsFrom(path, name)
		if err != nil || got.Request != "Login" || got.Scripts.Pre != request.Pre || got.Scripts.Tests != request.Tests {
			t.Errorf("%q: got %+v, %v", name, got, err)
		}
	}
}

func TestImportingScriptsFromAFileOfSeveralRequests(t *testing.T) {
	file := func(items string) string {
		path := filepath.Join(t.TempDir(), "c.json")
		data := `{"info":{"name":"c","schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[` + items + `]}`
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	one := func(name, test string) string {
		return `{"name":"` + name + `","event":[{"listen":"test","script":{"exec":["` + test + `"]}}],"request":{"method":"GET","url":"http://a.test"}}`
	}
	path := file(one("A", "a();") + "," + one("B", "b();") + `,{"name":"C","request":{"method":"GET","url":"http://a.test"}}`)

	if got, err := importScriptsFrom(path, "b"); err != nil || got.Scripts.Tests != "b();" {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := importScriptsFrom(path, "Z"); err == nil || !strings.Contains(err.Error(), "A, B, C") {
		t.Errorf("no match: %v", err)
	}
	if _, err := importScriptsFrom(path, "C"); err == nil || !strings.Contains(err.Error(), "no scripts") {
		t.Errorf("no scripts: %v", err)
	}
	if _, err := importScriptsFrom(file(""), "x"); err == nil {
		t.Errorf("an empty file")
	}
}

func TestListsAndClearsScriptVariables(t *testing.T) {
	s, env, _, _ := scripted(t)
	scripts := sending.Scripts{Pre: `wa.collectionVariables.set('b', '2'); wa.collectionVariables.set('a', '1'); wa.globals.set('g', 'x');`}
	if _, err := s.send(context.Background(), "c", env.ID, engine.Request{URL: "{{base}}/a"}, scripts); err != nil {
		t.Fatal(err)
	}
	got := s.ScriptVariables("c")
	if len(got.Collection) != 2 || got.Collection[0].Name != "a" || got.Collection[1].Value != "2" || len(got.Globals) != 1 {
		t.Errorf("got %+v", got)
	}
	if other := s.ScriptVariables("d"); len(other.Collection) != 0 || len(other.Globals) != 1 || other.Collection == nil {
		t.Errorf("another collection: %+v", other)
	}
	if err := s.ClearScriptVariables(script.ScopeCollection, "c"); err != nil {
		t.Fatal(err)
	}
	if got := s.ScriptVariables("c"); len(got.Collection) != 0 || len(got.Globals) != 1 {
		t.Errorf("after clearing the collection's: %+v", got)
	}
	if err := s.ClearScriptVariables(script.ScopeGlobals, ""); err != nil || len(s.ScriptVariables("c").Globals) != 0 {
		t.Errorf("after clearing the globals: %v", err)
	}
	if err := s.ClearScriptVariables(script.ScopeEnvironment, "c"); err == nil {
		t.Errorf("the environment is not kept in memory")
	}
}

func TestEditsScriptVariables(t *testing.T) {
	s := New(nil, environments.New("", ""), nil, nil)
	edited := []ScriptVariable{{"b", "2"}, {" a ", "1"}, {"", "no name"}, {"b", "3"}}
	if err := s.SetScriptVariables(script.ScopeCollection, "c", edited); err != nil {
		t.Fatal(err)
	}
	got := s.ScriptVariables("c").Collection
	if len(got) != 2 || got[0] != (ScriptVariable{"a", "1"}) || got[1] != (ScriptVariable{"b", "3"}) {
		t.Errorf("got %+v", got)
	}
	// a script sees what was edited
	scopes := s.Scopes("c", environment.Environment{})
	if scopes.Collection["a"] != "1" {
		t.Errorf("scopes = %+v", scopes)
	}
	if err := s.SetScriptVariables(script.ScopeGlobals, "", []ScriptVariable{{"g", "x"}}); err != nil || len(s.ScriptVariables("other").Globals) != 1 {
		t.Errorf("globals: %v", err)
	}
	// an empty list empties it
	if err := s.SetScriptVariables(script.ScopeCollection, "c", nil); err != nil || len(s.ScriptVariables("c").Collection) != 0 {
		t.Errorf("emptied: %v", err)
	}
	if err := s.SetScriptVariables(script.ScopeEnvironment, "c", nil); err == nil {
		t.Errorf("the environment is not kept in memory")
	}
	if err := s.SetScriptVariables(script.ScopeGlobals, "", []ScriptVariable{{"big", strings.Repeat("x", script.MaxValue+1)}}); err == nil {
		t.Errorf("a value over the limit")
	}
}

func TestARunCarriesVariablesWithoutKeepingThem(t *testing.T) {
	s, env, _, asked := scripted(t)
	scopes := s.Scopes("c", env)
	login := sending.Scripts{Tests: `pm.environment.set('token', pm.response.json().token); pm.collectionVariables.set('page', '3');`}
	if _, err := s.Execute(context.Background(), "c", env, engine.Request{URL: "{{base}}/login"}, login, &scopes, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Execute(context.Background(), "c", env, engine.Request{URL: "{{base}}/me?t={{token}}&page={{page}}"}, sending.Scripts{}, &scopes, false); err != nil {
		t.Fatal(err)
	}
	if len(*asked) != 2 || (*asked)[1] != "/me?t=from-server&page=3" {
		t.Errorf("asked %q", *asked)
	}
	got, _ := s.environments.Load(env.ID)
	if _, kept := got.Values()["token"]; kept {
		t.Errorf("environment = %+v", got.Variables)
	}
	if vars := s.ScriptVariables("c"); len(vars.Collection) != 0 {
		t.Errorf("collection variables = %+v", vars.Collection)
	}
}

func TestAScriptReadsTheWholeOfALargeBody(t *testing.T) {
	// a JSON body longer than the start that Body holds
	large := `{"items":"` + strings.Repeat("x", engine.PreviewBytes) + `","last":true}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(large))
	}))
	defer server.Close()
	kept := bodies.New(t.TempDir())
	s := New(nil, environments.New("", ""), kept, nil)

	sent, err := s.send(context.Background(), "c", "", engine.Request{Method: "GET", URL: server.URL},
		sending.Scripts{Tests: `wa.test('the end of the body', () => wa.expect(wa.response.json().last).to.equal(true));`})
	if err != nil || sent.Response.Shown >= sent.Response.Size {
		t.Fatalf("%v, shown %d of %d", err, sent.Response.Shown, sent.Response.Size)
	}
	if sent.Tests.Error != "" || len(sent.Tests.Tests) != 1 || !sent.Tests.Tests[0].Passed {
		t.Errorf("tests %+v", sent.Tests)
	}
	if _, err := kept.Get(sent.Response.BodyID); err != nil {
		t.Errorf("the body is not kept for the screen: %v", err)
	}
}

// The secrets typed in a tab are in no file, so they come with the request.
func TestSendsATabsRequestWithItsTypedSecretAndScripts(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Method + " " + r.URL.Path + " " + r.Header.Get("Authorization") + " " + r.Header.Get("Content-Type")
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	}))
	defer server.Close()
	s := New(nil, environments.New("", ""), nil, nil)
	request := storage.Request{
		Method: "POST", URL: server.URL + "/{{id}}", Body: storage.Body{Type: storage.BodyJSON, Text: "{}"},
		Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "typed"},
		Pre: `wa.variables.set('id', 7)`, Tests: `wa.test('is a redirect', () => wa.expect(wa.response.status).to.equal(302))`,
	}

	sent, err := s.Send(context.Background(), "c", "", request, SendOptions{NoRedirects: true})
	if err != nil || got != "POST /7 Bearer typed application/json" {
		t.Errorf("sent %q, %v", got, err)
	}
	if sent.Tests == nil || len(sent.Tests.Tests) != 1 || !sent.Tests.Tests[0].Passed {
		t.Errorf("tests %+v", sent.Tests)
	}
	command, err := s.FormatCurl(context.Background(), "", request, SendOptions{SkipVerify: true})
	if err != nil || !strings.Contains(command, "Bearer typed") || !strings.Contains(command, "--insecure") {
		t.Errorf("curl %s, %v", command, err)
	}
}
