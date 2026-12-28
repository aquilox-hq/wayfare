package agents

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
	"wayfare/internal/core/sending"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// echo is a server that gives back all it was sent, and counts the calls.
func echo(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	calls := new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		switch r.URL.Path {
		case "/away":
			http.Redirect(w, r, r.URL.Query().Get("to"), http.StatusFound)
			return
		case "/long":
			_, _ = io.WriteString(w, `{"text":"`+strings.Repeat("é", 150<<10)+`","last":"hidden-value"}`)
			return
		case "/slow":
			select {
			case <-r.Context().Done():
			case <-time.After(20 * time.Second):
			}
			return
		case "/picture":
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n0000"))
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "cookie-value"})
		body, _ := io.ReadAll(r.Body)
		fmt.Fprintln(w, r.Method, r.URL.String(), r.Header, string(body))
	}))
	t.Cleanup(server.Close)
	return server, calls
}

// byName is the address of a test server by the name localhost, which is on the list.
func byName(server *httptest.Server) string {
	return strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
}

func TestSendsASavedRequest(t *testing.T) {
	server, _ := echo(t)
	k := newKit(t)
	k.use(k.environment("Local", false, environment.Variable{Key: "base", Value: byName(server)}, environment.Variable{Key: "id", Value: "7"}))
	one := k.save("", storage.Request{Name: "Get", URL: "{{base}}/items/{{id}}", Tests: `wa.environment.set('seen', '1'); wa.test('ok', () => wa.expect(wa.response.status).to.equal(200)); wa.test('bad', () => wa.expect(1).to.equal(2))`})
	k.on()
	var out sendOut
	k.ask("send_request", args{"path": one.Path}, &out)
	if out.Status != 200 || !strings.Contains(out.Body, "/items/7") || len(out.Tests) != 2 || !out.Tests[0].Passed || out.Tests[1].Error == "" || len(out.Changed) != 1 {
		t.Errorf("got %+v", out)
	}
	if text := k.ask("list_history", args{"collection": one.Collection}, nil); !strings.Contains(text, "{{base}}/items/{{id}}") {
		t.Errorf("the history has %s", text)
	}
	if text := k.ask("get_environment", args{"name": "Local"}, nil); !strings.Contains(text, "seen") {
		t.Errorf("the script's variable was not kept: %s", text)
	}
}

func TestNoSecretComesBack(t *testing.T) {
	server, _ := echo(t)
	k := newKit(t)
	k.use(k.environment("Local", false, environment.Variable{Key: "secret", Value: "hidden/va lue", Secret: true}, environment.Variable{Key: "user", Value: "ann"}))
	k.save("", storage.Request{Name: "Typed", URL: byName(server), Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "typed-token"}})
	basic := k.save("", storage.Request{Name: "Basic", URL: byName(server), Auth: storage.AuthBasic, Basic: engine.BasicAuth{Username: "ann", Password: "typed-password"}})
	collection := basic.Collection
	k.on()
	encoded := base64.StdEncoding.EncodeToString([]byte("ann:hidden/va lue"))
	secrets := []string{"hidden/va", "hidden%2Fva", "typed-token", "typed-password", "cookie-value", encoded, base64.StdEncoding.EncodeToString([]byte("ann:typed-password"))}

	sent := func(what string, in args) {
		t.Helper()
		var out sendOut
		text := k.ask("send_request", in, &out)
		if out.Response != "" {
			text += k.ask("read_response", args{"response": out.Response}, nil)
		}
		if out.Status != 200 && out.Failure == "" {
			t.Errorf("%s: got %s", what, text)
		}
		for _, secret := range secrets {
			if strings.Contains(text, secret) {
				t.Errorf("%s gave %q away: %s", what, secret, text)
			}
		}
	}
	unsaved := func(r args) args { return args{"collection": collection, "request": r} }
	at := byName(server)
	sent("a typed password", args{"path": basic.Path})
	sent("an address", unsaved(args{"url": at + "/?key={{secret}}"}))
	sent("a header", unsaved(args{"url": at, "headers": []args{{"name": "X-Key", "value": "{{secret}}"}}}))
	sent("a body", unsaved(args{"url": at, "method": "POST", "body": args{"type": "json", "text": `{"a":"{{secret}}"}`}}))
	sent("a form", unsaved(args{"url": at, "method": "POST", "body": args{"type": "urlencoded", "fields": []args{{"name": "a", "value": "{{secret}}"}}}}))
	sent("Basic auth", unsaved(args{"url": at, "signIn": args{"type": "basic", "username": "{{user}}", "password": "{{secret}}"}}))
	sent("a cookie of the session", unsaved(args{"url": at}))
	sent("a script's log and error", unsaved(args{"url": at, "beforeScript": "console.log(wa.environment.get('secret'));", "testsScript": "wa.test('x' + wa.environment.get('secret'), () => { throw new Error(wa.environment.get('secret')) }); throw new Error(wa.environment.get('secret'))"}))
	sent("a server that does not answer", unsaved(args{"url": "http://localhost:1/{{secret}}"}))
	// The script moves the secret into a variable that is not one.
	sent("a copied variable", unsaved(args{"url": at + "/{{copy}}", "beforeScript": "wa.environment.set('copy', wa.environment.get('secret'))"}))
	if text := k.ask("get_environment", args{"name": "Local"}, nil); strings.Contains(text, "hidden/va") {
		t.Errorf("the copy was given away: %s", text)
	}
	k.refused("send_request", unsaved(args{"url": at, "signIn": args{"type": "bearer", "token": "abc"}}), "variable")
}

func TestSendsOnlyWhereItMay(t *testing.T) {
	server, calls := echo(t)
	k := newKit(t)
	k.use(k.environment("Local", false, environment.Variable{Key: "base", Value: server.URL}))
	collection := k.save("", storage.Request{Name: "a", URL: byName(server)}).Collection
	k.on()
	// localhost is on the list, so a server that is not needs another name.
	stranger := "http://stranger.test"
	send := func(r args) sendOut {
		t.Helper()
		var out sendOut
		k.ask("send_request", args{"collection": collection, "request": r}, &out)
		return out
	}
	here := byName(server)
	for name, r := range map[string]args{
		"its address":      {"url": stranger},
		"a user before it": {"url": "http://localhost@stranger.test/"},
		"a variable":       {"url": "{{to}}/x", "beforeScript": "wa.variables.set('to', '" + stranger + "')"},
		"a redirect":       {"url": here + "/away?to=" + url.QueryEscape(stranger)},
		"a token's address": {"url": here, "signIn": args{
			"type": "oauth2", "tokenUrl": stranger + "/token", "clientId": "a", "clientSecret": "{{base}}",
		}},
	} {
		if out := send(r); out.Status != 0 || !strings.Contains(out.Failure, stranger) {
			t.Errorf("%s: got %+v", name, out)
		}
	}
	status, err := k.Status()
	k.must(err)
	if strings.Join(status.Asked, " ") != stranger {
		t.Errorf("asked for %v", status.Asked)
	}

	k.must(k.Disallow(agentrules.LocalServer))
	before := calls.Load()
	if out := send(args{"url": here}); out.Failure == "" || calls.Load() != before {
		t.Errorf("localhost was taken off the list, but: %+v", out)
	}
	k.must(k.Allow(here))
	if out := send(args{"url": here}); out.Status != 200 {
		t.Errorf("after Allow: %+v", out)
	}
}

func TestLeavesProtectedServersAlone(t *testing.T) {
	server, calls := echo(t)
	k := newKit(t)
	live := k.environment("Live", true, environment.Variable{Key: "base", Value: byName(server) + "/v1"})
	k.environment("Local", false, environment.Variable{Key: "base", Value: byName(server)})
	one := k.save("", storage.Request{Name: "a", URL: "{{base}}"})
	k.on()
	k.must(k.Allow(byName(server)))
	k.refused("send_request", args{"path": one.Path, "environment": "Live"}, "protected")
	for _, env := range []string{"Local", ""} {
		var out sendOut
		k.ask("send_request", args{"collection": one.Collection, "environment": env, "request": args{"url": byName(server)}}, &out)
		if !strings.Contains(out.Failure, "protected") {
			t.Errorf("with %q: got %+v", env, out)
		}
	}
	var out sendOut
	k.ask("send_request", args{"collection": one.Collection, "request": args{"url": server.URL}}, &out)
	if !strings.Contains(out.Failure, "protected") {
		t.Errorf("by its other name, %s: got %+v", server.URL, out)
	}
	k.use(live)
	k.refused("send_request", args{"path": one.Path}, "protected")
	if calls.Load() != 0 {
		t.Errorf("the protected server was called %d times", calls.Load())
	}
}

func TestReadsTheRestOfAResponse(t *testing.T) {
	server, _ := echo(t)
	k := newKit(t)
	k.environment("Local", false, environment.Variable{Key: "secret", Value: "hidden-value", Secret: true})
	collection := k.save("", storage.Request{Name: "a", URL: byName(server)}).Collection
	k.on()
	send := func(path string) (out sendOut) {
		k.ask("send_request", args{"collection": collection, "request": args{"url": byName(server) + path}}, &out)
		return out
	}
	long := send("/long")
	if !long.More || len(long.Body) > maxText {
		t.Fatalf("got %d bytes, more: %v", len(long.Body), long.More)
	}
	whole, next := "", 0
	for {
		var page readOut
		k.ask("read_response", args{"response": long.Response, "offset": next}, &page)
		whole += page.Text
		if next = page.Next; next == 0 {
			break
		}
	}
	if want := `{"text":"` + strings.Repeat("é", 150<<10) + `","last":"[secret]"}`; whole != want {
		t.Errorf("got %d bytes, want %d", len(whole), len(want))
	}
	if text := k.ask("read_response", args{"response": long.Response, "jsonPath": "$.last"}, nil); !strings.Contains(text, "[secret]") {
		t.Errorf("got %s", text)
	}
	picture := send("/picture")
	if picture.Body != "" || picture.Kind != "image" {
		t.Errorf("got %+v", picture)
	}
	k.refused("read_response", args{"response": picture.Response}, "not text")
	k.refused("read_response", args{"response": "another"}, "no longer kept")
	for range maxBodies {
		send("/")
	}
	k.refused("read_response", args{"response": long.Response}, "no longer kept")
}

func TestStopsAtTheLimitOfAnHour(t *testing.T) {
	server, calls := echo(t)
	k := newKit(t)
	one := k.save("", storage.Request{Name: "a", URL: byName(server)})
	k.on()
	k.must(k.limit.Take(time.Now(), agentrules.MaxPerHour))
	k.refused("send_request", args{"path": one.Path}, "in an hour")
	if calls.Load() != 0 {
		t.Error("it was sent")
	}
	k.AllowMore()
	k.ask("send_request", args{"path": one.Path}, nil)
}

func TestNamesNoFile(t *testing.T) {
	k := newKit(t)
	collection := k.save("", storage.Request{Name: "a", URL: "http://localhost"}).Collection
	k.on()
	for _, body := range []args{
		{"type": "binary", "file": "/etc/passwd"},
		{"type": "multipart", "fields": []args{{"name": "f", "value": "/etc/passwd", "file": true}}},
	} {
		k.refused("send_request", args{"collection": collection, "request": args{"url": "http://localhost", "body": body}}, "only the user can choose a file")
	}
}

// waitFor waits until a call is at work.
func (k *kit) waitFor(what string) Activity {
	k.t.Helper()
	for range 200 {
		status, err := k.Status()
		k.must(err)
		if len(status.Active) == 1 && strings.Contains(status.Active[0].On, what) {
			return status.Active[0]
		}
		time.Sleep(20 * time.Millisecond)
	}
	k.t.Fatal("no call is at work")
	return Activity{}
}

func TestStopEndsASend(t *testing.T) {
	server, calls := echo(t)
	k := newKit(t)
	one := k.save("", storage.Request{Name: "Slow", URL: byName(server) + "/slow"})
	k.on()
	for name, stop := range map[string]func(Activity){
		"Stop":       func(a Activity) { k.Stop(a.ID) },
		"turned off": func(Activity) { k.must(k.Turn(false)) },
		"disabled":   func(Activity) { k.must(k.Enable(false)) },
	} {
		ended := make(chan string, 1)
		before := calls.Load()
		go func() { text, _ := k.try("send_request", args{"path": one.Path}); ended <- text }()
		active := k.waitFor("Slow")
		for calls.Load() == before {
			time.Sleep(5 * time.Millisecond)
		}
		if active.Agent != "Some Agent" {
			t.Errorf("%s: the agent is %q", name, active.Agent)
		}
		stop(active)
		select {
		case <-ended:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the send went on", name)
		}
		if name != "Stop" {
			k.on()
		}
	}
}

func TestTheConsoleNamesTheAgent(t *testing.T) {
	server, _ := echo(t)
	k := newKit(t)
	one := k.save("", storage.Request{Name: "List", URL: byName(server)})
	k.on()
	k.ask("send_request", args{"path": one.Path}, nil)
	k.ask("run_collection", args{"collection": one.Collection}, nil)
	_, err := k.app.Requests.Execute(t.Context(), one.Collection, environment.Environment{}, engine.Request{Method: "GET", URL: byName(server)}, sending.Scripts{}, &script.Scopes{}, false)
	k.must(err)
	if want := []string{"Some Agent", "Some Agent", ""}; !slices.Equal(k.console, want) {
		t.Errorf("got %q, want %q", k.console, want)
	}
}

func TestTheUserAllowsMoreAndSeesHowMany(t *testing.T) {
	k := newKit(t)
	k.must(k.limit.Take(time.Now(), 30))
	k.must(k.limit.Take(time.Now().Add(-2*time.Hour), 1))
	status, err := k.Status()
	k.must(err)
	if status.Sent != 30 || status.MaxSent != agentrules.MaxPerHour {
		t.Errorf("got %d of %d", status.Sent, status.MaxSent)
	}
	k.AllowMore()
	if status, err = k.Status(); err != nil || status.Sent != 0 {
		t.Errorf("got %d after more were allowed (%v)", status.Sent, err)
	}
}
