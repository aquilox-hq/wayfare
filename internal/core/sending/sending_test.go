package sending

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wayfare/internal/core/cookies"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
)

// echo is a server that answers with the address it was asked for.
func echo(t *testing.T) (server *httptest.Server, asked *[]string) {
	t.Helper()
	asked = new([]string)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RequestURI())
		_, _ = w.Write([]byte(r.URL.RequestURI()))
	}))
	t.Cleanup(server.Close)
	return server, asked
}

func variables(environment map[string]string) *script.Scopes {
	scopes := new(script.Memory).Scopes("Shop", environment)
	return &scopes
}

func TestVariablesPassFromOneSendToTheNext(t *testing.T) {
	server, asked := echo(t)
	c := Client{Jars: &cookies.Jars{}}
	changed := 0
	with := Context{
		Collection: "Shop", HasEnvironment: true, Scopes: variables(map[string]string{"base": server.URL}),
		Changed: func(*script.Result) { changed++ },
	}

	login := Scripts{Tests: `wa.environment.set('token', wa.response.text().slice(1)); wa.variables.set('once', 'gone');`}
	if _, _, err := c.Send(context.Background(), engine.Request{URL: "{{base}}/abc"}, login, with); err != nil {
		t.Fatal(err)
	}
	sent, filled, err := c.Send(context.Background(), engine.Request{URL: "{{base}}/me?t={{token}}"}, Scripts{}, with)
	if err != nil || sent.Response.Failure != nil {
		t.Fatalf("%v, %v", err, sent.Response.Failure)
	}
	if got := strings.Join(*asked, " "); got != "/abc /me?t=abc" {
		t.Errorf("asked %s", got)
	}
	if filled.URL != server.URL+"/me?t=abc" {
		t.Errorf("the request as sent has the URL %s", filled.URL)
	}
	if with.Scopes.Merged()["once"] != "" {
		t.Error("a local variable outlived its send")
	}
	if changed != 1 {
		t.Errorf("told of %d scripts, not 1", changed)
	}
}

func TestAFailingBeforeScriptStopsTheSend(t *testing.T) {
	server, asked := echo(t)
	c := Client{Jars: &cookies.Jars{}}
	request := engine.Request{URL: server.URL + "/{{id}}"}
	sent, given, err := c.Send(context.Background(), request, Scripts{Pre: `throw new Error('no good')`, Tests: `wa.test('x', () => {})`},
		Context{Collection: "Shop", Scopes: variables(nil)})
	if err != nil || sent.Response.Failure == nil || !strings.Contains(sent.Response.Failure.Message, "no good") {
		t.Errorf("%+v, %v", sent.Response.Failure, err)
	}
	if len(*asked) != 0 || sent.Tests != nil || given.URL != request.URL {
		t.Errorf("asked %q, tests %+v, request %s", *asked, sent.Tests, given.URL)
	}
}

func TestACancelledScriptKeepsNothing(t *testing.T) {
	server, asked := echo(t)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	c := Client{Jars: &cookies.Jars{}}
	sent, _, err := c.Send(ctx, engine.Request{URL: server.URL}, Scripts{Pre: `wa.globals.set('a', '1'); while (true) {}`},
		Context{Collection: "Shop", Scopes: variables(nil), Changed: func(*script.Result) { t.Error("told of a cancelled script") }})
	if err != nil || sent.Pre != nil || len(*asked) != 0 {
		t.Errorf("sent %+v, asked %q, %v", sent, *asked, err)
	}
}
