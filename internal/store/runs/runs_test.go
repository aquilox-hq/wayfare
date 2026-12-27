package runs

import (
	"strings"
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/runner"
	"wayfare/internal/core/script"
)

func TestNumbersRunsAndKeepsTheNewest(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	for range Max + 2 {
		if _, err := s.Add("c", Run{}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.List("c")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != Max || all[0].Number != Max+2 || all[len(all)-1].Number != 3 {
		t.Errorf("%d runs, newest %d, oldest %d", len(all), all[0].Number, all[len(all)-1].Number)
	}
	if _, err := s.Get("c", 1); err == nil {
		t.Error("got a run that was dropped")
	}
	if err := s.Rename("c", "d"); err != nil {
		t.Fatal(err)
	}
	if moved, _ := s.List("d"); len(moved) != Max {
		t.Errorf("moved %d", len(moved))
	}
	if _, err := s.List("../x"); err == nil {
		t.Error("read outside the folder")
	}
}

func TestAStepKeepsNoMessageThatMayHoldAKey(t *testing.T) {
	item := runner.Item{Name: "login", Path: "c/login.yaml", Request: engine.Request{Method: "POST"}}
	failed := runner.Step{State: runner.Failed, Outcome: &runner.Outcome{Response: engine.Response{Failure: &engine.Failure{
		Title: "Could not connect", Message: `Get "https://x?key=secret"`,
	}}}}
	kept := stepOf(failed, item)
	if kept.Failure != "Could not connect" || strings.Contains(kept.Failure+kept.Line, "secret") {
		t.Errorf("%+v", kept)
	}
	passed := runner.Step{State: runner.Passed, Outcome: &runner.Outcome{
		Response: engine.Response{Status: 200, Line: "200 OK", Duration: 12},
		Tests:    &script.Result{Tests: []script.Test{{Name: "ok", Passed: true}, {Name: "later", Skipped: true}}},
	}}
	if kept := stepOf(passed, item); kept.Status != 200 || len(kept.Tests) != 2 || kept.Method != "POST" {
		t.Errorf("%+v", kept)
	}
}

func TestJUnitReport(t *testing.T) {
	run := Run{Folder: "Posts", Iterations: 1, Steps: []Step{
		{Name: "Create", Method: "POST", State: runner.Passed, Duration: 120, Tests: []Test{{Name: "201", Passed: true}, {Name: "has id", Error: "expected id"}}},
		{Name: "Gone", Method: "GET", State: runner.Failed, Failure: "Could not connect", Tests: []Test{}},
		{Name: "Later", Method: "DELETE", State: runner.NotRun, Tests: []Test{}},
	}}
	data, err := Report("Blog", run, FormatJUnit)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(data)
	for _, want := range []string{
		`<testsuites name="Blog/Posts" tests="4" failures="2" skipped="1"`,
		`<testsuite name="Create" tests="2" failures="1" skipped="0" time="0.120"`,
		`<failure message="expected id">expected id</failure>`,
		`<testcase name="GET Gone"`,
		`<testcase name="DELETE Later"`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("missing %s in\n%s", want, xml)
		}
	}
	if _, err := Report("Blog", run, Format("pdf")); err == nil {
		t.Error("wrote an unknown format")
	}
}
