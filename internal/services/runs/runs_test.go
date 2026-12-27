package runs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/runner"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/requests"
	"wayfare/internal/store/environment"
	runlog "wayfare/internal/store/runs"
	"wayfare/internal/store/storage"
)

// scripted is a request service with an environment, and a server that says
// what it was asked.
func scripted(t *testing.T) (s *requests.RequestService, env environment.Environment, server *httptest.Server, asked *[]string) {
	t.Helper()
	asked = new([]string)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"from-server"}`))
	}))
	t.Cleanup(server.Close)
	envs := environments.New(t.TempDir(), "")
	env, err := envs.Create("Local")
	if err != nil {
		t.Fatal(err)
	}
	env.Variables = []environment.Variable{{Key: "base", Value: server.URL}, {Key: "kept", Value: "1"}}
	if err := envs.Save(env); err != nil {
		t.Fatal(err)
	}
	return requests.New(nil, envs, nil, nil), env, server, asked
}

func TestRunsAPlanAndPushesItsSteps(t *testing.T) {
	svc, env, server, asked := scripted(t)
	var pushed []RunStep
	s := &RunService{requests: svc, store: runlog.Store{Dir: t.TempDir()}, emit: func(step RunStep) { pushed = append(pushed, step) }}
	plan := runner.Plan{Iterations: 1, Items: []runner.Item{
		{Name: "login", Request: engine.Request{URL: "{{base}}/login"}, Tests: `
			wa.test('has a token', () => pm.expect(pm.response.json().token).to.be.a('string'));
			pm.environment.set('token', pm.response.json().token);`},
		{Name: "me", Request: engine.Request{URL: "{{base}}/me?t={{token}}"}, Tests: `wa.test('fails', () => pm.expect(1).to.equal(2));`},
	}}

	finished, err := s.start(context.Background(), 7, "", plan, RunOptions{Collection: "c", Environment: env.ID})
	if err != nil {
		t.Fatal(err)
	}
	summary := finished.Summary
	if finished.Number != 1 || finished.Problem != "" {
		t.Errorf("finished %+v", finished)
	}
	if kept, err := s.Runs("c"); err != nil || len(kept) != 1 || kept[0].Steps[1].Name != "me" || kept[0].Environment != "Local" || len(kept[0].Steps[1].Tests) != 1 {
		t.Errorf("kept %+v, %v", kept, err)
	}
	if err := s.ClearRuns("c"); err != nil {
		t.Fatal(err)
	}
	if kept, err := s.Runs("c"); err != nil || len(kept) != 0 {
		t.Errorf("after clearing: %d runs, %v", len(kept), err)
	}
	if summary.Passed != 1 || summary.Failed != 1 || summary.TestsPassed != 1 || summary.TestsFailed != 1 {
		t.Errorf("summary %+v", summary)
	}
	if len(*asked) != 2 || (*asked)[1] != "/me?t=from-server" {
		t.Errorf("asked %q", *asked)
	}
	if len(pushed) != 4 {
		t.Fatalf("pushed %+v", pushed)
	}
	if sending := pushed[2]; sending.Run != 7 || sending.Step.State != runner.Sending || sending.URL != server.URL+"/me?t=from-server" {
		t.Errorf("sending %+v", sending)
	}
	// responses not kept: status and size, but no body
	if done := pushed[1].Step.Outcome; done == nil || done.Response.Status != 200 || done.Response.Body != "" || done.Response.Size == 0 {
		t.Errorf("first outcome %+v", done)
	}
	// variables not kept
	if got, _ := svc.Environment(env.ID); got.Values()["token"] != "" {
		t.Errorf("environment = %+v", got.Variables)
	}
}

func TestARunIsCheckedBeforeItStarts(t *testing.T) {
	s := &RunService{requests: requests.New(nil, environments.New("", ""), nil, nil), emit: func(RunStep) { t.Error("pushed a step") }}
	if _, err := s.start(context.Background(), 1, "", runner.Plan{Iterations: 1}, RunOptions{}); err == nil {
		t.Error("ran an empty plan")
	}
}

// threeRequests is a plan of three requests to {{base}}.
func threeRequests() runner.Plan {
	return runner.Plan{Iterations: 1, Items: []runner.Item{
		{Name: "one", Request: engine.Request{URL: "{{base}}/1"}},
		{Name: "two", Request: engine.Request{URL: "{{base}}/2"}},
		{Name: "three", Request: engine.Request{URL: "{{base}}/3"}},
	}}
}

// heldRun starts threeRequests as run 1, with its first request held by the
// server until release is closed, so that a test can act while it is in
// flight. ended gets each step that has ended; finished what Start returns.
func heldRun(t *testing.T) (s *RunService, release chan struct{}, ended chan runner.Step, finished chan Finished, asked *atomic.Int32) {
	t.Helper()
	release, asked = make(chan struct{}), new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.URL.Path == "/1" {
			<-release
		}
	}))
	t.Cleanup(server.Close)
	envs := environments.New(t.TempDir(), "")
	env, err := envs.Create("Local")
	if err != nil {
		t.Fatal(err)
	}
	env.Variables = []environment.Variable{{Key: "base", Value: server.URL}}
	if err := envs.Save(env); err != nil {
		t.Fatal(err)
	}

	ended, finished = make(chan runner.Step, 10), make(chan Finished, 1)
	s = &RunService{requests: requests.New(nil, envs, nil, nil), store: runlog.Store{Dir: t.TempDir()}}
	// steps are pushed from the run's goroutine, so they are passed on, not acted on there
	s.emit = func(step RunStep) {
		if step.Step.State != runner.Sending {
			ended <- step.Step
		}
	}
	go func() {
		done, err := s.start(context.Background(), 1, "", threeRequests(), RunOptions{Collection: "c", Environment: env.ID})
		if err != nil {
			t.Error(err)
		}
		finished <- done
	}()
	for asked.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	return s, release, ended, finished, asked
}

func TestAPausedRunWaitsUntilResumed(t *testing.T) {
	s, release, ended, finished, asked := heldRun(t)
	// paused while the first request is in flight: the run holds after it
	s.Pause(1)
	close(release)
	<-ended

	select {
	case step := <-ended:
		t.Fatalf("a paused run went on: %+v", step)
	case <-time.After(100 * time.Millisecond):
	}
	s.Resume(1)
	done := <-finished
	if done.Summary.Passed != 3 || done.Summary.Stopped || asked.Load() != 3 {
		t.Errorf("finished %+v, asked %d", done, asked.Load())
	}
}

func TestAStoppedRunEndsAndIsKept(t *testing.T) {
	s, release, _, finished, asked := heldRun(t)
	defer close(release)
	// the request in flight is cancelled, and the rest are not sent
	s.Stop(1)

	done := <-finished
	if !done.Summary.Stopped || done.Summary.Passed != 0 || asked.Load() != 1 {
		t.Errorf("finished %+v, asked %d", done, asked.Load())
	}
	if kept, err := s.Runs("c"); err != nil || len(kept) != 1 || !kept[0].Summary.Stopped {
		t.Errorf("kept %+v, %v", kept, err)
	}
	if s.running(1) != nil {
		t.Error("the run is still listed as going")
	}
}

func TestExportsAKeptRun(t *testing.T) {
	svc, env, _, _ := scripted(t)
	s := &RunService{requests: svc, store: runlog.Store{Dir: t.TempDir()}, emit: func(RunStep) {}}
	if _, err := s.start(context.Background(), 1, "", threeRequests(), RunOptions{Collection: "c", Environment: env.ID}); err != nil {
		t.Fatal(err)
	}

	for format, want := range map[runlog.Format]string{runlog.FormatJSON: `"name": "two"`, runlog.FormatJUnit: `<testsuites`} {
		path := filepath.Join(t.TempDir(), "report")
		if err := s.exportTo("c", 1, format, path); err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), want) {
			t.Errorf("%s: %s, %v", format, data, err)
		}
	}
	if err := s.exportTo("c", 9, runlog.FormatJSON, filepath.Join(t.TempDir(), "gone")); err == nil {
		t.Error("exported a run that is not kept")
	}
}

func TestRunsTheFrontendsRequests(t *testing.T) {
	svc, env, _, asked := scripted(t)
	s := &RunService{requests: svc, store: runlog.Store{Dir: t.TempDir()}, emit: func(RunStep) {}}
	plan := RunPlan{Iterations: 2, Items: []RunItem{{Path: "c/a.yaml", Request: storage.Request{
		Name: "a", URL: "{{base}}/{{n}}", Pre: `wa.variables.set('n', 5)`, Tests: `wa.test('ok', () => {})`,
	}}}}

	finished, err := s.Start(context.Background(), 1, "", plan, RunOptions{Collection: "c", Environment: env.ID})
	if err != nil || finished.Summary.Passed != 2 || finished.Summary.TestsPassed != 2 {
		t.Errorf("finished %+v, %v", finished, err)
	}
	if got := strings.Join(*asked, " "); got != "/5 /5" {
		t.Errorf("asked %s", got)
	}
}

func TestChecksForMissingSecrets(t *testing.T) {
	svc, env, _, _ := scripted(t)
	s := &RunService{requests: svc}
	noToken := storage.Request{Name: "Me", URL: "{{base}}/me", Auth: storage.AuthBearer}
	signed := noToken
	signed.Bearer.Token = "typed"

	review, err := s.Check("c", env.ID, []RunItem{{Request: noToken}, {Request: signed}, {Request: noToken, Inherits: true}})
	if err != nil {
		t.Fatal(err)
	}
	var warnings []string
	for _, finding := range review.Findings {
		if !finding.OK {
			warnings = append(warnings, finding.Text)
		}
	}
	want := []string{
		"Me sends a bearer token, and has none: no secret is saved for it, so open it, enter one and save",
		"Me sends a bearer token, and has none: no secret is saved for it, so set a {{variable}} on its folder or collection",
	}
	if !slices.Equal(warnings, want) {
		t.Errorf("warnings %q", warnings)
	}
}
