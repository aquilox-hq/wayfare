// Package runner sends a list of saved requests one after another, and reports
// how each one went. It does not send them itself: the caller gives it a
// function that does, so that a run sends exactly as a single send does.
package runner

import (
	"context"
	"errors"
	"sync"
	"time"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
)

const (
	// MaxIterations is the most times a run may go through its list.
	MaxIterations = 1000
	// MaxSends is the most requests a run may send: those of its list, times
	// its iterations. The run's pages hold a row for each, and slow down as the
	// rows grow.
	MaxSends = 5000
	// MaxDelay is the longest wait between two requests, in milliseconds.
	MaxDelay = 60 * 60 * 1000
)

// Item is one request of a run.
type Item struct {
	// Path is the request's file in its collection, empty if it was never saved.
	Path    string         `json:"path"`
	Name    string         `json:"name"`
	Request engine.Request `json:"request"`
	Pre     string         `json:"pre"`
	Tests   string         `json:"tests"`
}

// Plan is what to run, and how.
type Plan struct {
	Items      []Item `json:"items"`
	Iterations int    `json:"iterations"` // Iterations is how many times to go through Items.
	// Delay is the wait after each request, in milliseconds.
	Delay         int  `json:"delay"`
	StopOnFailure bool `json:"stopOnFailure"`
}

// Check says what is wrong with a plan, or nil.
func (p Plan) Check() error {
	switch {
	case len(p.Items) == 0:
		return errors.New("there are no requests to run")
	case p.Iterations < 1 || p.Iterations > MaxIterations:
		return errors.New("iterations must be from 1 to 1000")
	case len(p.Items)*p.Iterations > MaxSends:
		return errors.New("a run can send at most 5,000 requests")
	case p.Delay < 0 || p.Delay > MaxDelay:
		return errors.New("the delay must be from 0 to 3,600,000 ms")
	}
	return nil
}

// Outcome is what sending one request brought back.
type Outcome struct {
	Response engine.Response `json:"response"`
	Pre      *script.Result  `json:"pre"`
	Tests    *script.Result  `json:"tests"`
}

// Results are those of the scripts that ran, in their order.
func (o Outcome) Results() []script.Result {
	var all []script.Result
	for _, result := range []*script.Result{o.Pre, o.Tests} {
		if result != nil {
			all = append(all, *result)
		}
	}
	return all
}

// CountTests counts the tests that passed, and those that failed. A skipped one
// is neither.
func (o Outcome) CountTests() (passed, failed int) {
	for _, result := range o.Results() {
		for _, t := range result.Tests {
			switch {
			case t.Skipped:
			case t.Passed:
				passed++
			default:
				failed++
			}
		}
	}
	return passed, failed
}

// Send sends an item. A failure to reach the server is in the response, not
// the error; an error means the request could not be tried at all.
type Send func(ctx context.Context, item Item) (Outcome, error)

// State is how far a step of a run has gone.
type State string

// The states that a step can be in.
const (
	Sending State = "sending"
	Passed  State = "passed"
	Failed  State = "failed"
	// NotRun is a step that the run stopped before.
	NotRun State = "notRun"
)

// Step is one request of one iteration.
type Step struct {
	Index     int   `json:"index"`     // Index is the item's place in the plan.
	Iteration int   `json:"iteration"` // Iteration counts from 0.
	State     State `json:"state"`
	// Outcome is set once the step has passed or failed.
	Outcome *Outcome `json:"outcome"`
	// Error says why the request could not be tried, if it could not.
	Error string `json:"error"`
	// untried is the part of Error that others may read, for Failure.
	untried string
}

// Failure says what stopped a step before its tests were done, or "" if nothing
// did: it could not be tried or sent, or a script failed. It is for reports and
// logs, which others may read, so it leaves out a message that may quote the
// address with a key in it. A script's error is there, though it may quote a
// value of the response.
func (s Step) Failure() string {
	if s.untried != "" {
		return "Could not be tried: " + s.untried
	}
	if s.Error != "" {
		return "Could not be tried"
	}
	if s.Outcome == nil {
		return ""
	}
	failure := s.Outcome.Response.Failure
	// This message names the variable, and nothing else.
	if failure != nil && failure.Kind == engine.FailureVariable {
		return failure.Title + ": " + failure.Message
	}
	title := "The script failed"
	if failure != nil {
		title = failure.Title
	}
	for _, result := range s.Outcome.Results() {
		if result.Error != "" {
			// A Before script that fails is a failure to send as well, whose title
			// does not say why.
			return title + ": " + result.Error
		}
	}
	if failure != nil {
		return title
	}
	return ""
}

// Summary counts the steps of a run.
type Summary struct {
	Passed      int `json:"passed"`
	Failed      int `json:"failed"`
	NotRun      int `json:"notRun"`
	TestsPassed int `json:"testsPassed"`
	TestsFailed int `json:"testsFailed"`
	// Millis is how long the run took, from start to end, pauses included.
	Millis int64 `json:"millis"`
	// Stopped says that the run was stopped before its end.
	Stopped bool `json:"stopped"`
}

// failing says whether an outcome makes its step fail: the request could not
// be sent, a script failed, or a test did. A 4xx or 5xx status alone does not,
// as a test may expect one.
func failing(o Outcome) bool {
	if o.Response.Failure != nil {
		return true
	}
	for _, result := range o.Results() {
		if result.Error != "" {
			return true
		}
	}
	_, failed := o.CountTests()
	return failed > 0
}

// Runner runs one plan, and can be paused while it does. The zero value is
// ready to use.
type Runner struct {
	mu     sync.Mutex
	paused chan struct{} // The channel is open while paused, and closed to resume.
}

// Pause holds the run after the request in flight.
func (r *Runner) Pause() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.paused == nil {
		r.paused = make(chan struct{})
	}
}

// Resume lets a paused run continue.
func (r *Runner) Resume() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.paused != nil {
		close(r.paused)
		r.paused = nil
	}
}

// isPaused says whether the run is held.
func (r *Runner) isPaused() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.paused != nil
}

// hold waits while the run is paused, or until ctx is done.
func (r *Runner) hold(ctx context.Context) error {
	r.mu.Lock()
	paused := r.paused
	r.mu.Unlock()
	if paused == nil {
		return ctx.Err()
	}
	select {
	case <-paused:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// wait waits for the delay, or until ctx is done.
func wait(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Run sends the plan's items in order, each iteration in turn, and reports
// every step as it starts and as it ends. Cancelling ctx stops the run: the
// request in flight and those after it are reported NotRun. The plan must have
// passed Check.
func (r *Runner) Run(ctx context.Context, plan Plan, send Send, report func(Step)) Summary {
	start := time.Now()
	var summary Summary
	total := len(plan.Items) * plan.Iterations
	stopped := false

	for n := range total {
		step := Step{Index: n % len(plan.Items), Iteration: n / len(plan.Items)}
		if !stopped && n > 0 {
			stopped = wait(ctx, time.Duration(plan.Delay)*time.Millisecond) != nil
		}
		if !stopped {
			stopped = r.hold(ctx) != nil
		}
		if stopped {
			step.State = NotRun
			summary.NotRun++
			report(step)
			continue
		}

		step.State = Sending
		report(step)
		outcome, err := send(ctx, plan.Items[step.Index])
		switch {
		case ctx.Err() != nil:
			// The run was stopped while the request was out, so whatever came
			// back is not a result.
			stopped = true
			step.State = NotRun
			summary.NotRun++
		case err != nil:
			step.State, step.Error = Failed, err.Error()
			var unsent *engine.Unsent
			if errors.As(err, &unsent) {
				step.untried = unsent.Reason
			}
			summary.Failed++
		default:
			step.Outcome = &outcome
			passed, failed := outcome.CountTests()
			summary.TestsPassed += passed
			summary.TestsFailed += failed
			if failing(outcome) {
				step.State = Failed
				summary.Failed++
			} else {
				step.State = Passed
				summary.Passed++
			}
		}
		report(step)
		if step.State == Failed && plan.StopOnFailure {
			stopped = true
		}
	}
	summary.Stopped = stopped
	summary.Millis = time.Since(start).Milliseconds()
	return summary
}
