// Package runs keeps the summaries of past runs, in one JSON file for each
// collection, and writes a run as a report. It knows nothing about the app.
package runs

import (
	"fmt"

	"wayfare/internal/core/runner"
	"wayfare/internal/core/script"
	"wayfare/internal/store/diskfile"
)

const (
	// version is written in every file, so that a later format can be told apart.
	version   = 1
	extension = ".json"

	// Max is how many runs a collection keeps.
	Max = 50
)

// Test is one test of a step, as it ended.
type Test struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Skipped bool   `json:"skipped"`
	Error   string `json:"error"`
}

// Step is one request of one iteration. It keeps no URL, headers or body, as
// what was sent may hold keys.
type Step struct {
	Index     int          `json:"index"`
	Iteration int          `json:"iteration"`
	Name      string       `json:"name"`
	Method    string       `json:"method"`
	Path      string       `json:"path"`
	State     runner.State `json:"state"`
	Status    int          `json:"status"` // Status is 0 if no response came.
	Line      string       `json:"line"`
	Duration  float64      `json:"duration"` // Duration is in milliseconds.
	Size      int64        `json:"size"`
	// Failure is what stopped the step before its tests: the title of a failure
	// to send, or a script's error. A failure's message is left out, as it may
	// quote the address with a key in it.
	Failure string `json:"failure"`
	Tests   []Test `json:"tests"`
}

// Run is a run as it is kept.
type Run struct {
	// Number counts the runs of a collection, from 1.
	Number int `json:"number"`
	// At is when it started, in milliseconds since 1970.
	At            int64          `json:"at"`
	Folder        string         `json:"folder"`      // Folder is empty for the whole collection.
	Environment   string         `json:"environment"` // Environment is its name, or empty for none.
	Iterations    int            `json:"iterations"`
	Delay         int            `json:"delay"`
	StopOnFailure bool           `json:"stopOnFailure"`
	KeepVariables bool           `json:"keepVariables"`
	Summary       runner.Summary `json:"summary"`
	Steps         []Step         `json:"steps"`
}

// StepOf keeps the parts of a step that a summary needs.
func StepOf(step runner.Step, item runner.Item) Step {
	kept := Step{Index: step.Index, Iteration: step.Iteration, Name: item.Name, Method: item.Request.Method, Path: item.Path, State: step.State, Tests: []Test{}}
	if step.Error != "" {
		kept.Failure = "Could not be tried"
	}
	o := step.Outcome
	if o == nil {
		return kept
	}
	kept.Status, kept.Line, kept.Duration, kept.Size = o.Response.Status, o.Response.Line, o.Response.Duration, o.Response.Size
	if o.Response.Failure != nil {
		kept.Failure = o.Response.Failure.Title
	}
	for _, result := range []*script.Result{o.Pre, o.Tests} {
		if result == nil {
			continue
		}
		switch {
		case result.Error == "":
		case kept.Failure == "":
			kept.Failure = "The script failed: " + result.Error
		default:
			// A Before script that fails is a failure to send as well, whose title
			// does not say why.
			kept.Failure += ": " + result.Error
		}
		for _, t := range result.Tests {
			kept.Tests = append(kept.Tests, Test{t.Name, t.Passed, t.Skipped, t.Error})
		}
	}
	return kept
}

type file struct {
	Version int   `json:"version"`
	Runs    []Run `json:"runs"` // The newest run is first.
}

// Store keeps the runs in a folder that only the user can read.
type Store struct {
	Dir string
}

func (s Store) files() diskfile.PerCollection {
	return diskfile.PerCollection{Dir: s.Dir, Extension: extension, What: "the runs"}
}

// List returns a collection's runs, the newest first.
func (s Store) List(collection string) ([]Run, error) {
	var f file
	if err := s.files().ReadJSON(collection, version, &f); err != nil {
		return nil, err
	}
	if f.Runs == nil {
		f.Runs = []Run{}
	}
	return f.Runs, nil
}

// Get returns one run by its number.
func (s Store) Get(collection string, number int) (Run, error) {
	all, err := s.List(collection)
	if err != nil {
		return Run{}, err
	}
	for _, run := range all {
		if run.Number == number {
			return run, nil
		}
	}
	return Run{}, fmt.Errorf("run %d is no longer kept", number)
}

// Add keeps a run, numbered after the newest, and drops the oldest runs beyond
// Max.
func (s Store) Add(collection string, run Run) (Run, error) {
	all, err := s.List(collection)
	if err != nil {
		return Run{}, err
	}
	run.Number = 1
	if len(all) > 0 {
		run.Number = all[0].Number + 1
	}
	all = append([]Run{run}, all...)
	return run, s.write(collection, all[:min(len(all), Max)])
}

// Clear forgets a collection's runs, even if they cannot be read.
func (s Store) Clear(collection string) error {
	return s.files().Remove(collection)
}

// Rename moves the runs of a collection that has been renamed.
func (s Store) Rename(from, to string) error {
	return s.files().Rename(from, to)
}

func (s Store) write(collection string, all []Run) error {
	return s.files().WriteJSON(collection, file{version, all})
}
