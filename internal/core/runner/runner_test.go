package runner

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
)

func plan(names ...string) Plan {
	p := Plan{Iterations: 1}
	for _, name := range names {
		p.Items = append(p.Items, Item{Name: name})
	}
	return p
}

// passing answers every item with a test that passes, except those named in
// failing, whose test fails.
func passing(failing ...string) Send {
	return func(_ context.Context, item Item) (Outcome, error) {
		ok := !slices.Contains(failing, item.Name)
		return Outcome{Tests: &script.Result{Tests: []script.Test{{Name: "t", Passed: ok}}}}, nil
	}
}

// ended lists the steps that ended, as "name:state".
type ended struct {
	mu    sync.Mutex
	plan  Plan
	steps []string
}

func (e *ended) report(s Step) {
	if s.State == Sending {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.steps = append(e.steps, e.plan.Items[s.Index].Name+":"+string(s.State))
}

func TestRunsInOrderAndCounts(t *testing.T) {
	p := plan("a", "b", "c")
	p.Iterations = 2
	e := &ended{plan: p}
	summary := new(Runner).Run(context.Background(), p, passing("b"), e.report)

	want := []string{"a:passed", "b:failed", "c:passed", "a:passed", "b:failed", "c:passed"}
	if !slices.Equal(e.steps, want) {
		t.Errorf("steps %v, want %v", e.steps, want)
	}
	if summary.Passed != 4 || summary.Failed != 2 || summary.NotRun != 0 || summary.TestsPassed != 4 || summary.TestsFailed != 2 || summary.Stopped {
		t.Errorf("summary %+v", summary)
	}
}

func TestStopsOnFirstFailure(t *testing.T) {
	p := plan("a", "b", "c")
	p.StopOnFailure = true
	e := &ended{plan: p}
	summary := new(Runner).Run(context.Background(), p, passing("b"), e.report)

	if want := []string{"a:passed", "b:failed", "c:notRun"}; !slices.Equal(e.steps, want) {
		t.Errorf("steps %v, want %v", e.steps, want)
	}
	if !summary.Stopped || summary.NotRun != 1 {
		t.Errorf("summary %+v", summary)
	}
}

func TestWhatFails(t *testing.T) {
	cases := map[string]struct {
		outcome Outcome
		fails   bool
	}{
		"a 500 with no tests":  {Outcome{Response: engine.Response{Status: 500}}, false},
		"not sent":             {Outcome{Response: engine.Response{Failure: &engine.Failure{}}}, true},
		"before script failed": {Outcome{Pre: &script.Result{Error: "boom"}}, true},
		"a skipped test":       {Outcome{Tests: &script.Result{Tests: []script.Test{{Skipped: true}}}}, false},
		"a failing test":       {Outcome{Tests: &script.Result{Tests: []script.Test{{Passed: true}, {}}}}, true},
		"tests script threw":   {Outcome{Tests: &script.Result{Error: "boom"}}, true},
		"every test passed":    {Outcome{Tests: &script.Result{Tests: []script.Test{{Passed: true}}}}, false},
	}
	for name, c := range cases {
		if failing(c.outcome) != c.fails {
			t.Errorf("%s: failing = %v", name, !c.fails)
		}
	}
}

func TestSaysWhatStoppedAStep(t *testing.T) {
	failure := func(kind engine.FailureKind, title, message string) engine.Response {
		return engine.Response{Failure: &engine.Failure{Kind: kind, Title: title, Message: message}}
	}
	for want, step := range map[string]Step{
		"":                   {Outcome: &Outcome{Tests: &script.Result{Tests: []script.Test{{Name: "a", Error: "no"}}}}},
		"Could not be tried": {Error: "https://x?key=secret"},
		"Could not be tried: the address is not valid": {Error: "https://x?key=secret", untried: "the address is not valid"},
		"Could not connect":                            {Outcome: &Outcome{Response: failure(engine.FailureOther, "Could not connect", "https://x?key=secret")}},
		"Variable has no value: {{a}} is missing": {Outcome: &Outcome{
			Response: failure(engine.FailureVariable, "Variable has no value", "{{a}} is missing"),
		}},
		"The Before script failed: boom": {Outcome: &Outcome{
			Response: failure(engine.FailureOther, "The Before script failed", "boom"), Pre: &script.Result{Error: "boom"},
		}},
		"The script failed: boom": {Outcome: &Outcome{Pre: &script.Result{}, Tests: &script.Result{Error: "boom"}}},
	} {
		if got := step.Failure(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if got := (Step{State: NotRun}).Failure(); got != "" {
		t.Errorf("a step not run says %q", got)
	}
}

func TestAnErrorFailsTheStep(t *testing.T) {
	p := plan("a")
	var got Step
	new(Runner).Run(context.Background(), p, func(context.Context, Item) (Outcome, error) {
		return Outcome{}, errors.New("no such file")
	}, func(s Step) { got = s })
	if got.State != Failed || got.Error != "no such file" {
		t.Errorf("step %+v", got)
	}
}

func TestStoppingMarksTheRestNotRun(t *testing.T) {
	p := plan("a", "b", "c")
	e := &ended{plan: p}
	ctx, cancel := context.WithCancel(context.Background())
	send := func(ctx context.Context, item Item) (Outcome, error) {
		if item.Name == "b" {
			cancel()
			<-ctx.Done()
		}
		return Outcome{}, nil
	}
	summary := new(Runner).Run(ctx, p, send, e.report)

	if want := []string{"a:passed", "b:notRun", "c:notRun"}; !slices.Equal(e.steps, want) {
		t.Errorf("steps %v, want %v", e.steps, want)
	}
	if !summary.Stopped || summary.NotRun != 2 {
		t.Errorf("summary %+v", summary)
	}
}

func TestWaitsTheDelayBetweenRequests(t *testing.T) {
	p := plan("a", "b", "c")
	p.Delay = 30
	start := time.Now()
	new(Runner).Run(context.Background(), p, passing(), func(Step) {})
	// two waits: none before the first request or after the last
	if took := time.Since(start); took < 60*time.Millisecond || took > 500*time.Millisecond {
		t.Errorf("took %v", took)
	}
}

func TestStoppingCutsTheDelayShort(t *testing.T) {
	p := plan("a", "b")
	p.Delay = 10_000
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	start := time.Now()
	summary := new(Runner).Run(ctx, p, passing(), func(Step) {})
	if time.Since(start) > time.Second || summary.NotRun != 1 {
		t.Errorf("took %v, summary %+v", time.Since(start), summary)
	}
}

func TestPausesAfterTheRequestInFlight(t *testing.T) {
	p := plan("a", "b")
	r := new(Runner)
	sent := make(chan string, 2)
	send := func(_ context.Context, item Item) (Outcome, error) {
		if item.Name == "a" {
			r.Pause()
		}
		sent <- item.Name
		return Outcome{}, nil
	}
	done := make(chan Summary)
	go func() { done <- r.Run(context.Background(), p, send, func(Step) {}) }()

	if got := <-sent; got != "a" {
		t.Fatalf("sent %s first", got)
	}
	select {
	case got := <-sent:
		t.Fatalf("sent %s while paused", got)
	case <-time.After(50 * time.Millisecond):
	}
	if !r.isPaused() {
		t.Error("not paused")
	}
	r.Resume()
	if got := <-sent; got != "b" {
		t.Errorf("sent %s after resuming", got)
	}
	if summary := <-done; summary.Passed != 2 {
		t.Errorf("summary %+v", summary)
	}
}

func TestStoppingWhilePaused(t *testing.T) {
	p := plan("a", "b")
	r := new(Runner)
	r.Pause()
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	if summary := r.Run(ctx, p, passing(), func(Step) {}); summary.NotRun != 2 || !summary.Stopped {
		t.Errorf("summary %+v", summary)
	}
}

func TestChecksAPlan(t *testing.T) {
	good := plan("a")
	if err := good.Check(); err != nil {
		t.Error(err)
	}
	most := Plan{Items: make([]Item, 5), Iterations: MaxSends / 5}
	if err := most.Check(); err != nil {
		t.Error(err)
	}
	for name, p := range map[string]Plan{
		"too many sends": {Items: make([]Item, 6), Iterations: MaxSends / 5},
		"empty":          {Iterations: 1},
		"no iterations":  {Items: good.Items},
		"too many":       {Items: good.Items, Iterations: MaxIterations + 1},
		"negative delay": {Items: good.Items, Iterations: 1, Delay: -1},
	} {
		if p.Check() == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
