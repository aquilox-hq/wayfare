// This file holds the tools that look at what is saved.

package agents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wayfare/internal/core/runner"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/runs"
	"wayfare/internal/store/storage"
)

// instructions are given to each agent as it connects.
const instructions = `Wayfare is a desktop API client. With these tools you can build, send and test HTTP requests in it.
Requests are saved in collections, perhaps in folders, and named by a path such as "Shop/Orders/List orders.yaml".
Write {{name}} in a URL, header, body or sign-in to use a variable. Put a token or password in a Secret variable: you can set its value, but never read it.
Read script_guide before you write a script or a test.
A server that the user has not allowed is refused; ask them to allow it. What you change can be undone with undo_change.`

func yes() *bool { b := true; return &b }
func no() *bool  { b := false; return &b }

// reads marks a tool that only looks at what is saved.
func reads(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, OpenWorldHint: no()}
}

func (s *AgentService) newTools() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "wayfare", Title: "Wayfare", Version: s.version}, &mcp.ServerOptions{Instructions: instructions, Capabilities: &mcp.ServerCapabilities{}})
	s.addLook(server)
	s.addSend(server)
	s.addRun(server)
	s.addBuild(server)
	s.addVariables(server)
	s.addUndo(server)
	return server
}

// Nothing is what a tool takes that needs to be told nothing.
type nothing struct{}

type listedRequest struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Method string `json:"method"`
	URL    string `json:"url"`
}

type listedCollection struct {
	Name     string          `json:"name"`
	Folders  []string        `json:"folders"`
	Requests []listedRequest `json:"requests"`
}

type inCollection struct {
	Collection string `json:"collection,omitempty" jsonschema:"the name of a collection; leave out for all"`
}

type libraryOut struct {
	Collections []listedCollection `json:"collections"`
	Problems    []string           `json:"problems,omitempty" jsonschema:"files that could not be read"`
}

type requestAt struct {
	Path string `json:"path" jsonschema:"the path of a saved request, as list_requests gives it"`
}

type requestOut struct {
	Path string `json:"path"`
	// Revision changes with the request, so that a save can tell that somebody
	// else changed it meanwhile.
	Revision string  `json:"revision" jsonschema:"give this back to save_request"`
	Request  details `json:"request"`
}

type listedEnvironment struct {
	Name      string `json:"name"`
	InUse     bool   `json:"inUse" jsonschema:"chosen in the app, and used when a send names none"`
	Protected bool   `json:"protected" jsonschema:"agents cannot use or change it"`
}

type environmentsOut struct {
	Environments []listedEnvironment `json:"environments"`
	Problems     []string            `json:"problems,omitempty"`
}

type named struct {
	Name string `json:"name" jsonschema:"the name of an environment"`
}

type variableOut struct {
	Name     string `json:"name"`
	Value    string `json:"value,omitempty" jsonschema:"left out for a secret"`
	Secret   bool   `json:"secret,omitempty"`
	HasValue bool   `json:"hasValue"`
	Off      bool   `json:"off,omitempty"`
}

type variablesOut struct {
	Name      string        `json:"name"`
	Variables []variableOut `json:"variables"`
}

type sentOut struct {
	At       int64   `json:"at" jsonschema:"in milliseconds since 1970"`
	Name     string  `json:"name"`
	Method   string  `json:"method"`
	URL      string  `json:"url"`
	Status   int     `json:"status" jsonschema:"0 if no response came"`
	Duration float64 `json:"duration" jsonschema:"in milliseconds"`
}

type ofCollection struct {
	Collection string `json:"collection" jsonschema:"the name of a collection"`
	Newest     int    `json:"newest,omitempty" jsonschema:"how many to give, the newest first; 20 if left out"`
}

type historyOut struct {
	Sent []sentOut `json:"sent"`
}

type runOut struct {
	Number      int    `json:"number"`
	At          int64  `json:"at" jsonschema:"in milliseconds since 1970"`
	Folder      string `json:"folder,omitempty"`
	Environment string `json:"environment,omitempty"`
	Passed      int    `json:"passed"`
	Failed      int    `json:"failed"`
	NotRun      int    `json:"notRun"`
	TestsPassed int    `json:"testsPassed"`
	TestsFailed int    `json:"testsFailed"`
	Stopped     bool   `json:"stopped,omitempty"`
}

type runsOut struct {
	Runs []runOut `json:"runs"`
}

type numbered struct {
	Collection string `json:"collection" jsonschema:"the name of a collection"`
	Number     int    `json:"number" jsonschema:"the number of the run, as list_runs gives it"`
	FailedOnly bool   `json:"failedOnly,omitempty" jsonschema:"give only the steps that failed"`
	Offset     int    `json:"offset,omitempty" jsonschema:"how many steps to skip: the next that the last call gave"`
}

type runDetails struct {
	runOut
	Steps []runs.Step `json:"steps"`
	Next  int         `json:"next,omitempty" jsonschema:"the offset of the steps that follow; left out at the end"`
}

// maxSteps is how many steps of a run an agent is given at once.
const maxSteps = 200

type guideOut struct {
	Guide string `json:"guide"`
}

func (s *AgentService) addLook(server *mcp.Server) {
	tool(s, server, &mcp.Tool{Name: "list_requests", Annotations: reads("List requests"),
		Description: "List the collections, their folders and the saved requests."}, s.listRequests)
	tool(s, server, &mcp.Tool{Name: "get_request", Annotations: reads("Read a request"),
		Description: "Read a saved request: its URL, headers, body, sign-in and scripts. Read it before you change it."}, s.getRequest)
	tool(s, server, &mcp.Tool{Name: "list_environments", Annotations: reads("List environments"),
		Description: "List the environments, which hold variables."}, s.listEnvironments)
	tool(s, server, &mcp.Tool{Name: "get_environment", Annotations: reads("Read an environment"),
		Description: "Read the variables of an environment. The value of a secret one is never given."}, s.getEnvironment)
	tool(s, server, &mcp.Tool{Name: "list_history", Annotations: reads("Read the history"),
		Description: "List what was sent from a collection, by the user or an agent."}, s.listHistory)
	tool(s, server, &mcp.Tool{Name: "list_runs", Annotations: reads("List runs"),
		Description: "List the kept runs of a collection."}, s.listRuns)
	tool(s, server, &mcp.Tool{Name: "get_run", Annotations: reads("Read a run"),
		Description: "Read each step of a kept run, with its tests and why it failed."}, s.getRun)
	tool(s, server, &mcp.Tool{Name: "script_guide", Annotations: reads("Read the script guide"),
		Description: "Read how to write scripts and tests for a request, with examples."},
		func(context.Context, *call, nothing) (guideOut, error) { return guideOut{scriptGuide}, nil })
}

// library is what is saved, and an error for a collection that is not in it.
func (s *AgentService) library(collection string) (storage.Library, storage.Collection, error) {
	library, err := s.app.Collections.List()
	if err != nil || collection == "" {
		return library, storage.Collection{}, err
	}
	at := slices.IndexFunc(library.Collections, func(c storage.Collection) bool { return c.Name == collection })
	if at < 0 {
		return library, storage.Collection{}, fmt.Errorf("there is no collection %q; list_requests gives their names", collection)
	}
	return library, library.Collections[at], nil
}

// saved finds a request by its path in the listing, so that a path never names
// any other file.
func saved(library storage.Library, path string) (storage.Saved, error) {
	for _, one := range library.Requests {
		if one.Path == path {
			return one, nil
		}
	}
	return storage.Saved{}, fmt.Errorf("there is no request at %q; list_requests gives their paths", path)
}

func (s *AgentService) listRequests(_ context.Context, _ *call, in inCollection) (libraryOut, error) {
	library, _, err := s.library(in.Collection)
	if err != nil {
		return libraryOut{}, err
	}
	mask, err := s.mask()
	if err != nil {
		return libraryOut{}, err
	}
	out := libraryOut{Collections: []listedCollection{}, Problems: masked(library.Problems, mask)}
	for _, c := range library.Collections {
		if in.Collection != "" && c.Name != in.Collection {
			continue
		}
		listed := listedCollection{Name: c.Name, Folders: append([]string{}, c.Folders...), Requests: []listedRequest{}}
		for _, r := range library.Requests {
			if r.Collection == c.Name {
				listed.Requests = append(listed.Requests, listedRequest{r.Path, r.Request.Name, r.Request.Method, mask.Text(r.Request.URL)})
			}
		}
		out.Collections = append(out.Collections, listed)
	}
	return out, nil
}

func (s *AgentService) getRequest(_ context.Context, c *call, in requestAt) (requestOut, error) {
	library, _, err := s.library("")
	if err != nil {
		return requestOut{}, err
	}
	one, err := saved(library, in.Path)
	if err != nil {
		return requestOut{}, err
	}
	c.on(one.Request.Name)
	return s.shown(one)
}

// shown gives a saved request as an agent may read it.
func (s *AgentService) shown(one storage.Saved) (requestOut, error) {
	mask, err := s.mask()
	if err != nil {
		return requestOut{}, err
	}
	// A secret in the URL, a header or a script is in the file as it was typed.
	return requestOut{Path: one.Path, Revision: revisionOf(one.Request), Request: detailsOf(one.Request).masked(mask)}, nil
}

// revisionOf is a fingerprint of a request, without the secret typed in it.
func revisionOf(r storage.Request) string {
	data, _ := json.Marshal(storage.WithoutSecrets(r)) // It holds only texts, so it always can be.
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

func (s *AgentService) listEnvironments(context.Context, *call, nothing) (environmentsOut, error) {
	list, err := s.app.Environments.List()
	if err != nil {
		return environmentsOut{}, err
	}
	mask, err := s.mask()
	if err != nil {
		return environmentsOut{}, err
	}
	current, _ := s.app.Settings.Load() // It gives the defaults with an error.
	out := environmentsOut{Environments: []listedEnvironment{}, Problems: masked(list.Problems, mask)}
	for _, e := range list.Environments {
		out.Environments = append(out.Environments, listedEnvironment{e.Name, e.ID == current.Environment, e.Protected})
	}
	return out, nil
}

func (s *AgentService) getEnvironment(_ context.Context, c *call, in named) (variablesOut, error) {
	c.on(in.Name)
	if strings.TrimSpace(in.Name) == "" {
		return variablesOut{}, fmt.Errorf("name an environment; list_environments gives their names")
	}
	e, err := s.environmentNamed(in.Name)
	if err != nil {
		return variablesOut{}, err
	}
	return s.shownVariables(e)
}

func (s *AgentService) shownVariables(e environment.Environment) (variablesOut, error) {
	mask, err := s.mask()
	if err != nil {
		return variablesOut{}, err
	}
	out := variablesOut{Name: e.Name, Variables: []variableOut{}}
	for _, v := range e.Variables {
		shown := variableOut{Name: v.Key, Secret: v.Secret, HasValue: v.Value != "", Off: v.Off}
		if !v.Secret {
			// A script may have copied a secret into it.
			shown.Value = mask.Text(v.Value)
		}
		out.Variables = append(out.Variables, shown)
	}
	return out, nil
}

// newest is how many of a list an agent is given.
func newest(asked, have int) int {
	if asked <= 0 {
		asked = 20
	}
	return min(asked, have)
}

func (s *AgentService) listHistory(_ context.Context, _ *call, in ofCollection) (historyOut, error) {
	if _, _, err := s.library(in.Collection); err != nil {
		return historyOut{}, err
	}
	entries, err := s.app.History.List(in.Collection)
	if err != nil {
		return historyOut{}, err
	}
	mask, err := s.mask()
	if err != nil {
		return historyOut{}, err
	}
	out := historyOut{Sent: []sentOut{}}
	for _, e := range entries[:newest(in.Newest, len(entries))] {
		out.Sent = append(out.Sent, sentOut{e.At, e.Request.Name, e.Request.Method, mask.Text(e.Request.URL), e.Status, e.Duration})
	}
	return out, nil
}

func outOf(run runs.Run) runOut {
	return runOut{
		Number: run.Number, At: run.At, Folder: run.Folder, Environment: run.Environment,
		Passed: run.Summary.Passed, Failed: run.Summary.Failed, NotRun: run.Summary.NotRun,
		TestsPassed: run.Summary.TestsPassed, TestsFailed: run.Summary.TestsFailed, Stopped: run.Summary.Stopped,
	}
}

func (s *AgentService) listRuns(_ context.Context, _ *call, in ofCollection) (runsOut, error) {
	if _, _, err := s.library(in.Collection); err != nil {
		return runsOut{}, err
	}
	kept, err := s.app.Runs.Runs(in.Collection)
	if err != nil {
		return runsOut{}, err
	}
	out := runsOut{Runs: []runOut{}}
	for _, run := range kept[:newest(in.Newest, len(kept))] {
		out.Runs = append(out.Runs, outOf(run))
	}
	return out, nil
}

func (s *AgentService) getRun(_ context.Context, _ *call, in numbered) (runDetails, error) {
	if _, _, err := s.library(in.Collection); err != nil {
		return runDetails{}, err
	}
	kept, err := s.app.Runs.Runs(in.Collection)
	if err != nil {
		return runDetails{}, err
	}
	at := slices.IndexFunc(kept, func(run runs.Run) bool { return run.Number == in.Number })
	if at < 0 {
		return runDetails{}, fmt.Errorf("there is no run %d of %s; list_runs gives their numbers", in.Number, in.Collection)
	}
	mask, err := s.mask()
	if err != nil {
		return runDetails{}, err
	}
	steps := kept[at].Steps
	if in.FailedOnly {
		steps = slices.DeleteFunc(slices.Clone(steps), func(step runs.Step) bool { return step.State != runner.Failed })
	}
	from := min(max(in.Offset, 0), len(steps))
	to := min(from+maxSteps, len(steps))
	out := runDetails{runOut: outOf(kept[at]), Steps: maskedSteps(steps[from:to], mask)}
	if to < len(steps) {
		out.Next = to
	}
	return out, nil
}
