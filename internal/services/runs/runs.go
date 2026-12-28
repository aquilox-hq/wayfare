// Package runs is the service that runs a list of requests, pushes each step
// to the frontend, and keeps and exports the runs.
package runs

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/runner"
	"wayfare/internal/core/sending"
	"wayfare/internal/services/files"
	"wayfare/internal/services/requests"
	runlog "wayfare/internal/store/runs"
	"wayfare/internal/store/storage"
)

// RunStepEvent is pushed as each request of a run starts and ends.
const RunStepEvent = "run:step"

func init() {
	application.RegisterEvent[RunStep](RunStepEvent)
}

// RunStep is a step of a run, as it is reported to the frontend.
type RunStep struct {
	Run  int         `json:"run"` // Run is the ID that the frontend gave the run.
	Step runner.Step `json:"step"`
	// URL is the address as it is sent, with its variables filled with the
	// values the run has when the request starts. It is set only while the
	// request is being sent.
	URL string `json:"url"`
}

// RunItem is one request of a run, as the frontend gives it.
type RunItem struct {
	// Path is the request's file in its collection.
	Path string `json:"path"`
	// Request holds the secrets typed in its tab, if it is open, and the sign-in
	// that it inherits, if it does.
	Request storage.Request `json:"request"`
	// Inherits says that the sign-in is its folder's or collection's.
	Inherits bool `json:"inherits"`
}

// RunPlan is what to run, and how: see runner.Plan.
type RunPlan struct {
	Items         []RunItem `json:"items"`
	Iterations    int       `json:"iterations"`
	Delay         int       `json:"delay"` // Delay is in milliseconds.
	StopOnFailure bool      `json:"stopOnFailure"`
}

// Check says what is wrong with a plan, or nil.
func (p RunPlan) Check() error {
	return p.with(requests.SendOptions{}).Check()
}

// with returns the plan as the runner takes it.
func (p RunPlan) with(options requests.SendOptions) runner.Plan {
	return runner.Plan{Items: itemsOf(p.Items, options), Iterations: p.Iterations, Delay: p.Delay, StopOnFailure: p.StopOnFailure}
}

// itemsOf returns the items as the runner takes them.
func itemsOf(items []RunItem, options requests.SendOptions) []runner.Item {
	all := make([]runner.Item, len(items))
	for i, item := range items {
		r := item.Request
		all[i] = runner.Item{Path: item.Path, Name: r.Name, Request: requests.Outgoing(r, options), Pre: r.Pre, Tests: r.Tests}
	}
	return all
}

// RunOptions are the choices of a run that are not the plan itself.
type RunOptions struct {
	Collection  string `json:"collection"`
	Environment string `json:"environment"` // Environment is its ID, or empty for none.
	// KeepVariables says that what scripts change is saved, as a single send
	// saves it. In either case, later requests of the run see it.
	KeepVariables bool `json:"keepVariables"`
	// KeepResponses says that each step returns its response's body and
	// headers. Otherwise, it returns only the status, time and size.
	KeepResponses bool `json:"keepResponses"`
	// Send are the user's settings, which every request of the run follows.
	Send requests.SendOptions `json:"send"`
}

// Finished is how a run went, and the number it is kept under.
type Finished struct {
	Summary runner.Summary `json:"summary"`
	// Number is 0 if the run could not be kept, and Problem then says why.
	Number  int    `json:"number"`
	Problem string `json:"problem"`
}

// RunService sends the requests of a folder or a collection one after another,
// and keeps a summary of each run.
type RunService struct {
	requests *requests.RequestService
	store    runlog.Store
	storeMu  sync.Mutex // Each call that writes rewrites a file.
	mu       sync.Mutex
	runs     map[int]*going // The runs in progress, by the frontend's ID.
	// emit tells the frontend about a step. It uses the app's events unless a
	// test sets it.
	emit func(RunStep)
}

// New makes the service. It sends through the request service, and keeps the
// runs in a folder.
func New(requests *requests.RequestService, dir string) *RunService {
	return &RunService{requests: requests, store: runlog.Store{Dir: dir}}
}

// going is a run that has not ended yet.
type going struct {
	runner *runner.Runner
	stop   context.CancelFunc
}

// push tells the frontend about a step.
func (s *RunService) push(step RunStep) {
	if s.emit != nil {
		s.emit(step)
		return
	}
	application.Get().Event.Emit(RunStepEvent, step)
}

// Start runs a plan, pushes each step as a RunStepEvent, and returns how the
// run went once it has ended. Stop, or cancelling the call, stops it; after
// Stop, the answer is still returned. id is the frontend's name for the run,
// for Pause and Resume.
func (s *RunService) Start(ctx context.Context, id int, folder string, plan RunPlan, options RunOptions) (Finished, error) {
	return s.start(ctx, id, folder, plan.with(options.Send), options)
}

// StartFor is Start for an agent instead of the screen: allow is asked before each
// request goes out (see engine.Request.Allow), and report is given each step. The
// run ends as ctx does.
//
//wails:ignore
func (s *RunService) StartFor(ctx context.Context, id int, folder string, plan RunPlan, options RunOptions, allow func(*url.URL) error, report func(runner.Step)) (Finished, error) {
	whole := plan.with(options.Send)
	for i := range whole.Items {
		whole.Items[i].Request.Allow = allow
	}
	return s.run(ctx, id, folder, whole, options, func(step RunStep) { report(step.Step) })
}

func (s *RunService) start(ctx context.Context, id int, folder string, plan runner.Plan, options RunOptions) (Finished, error) {
	return s.run(ctx, id, folder, plan, options, s.push)
}

// run runs a plan, and gives push each step.
func (s *RunService) run(ctx context.Context, id int, folder string, plan runner.Plan, options RunOptions, push func(RunStep)) (Finished, error) {
	if err := plan.Check(); err != nil {
		return Finished{}, err
	}
	env, err := s.requests.Environment(options.Environment)
	if err != nil {
		return Finished{}, err
	}
	r := new(runner.Runner)
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	s.mu.Lock()
	if s.runs == nil {
		s.runs = map[int]*going{}
	}
	if s.runs[id] != nil {
		s.mu.Unlock()
		return Finished{}, errors.New("this run is already going")
	}
	s.runs[id] = &going{r, stop}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.runs, id)
		s.mu.Unlock()
	}()

	// These are the variables of the whole run, passed from one request to
	// the next.
	scopes := s.requests.Scopes(options.Collection, env)
	send := func(ctx context.Context, item runner.Item) (runner.Outcome, error) {
		sent, err := s.requests.Execute(ctx, options.Collection, env, item.Request, sending.Scripts{Pre: item.Pre, Tests: item.Tests}, &scopes, options.KeepVariables)
		// A run shows each body as text, from Body, so the whole of it is not kept.
		s.requests.ReleaseBody(sent.Response.BodyID)
		sent.Response.BodyID = ""
		if !options.KeepResponses {
			sent.Response.Body, sent.Response.Headers, sent.Response.Cookies = "", nil, nil
		}
		return runner.Outcome(sent), err
	}
	log := runlog.NewLog(plan)
	report := func(step runner.Step) {
		log.Add(step)
		pushed := RunStep{Run: id, Step: step}
		if step.State == runner.Sending {
			pushed.URL = engine.FillText(plan.Items[step.Index].Request.URL, scopes.Merged())
		}
		push(pushed)
	}
	summary := r.Run(ctx, plan, send, report)
	finished := Finished{Summary: summary}
	done := log.Run(summary)
	done.Folder, done.Environment, done.KeepVariables = folder, env.Name, options.KeepVariables
	run, err := s.keep(options.Collection, done)
	if err != nil {
		// The run itself went as it did, so it is reported, with the reason it
		// was not kept.
		finished.Problem = err.Error()
	}
	finished.Number = run.Number
	return finished, nil
}

// keep saves a run in a collection's file.
func (s *RunService) keep(collection string, run runlog.Run) (runlog.Run, error) {
	s.storeMu.Lock()
	defer s.storeMu.Unlock()
	return s.store.Add(collection, run)
}

// Check reads the items, in the order they will be sent, for variables used
// before anything sets them, as if the run started now in the given collection
// and environment, and for tokens, passwords and keys that are missing.
func (s *RunService) Check(collection, environmentID string, items []RunItem) (runner.Review, error) {
	env, err := s.requests.Environment(environmentID)
	if err != nil {
		return runner.Review{}, err
	}
	defined := map[string]bool{}
	for name := range s.requests.Scopes(collection, env).Merged() {
		defined[name] = true
	}
	review := runner.Check(itemsOf(items, requests.SendOptions{}), defined)
	for _, item := range items {
		if missing := storage.MissingSecret(item.Request.SignIn()); missing != "" {
			fix := "open it, enter one and save"
			if item.Inherits {
				fix = "set a {{variable}} on its folder or collection"
			}
			review.Findings = append(review.Findings, runner.Finding{
				Text: fmt.Sprintf("%s %s: no secret is saved for it, so %s", item.Request.Name, missing, fix),
			})
		}
	}
	return review, nil
}

// Runs lists the runs kept for a collection, the newest first.
func (s *RunService) Runs(collection string) ([]runlog.Run, error) {
	s.storeMu.Lock()
	defer s.storeMu.Unlock()
	return s.store.List(collection)
}

// ClearRuns forgets every run kept for a collection. The next one is numbered 1.
func (s *RunService) ClearRuns(collection string) error {
	return s.Drop(collection)
}

// Export asks the user where to save a run's report, and writes it there. It
// returns the path, or "" if none was chosen.
func (s *RunService) Export(collection string, number int, format runlog.Format) (string, error) {
	name := fmt.Sprintf("%s run %d%s", collection, number, format.Extension())
	path, err := files.PickToSave(name, files.Kind{Label: strings.ToUpper(string(format)) + " report", Extension: format.Extension()})
	if err != nil || path == "" {
		return "", err
	}
	return path, s.exportTo(collection, number, format, path)
}

// exportTo writes a run's report to a path.
func (s *RunService) exportTo(collection string, number int, format runlog.Format, path string) error {
	s.storeMu.Lock()
	run, err := s.store.Get(collection, number)
	s.storeMu.Unlock()
	if err != nil {
		return err
	}
	data, err := runlog.Report(collection, run, format)
	if err != nil {
		return err
	}
	return files.WriteExport(path, data, 0o644)
}

// Rename moves a renamed collection's runs with it. It is for the collection
// service, not the frontend.
//
//wails:ignore
func (s *RunService) Rename(from, to string) error {
	if s == nil {
		return nil
	}
	s.storeMu.Lock()
	defer s.storeMu.Unlock()
	return s.store.Rename(from, to)
}

// Drop forgets a deleted collection's runs, so that a later one of the same
// name does not get them. It is for the collection service, not the frontend.
//
//wails:ignore
func (s *RunService) Drop(collection string) error {
	if s == nil {
		return nil
	}
	s.storeMu.Lock()
	defer s.storeMu.Unlock()
	return s.store.Clear(collection)
}

// running returns the run in progress with an ID, or nil.
func (s *RunService) running(id int) *going {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runs[id]
}

// Pause holds a run after the request in flight.
func (s *RunService) Pause(id int) {
	if g := s.running(id); g != nil {
		g.runner.Pause()
	}
}

// Resume lets a paused run continue.
func (s *RunService) Resume(id int) {
	if g := s.running(id); g != nil {
		g.runner.Resume()
	}
}

// Stop ends a run: the request in flight is cancelled, and the rest are not
// sent. Start returns how far it got.
func (s *RunService) Stop(id int) {
	if g := s.running(id); g != nil {
		g.stop()
	}
}
