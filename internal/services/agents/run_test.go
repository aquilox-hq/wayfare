package agents

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

func TestRunsACollection(t *testing.T) {
	server, calls := echo(t)
	k := newKit(t)
	k.use(k.environment("Local", false, environment.Variable{Key: "base", Value: byName(server)}, environment.Variable{Key: "token", Secret: true}))
	login := k.save("", storage.Request{Name: "1 Login", URL: "{{base}}/login", Tests: "wa.environment.set('token', 'fresh-token')"})
	k.save("", storage.Request{Name: "2 Use", URL: "{{base}}/use?t={{token}}", Tests: "wa.test('says ' + wa.environment.get('token'), () => wa.expect(wa.response.body).to.include('nothing'))"})
	k.save("Away", storage.Request{Name: "3 Away", URL: "http://stranger.test"})
	k.on()
	k.must(k.Disallow("http://stranger.test")) // It was on the list, as a saved request uses it.

	var out ranOut
	text := k.ask("run_collection", args{"collection": login.Collection}, &out)
	if out.Passed != 1 || out.Failed != 2 || out.Number != 1 || len(out.Failures) != 2 || calls.Load() != 2 {
		t.Fatalf("got %s after %d calls", text, calls.Load())
	}
	if !strings.Contains(out.Failures[1].Failure, "http://stranger.test") {
		t.Errorf("the refused server is not named: %+v", out.Failures[1])
	}
	text += k.ask("get_run", args{"collection": login.Collection, "number": 1, "failedOnly": true}, nil)
	if strings.Contains(text, "fresh-token") {
		t.Errorf("a token that a script set was given away: %s", text)
	}
	if text := k.ask("list_history", args{"collection": login.Collection}, nil); strings.Count(text, `"name"`) != 3 {
		t.Errorf("the history has %s", text)
	}

	k.ask("run_collection", args{"collection": login.Collection, "paths": []string{login.Path}, "iterations": 3}, &out)
	if out.Passed != 3 || out.Failed != 0 {
		t.Errorf("one request three times: %+v", out)
	}
	k.refused("run_collection", args{"collection": login.Collection, "paths": []string{"../x"}}, "no request")
	k.refused("run_collection", args{"collection": login.Collection, "iterations": 1 << 62}, "from 1 to 1000")
	k.refused("run_collection", args{"collection": "None"}, "no collection")
	k.refused("run_collection", args{"collection": ""}, "name the collection")
	k.must(k.limit.Take(time.Now(), agentrules.MaxPerHour-10))
	k.refused("run_collection", args{"collection": login.Collection, "iterations": 4}, "in an hour")
}

func TestCountsOnlyWhatARunSends(t *testing.T) {
	server, calls := echo(t)
	k := newKit(t)
	one := k.save("", storage.Request{Name: "a", URL: byName(server), Tests: "wa.test('no', () => { throw new Error('x'); })"})
	k.on()
	k.refused("run_collection", args{"collection": one.Collection, "iterations": 5000}, "from 1 to 1000")
	k.ask("run_collection", args{"collection": one.Collection, "iterations": 1000, "stopOnFailure": true}, nil)
	status, err := k.Status()
	k.must(err)
	if status.Sent != 1 || calls.Load() != 1 {
		t.Errorf("sent %d, counted %d", calls.Load(), status.Sent)
	}
}

func TestSaysHowFarARunIsAndStopsIt(t *testing.T) {
	server, calls := echo(t)
	k := newKit(t)
	k.save("", storage.Request{Name: "1 Fast", URL: byName(server)})
	slow := k.save("", storage.Request{Name: "2 Slow", URL: byName(server) + "/slow"})
	k.on()
	var said atomic.Int32
	key, err := k.Key(1)
	k.must(err)
	status, err := k.Status()
	k.must(err)
	client := mcp.NewClient(&mcp.Implementation{Name: "a", Version: "1"}, &mcp.ClientOptions{
		ProgressNotificationHandler: func(_ context.Context, r *mcp.ProgressNotificationClientRequest) {
			if r.Params.Total == 2 {
				said.Add(1)
			}
		},
	})
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: status.Address, HTTPClient: &http.Client{Transport: withKey{key: key}}}, nil)
	k.must(err)
	defer session.Close()

	params := &mcp.CallToolParams{Name: "run_collection", Arguments: args{"collection": slow.Collection}}
	params.SetProgressToken("p")
	ended := make(chan struct{})
	go func() { _, _ = session.CallTool(context.Background(), params); close(ended) }()
	k.waitFor(slow.Collection)
	for calls.Load() < 2 {
		time.Sleep(5 * time.Millisecond)
	}
	if status, err = k.Status(); err != nil || len(status.Active) != 1 || status.Active[0].Done != 1 || status.Active[0].Total != 2 {
		t.Fatalf("got %+v, %v", status.Active, err)
	}
	k.Stop(status.Active[0].ID)
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the run went on")
	}
	if said.Load() == 0 {
		t.Error("the agent was not told how far it was")
	}
	kept, err := k.app.Runs.Runs(slow.Collection)
	if err != nil || len(kept) != 1 || !kept[0].Summary.Stopped {
		t.Errorf("the stopped run is not kept: %+v, %v", kept, err)
	}
}

func TestATokenMissingIsWarnedOf(t *testing.T) {
	k := newKit(t)
	one := k.save("", storage.Request{Name: "a", URL: "http://localhost:1", Auth: storage.AuthBearer})
	k.on()
	k.refused("send_request", args{"path": one.Path}, "has none")
	if text := k.ask("run_collection", args{"collection": one.Collection}, nil); !strings.Contains(text, "warnings") {
		t.Errorf("got %s", text)
	}
}

func TestDeletingAKeyStopsOnlyItsAgents(t *testing.T) {
	server, _ := echo(t)
	k := newKit(t)
	slow := k.save("", storage.Request{Name: "Slow", URL: byName(server) + "/slow"})
	k.on()
	k.must(k.AddKey("Second"))
	ended := make(chan bool, 1)
	go func() {
		_, failed := k.try("run_collection", args{"collection": slow.Collection})
		ended <- failed
	}()
	k.waitFor(slow.Collection)
	status, err := k.Status()
	k.must(err)
	if status.Active[0].Key != 1 {
		t.Errorf("the call came with key %d", status.Active[0].Key)
	}
	k.must(k.DeleteKey(2))
	select {
	case <-ended:
		t.Fatal("deleting another key stopped it")
	case <-time.After(100 * time.Millisecond):
	}
	k.must(k.AddKey("Second"))
	k.must(k.DeleteKey(1))
	select {
	case failed := <-ended:
		if !failed {
			t.Error("the call went well with its key deleted")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the call went on")
	}
}
