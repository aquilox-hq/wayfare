package runs

import (
	"time"

	"wayfare/internal/core/runner"
)

// Log gathers the steps of a run as they are reported, to keep the run or write its
// report once it has ended.
type Log struct {
	plan    runner.Plan
	started time.Time
	steps   []Step // Those of each iteration follow those of the one before.
}

// NewLog starts the log of a run that starts now.
func NewLog(plan runner.Plan) *Log {
	return &Log{plan: plan, started: time.Now(), steps: make([]Step, len(plan.Items)*plan.Iterations)}
}

// Add notes how a step is now, over what was noted of it before.
func (l *Log) Add(step runner.Step) {
	l.steps[step.Iteration*len(l.plan.Items)+step.Index] = stepOf(step, l.plan.Items[step.Index])
}

// Run is the run as it is kept. The caller adds what the plan does not say: its
// folder, its environment, and whether variables were kept.
func (l *Log) Run(summary runner.Summary) Run {
	return Run{
		At: l.started.UnixMilli(), Iterations: l.plan.Iterations, Delay: l.plan.Delay, StopOnFailure: l.plan.StopOnFailure,
		Summary: summary, Steps: l.steps,
	}
}
