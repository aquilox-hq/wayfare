package cli

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/runner"
	"wayfare/internal/core/script"
)

// maxName is the widest that the column of names grows to make the others line up.
const maxName = 40

// The colours, as terminals take them.
const (
	red   = "\x1b[31m"
	green = "\x1b[32m"
	reset = "\x1b[0m"
)

// detail is how much is written of a run.
type detail int

const (
	eachRequest  detail = iota // A line for each request, and why it failed.
	failuresOnly               // The requests that failed, and the summary.
	everyTest                  // Also each test, and where the time went.
)

// printer writes how a run goes. The logs of a pipeline are often public, so it
// never writes an address, a header, a body or the value of a variable. What a
// script or a failed test says is written, and may quote the response.
type printer struct {
	out    io.Writer
	plan   runner.Plan
	colour bool
	detail detail
	name   int // The width of the column of names.
}

func newPrinter(out io.Writer, plan runner.Plan, detail detail) printer {
	p := printer{out: out, plan: plan, colour: takesColour(out), detail: detail}
	for _, item := range plan.Items {
		p.name = max(p.name, min(utf8.RuneCountInString(plain(item.Name)), maxName))
	}
	return p
}

// takesColour says whether out is a terminal whose user has not refused
// colours. An older Windows console would show their codes, so none are used
// there.
func takesColour(out io.Writer) bool {
	file, ok := out.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" || runtime.GOOS == "windows" {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// plain puts text on one line, without the control characters that could move a
// terminal's cursor. Names and messages come from files and servers.
func plain(text string) string {
	return strings.Join(strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}), " ")
}

func count(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return strconv.Itoa(n) + " " + what + "s"
}

func (p printer) heading(collection, folder string) {
	if p.detail == failuresOnly {
		return
	}
	title := plain(collection)
	if folder != "" {
		title += " / " + plain(folder)
	}
	fmt.Fprintf(p.out, "%s   %s\n\n", title, count(len(p.plan.Items), "request"))
}

// step writes a request that has passed or failed, on one line, and under it
// what failed.
func (p printer) step(s runner.Step) {
	if s.State == runner.Sending && s.Index == 0 && p.plan.Iterations > 1 && p.detail != failuresOnly {
		fmt.Fprintf(p.out, "Iteration %d of %d\n", s.Iteration+1, p.plan.Iterations)
	}
	if s.State != runner.Passed && s.State != runner.Failed || s.State == runner.Passed && p.detail == failuresOnly {
		return
	}
	mark, colour := "✓ passed", green
	if s.State == runner.Failed {
		mark, colour = "✗ failed", red
	}
	if p.colour {
		mark = colour + mark + reset
	}
	var outcome runner.Outcome
	if s.Outcome != nil {
		outcome = *s.Outcome
	}
	status, took := "-", "-"
	if outcome.Response.Status != 0 {
		status, took = strconv.Itoa(outcome.Response.Status), fmt.Sprintf("%.0f ms", outcome.Response.Duration)
	}
	item := p.plan.Items[s.Index]
	fmt.Fprintf(p.out, "  %s  %-7s %-*s  %3s  %8s   %s\n", mark, plain(item.Request.Method), p.name, plain(item.Name), status, took, testCount(item, outcome))
	if p.detail == everyTest {
		p.more(outcome)
	}
	for _, reason := range reasons(s, outcome) {
		// The dash keeps a message from starting its line, where some pipelines
		// read commands ("::error").
		fmt.Fprintf(p.out, "      - %s\n", plain(reason))
	}
}

// more writes what --verbose adds: the size, where the time went, and the tests
// that did not fail. Those that failed are written after it, with the reason.
func (p printer) more(o runner.Outcome) {
	if r := o.Response; r.Status != 0 {
		parts := []string{count(int(r.Size), "byte")}
		if r.Attempts > 1 {
			parts = append(parts, "sent "+count(r.Attempts, "time"))
		}
		if len(r.Hops) > 1 {
			parts = append(parts, count(len(r.Hops)-1, "redirect"))
		}
		for _, t := range r.Timing {
			parts = append(parts, fmt.Sprintf("%s %.0f ms", t.Phase, t.End-t.Start))
		}
		fmt.Fprintf(p.out, "      %s\n", strings.Join(parts, ", "))
	}
	for _, r := range results(o) {
		for _, t := range r.Tests {
			switch {
			case t.Skipped:
				fmt.Fprintf(p.out, "      - skipped: %s\n", plain(t.Name))
			case t.Passed:
				fmt.Fprintf(p.out, "      ✓ %s\n", plain(t.Name))
			}
		}
	}
}

func results(o runner.Outcome) []script.Result {
	var all []script.Result
	for _, r := range []*script.Result{o.Pre, o.Tests} {
		if r != nil {
			all = append(all, *r)
		}
	}
	return all
}

func testCount(item runner.Item, o runner.Outcome) string {
	// The script on the response does not run when there is none.
	if o.Tests == nil && strings.TrimSpace(item.Tests) != "" {
		return "tests not run"
	}
	passed, total := 0, 0
	for _, r := range results(o) {
		for _, t := range r.Tests {
			if t.Skipped {
				continue
			}
			total++
			if t.Passed {
				passed++
			}
		}
	}
	if total == 0 {
		return "no tests"
	}
	return fmt.Sprintf("%d of %s", passed, count(total, "test"))
}

// reasons says why a step failed, and nothing for one that passed.
func reasons(s runner.Step, o runner.Outcome) []string {
	var all []string
	if s.Error != "" {
		all = append(all, "Could not be tried")
	}
	if f := o.Response.Failure; f != nil {
		reason := f.Title
		// The other messages may quote the address; this one names the variable.
		if f.Kind == engine.FailureVariable {
			reason += ": " + f.Message
		}
		all = append(all, reason)
	}
	for _, r := range results(o) {
		if r.Error != "" {
			all = append(all, "Script error: "+r.Error)
		}
		for _, t := range r.Tests {
			if !t.Passed && !t.Skipped {
				all = append(all, t.Name+": "+t.Error)
			}
		}
	}
	return all
}

func (p printer) summary(s runner.Summary) {
	line := fmt.Sprintf("%d passed, %d failed", s.Passed, s.Failed)
	if s.NotRun > 0 {
		line += fmt.Sprintf(", %d not run", s.NotRun)
	}
	if total := s.TestsPassed + s.TestsFailed; total > 0 {
		line += fmt.Sprintf(". %d of %s passed", s.TestsPassed, count(total, "test"))
	} else {
		line += ". No tests"
	}
	if p.detail != failuresOnly || s.Failed > 0 {
		line = "\n" + line // Set apart from the requests above it.
	}
	fmt.Fprintf(p.out, "%s. %.1f s\n", line, float64(s.Millis)/1000)
}
