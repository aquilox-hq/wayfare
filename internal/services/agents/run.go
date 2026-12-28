// This file holds the tool that runs a collection or a folder.

package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/core/runner"
	"wayfare/internal/core/sending"
	"wayfare/internal/services/requests"
	"wayfare/internal/services/runs"
	historylog "wayfare/internal/store/history"
	runlog "wayfare/internal/store/runs"
	"wayfare/internal/store/storage"
)

// maxFailures is how many failed steps the answer to a run holds. The others are
// read with get_run.
const maxFailures = 20

type runIn struct {
	Collection    string   `json:"collection" jsonschema:"the name of a collection"`
	Folder        string   `json:"folder,omitempty" jsonschema:"run only the requests of this folder"`
	Paths         []string `json:"paths,omitempty" jsonschema:"run only these saved requests, still in order of name"`
	Environment   string   `json:"environment,omitempty" jsonschema:"the name of an environment; the one in use in the app if left out"`
	Iterations    int      `json:"iterations,omitempty" jsonschema:"how many times to run them; 1 if left out"`
	Delay         int      `json:"delay,omitempty" jsonschema:"milliseconds to wait between two requests"`
	StopOnFailure bool     `json:"stopOnFailure,omitempty"`
	KeepVariables bool     `json:"keepVariables,omitempty" jsonschema:"save what scripts set; otherwise it lasts for the run, where each request sees it"`
}

type failedStep struct {
	Path      string    `json:"path"`
	Iteration int       `json:"iteration" jsonschema:"counts from 1"`
	Status    int       `json:"status" jsonschema:"0 if no response came"`
	Failure   string    `json:"failure,omitempty"`
	Tests     []testOut `json:"failedTests,omitempty"`
}

type ranOut struct {
	runOut
	Failures []failedStep `json:"failures,omitempty" jsonschema:"the first failed steps; get_run gives them all"`
	Warnings []string     `json:"warnings,omitempty" jsonschema:"what looked wrong before the run"`
}

func (s *AgentService) addRun(server *mcp.Server) {
	tool(s, server, &mcp.Tool{Name: "run_collection", Annotations: &mcp.ToolAnnotations{Title: "Run a collection", OpenWorldHint: yes()},
		Description: "Send the requests of a collection or a folder with their scripts, and get the test results. They go in order of name, those outside a folder first, so number the names (1 Log in, 2 List orders) if the order matters. A variable that one request sets is there for the next, but is not saved after the run unless keepVariables is true."}, s.runCollection)
}

// itemsOf returns what a run sends, each request signing in as it really does.
func itemsOf(library storage.Library, collection storage.Collection, in runIn) ([]runs.RunItem, error) {
	all, err := library.InOrder(collection, in.Folder)
	if err != nil {
		return nil, err
	}
	for _, path := range in.Paths {
		if !slices.ContainsFunc(all, func(one storage.Saved) bool { return one.Path == path }) {
			return nil, fmt.Errorf("there is no request at %q among those to run", path)
		}
	}
	var items []runs.RunItem
	for _, one := range all {
		if len(in.Paths) > 0 && !slices.Contains(in.Paths, one.Path) {
			continue
		}
		inherits := one.Request.Auth == storage.AuthInherit
		one.Request.SetSignIn(library.SignInFor(one.Request, dirOf(one)))
		items = append(items, runs.RunItem{Path: one.Path, Request: one.Request, Inherits: inherits})
	}
	return items, nil
}

// failureOut is a failed step as the agent is told of it.
func failureOut(step runner.Step, path string, mask agentrules.Mask) failedStep {
	out := failedStep{Path: path, Iteration: step.Iteration + 1, Failure: mask.Text(step.Failure())}
	if step.Outcome != nil {
		sent := sending.Sent(*step.Outcome)
		out.Status = sent.Response.Status
		out.Failure = mask.Text(failureOf(sent))
		out.Tests = slices.DeleteFunc(testsOf(sent, mask), func(t testOut) bool { return t.Passed || t.Skipped })
	}
	return out
}

func (s *AgentService) runCollection(ctx context.Context, c *call, in runIn) (ranOut, error) {
	library, collection, err := s.library(in.Collection)
	if err != nil {
		return ranOut{}, err
	}
	if collection.Name == "" {
		return ranOut{}, errors.New("name the collection to run")
	}
	c.on(collection.Name)
	env, err := s.environmentNamed(in.Environment)
	if err != nil {
		return ranOut{}, err
	}
	items, err := itemsOf(library, collection, in)
	if err != nil {
		return ranOut{}, err
	}
	options, err := s.options()
	if err != nil {
		return ranOut{}, err
	}
	plan := runs.RunPlan{Items: items, Iterations: max(in.Iterations, 1), Delay: in.Delay, StopOnFailure: in.StopOnFailure}
	// Checked before it is counted, as a plan that is refused sends nothing.
	if err := plan.Check(); err != nil {
		return ranOut{}, err
	}
	total := plan.Iterations * len(items)
	known, err := s.secrets()
	if err != nil {
		return ranOut{}, err
	}
	with := runs.RunOptions{Collection: collection.Name, Environment: env.ID, KeepVariables: in.KeepVariables, Send: options}
	review, err := s.app.Runs.Check(collection.Name, env.ID, items)
	if err != nil {
		return ranOut{}, err
	}
	// All of the run is counted before it starts, so that the limit does not cut it
	// off in the middle. What it did not send is given back.
	counted, sent := time.Now(), 0
	if err := s.limit.Take(counted, total); err != nil {
		return ranOut{}, err
	}
	defer func() { s.limit.GiveBack(counted, total-sent) }()

	c.progress(ctx, 0, total, "Starting") // So that it is known as a run from the start.

	out := ranOut{}
	for _, finding := range review.Findings {
		if !finding.OK {
			out.Warnings = append(out.Warnings, finding.Text)
		}
	}
	var failed []runner.Step
	var recording error // The first send that could not be recorded.
	var at time.Time
	done := 0
	report := func(step runner.Step) {
		if step.State == runner.Sending {
			at = time.Now()
			sent++
			return
		}
		if step.State == runner.NotRun {
			return
		}
		done++
		c.progress(ctx, done, total, items[step.Index].Request.Name)
		if step.State == runner.Failed && len(failed) < maxFailures {
			failed = append(failed, step)
		}
		if step.Outcome == nil {
			return
		}
		result := sending.Sent(*step.Outcome)
		s.remember(append(carriedBy(result.Response.Hops), setBy(result, env)...))
		entry := historylog.Entry{At: at.UnixMilli(), Request: items[step.Index].Request, Status: result.Response.Status, Duration: result.Response.Duration}
		if err := s.app.History.Add(collection.Name, entry); err != nil && recording == nil {
			recording = err
		}
	}
	// The screen numbers its runs from 1, so those of agents are below 0.
	finished, err := s.app.Runs.StartFor(requests.ByAgent(ctx, c.agent), -c.id, in.Folder, plan, with, s.allow, report)
	if err != nil {
		return ranOut{}, err
	}
	s.emit(ChangedEvent, Changed{History: true, Runs: true, Environments: in.KeepVariables})

	mask, err := s.mask(known...)
	if err != nil {
		return ranOut{}, err
	}
	out.runOut = outOf(runlog.Run{
		Number: finished.Number, At: time.Now().UnixMilli() - finished.Summary.Millis,
		Folder: in.Folder, Environment: env.Name, Summary: finished.Summary,
	})
	if finished.Problem != "" {
		out.Warnings = append(out.Warnings, "The run could not be kept: "+finished.Problem)
	}
	if recording != nil {
		out.Warnings = append(out.Warnings, "Not every send could be recorded in the history: "+recording.Error())
	}
	out.Warnings = masked(out.Warnings, mask)
	for _, step := range failed {
		out.Failures = append(out.Failures, failureOut(step, items[step.Index].Path, mask))
	}
	return out, nil
}
