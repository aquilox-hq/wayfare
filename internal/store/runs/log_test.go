package runs

import (
	"testing"

	"wayfare/internal/core/runner"
)

func TestLogKeepsTheLastOfEachStepInOrder(t *testing.T) {
	plan := runner.Plan{Items: []runner.Item{{Name: "a"}, {Name: "b"}}, Iterations: 2, Delay: 5, StopOnFailure: true}
	log := NewLog(plan)
	for iteration := range 2 {
		for index := range 2 {
			log.Add(runner.Step{Index: index, Iteration: iteration, State: runner.Sending})
			log.Add(runner.Step{Index: index, Iteration: iteration, State: runner.Passed})
		}
	}
	run := log.Run(runner.Summary{Passed: 4})
	if run.At == 0 || run.Iterations != 2 || run.Delay != 5 || !run.StopOnFailure || run.Summary.Passed != 4 {
		t.Errorf("got %+v", run)
	}
	if len(run.Steps) != 4 {
		t.Fatalf("got %d steps", len(run.Steps))
	}
	for i, step := range run.Steps {
		if step.Name != plan.Items[i%2].Name || step.Iteration != i/2 || step.State != runner.Passed {
			t.Errorf("step %d: got %+v", i, step)
		}
	}
}
