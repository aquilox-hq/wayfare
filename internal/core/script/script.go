// Package script runs the scripts of a request: one before it is sent, and one
// on its response. It knows nothing about the app. A script is JavaScript, run
// by goja, which gives it no network, no files and nothing of the app. It reads
// what it is given, and changes only the variables it is given.
package script

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/dop251/goja"

	"wayfare/internal/core/engine"
)

const (
	// TimeLimit is how long a script may run.
	TimeLimit = 5 * time.Second
	// MaxLogs is the most console lines that are kept.
	MaxLogs = 1000
	// MaxVariables is the most variables a script can leave in one scope.
	MaxVariables = 2000
	// MaxValue is the longest value, in bytes, a script can give a variable.
	MaxValue = 1 << 20
	// MaxBody is the longest response body, in bytes, a script can read. One
	// longer would take several times its size in memory, and rarely be
	// parsed within the time limit.
	MaxBody = 10 << 20
)

//go:embed prelude.js
var prelude string

// Event says when a script runs. The names are those Postman uses.
type Event string

const (
	// Before is run before the request is sent.
	Before Event = "prerequest"
	// After is run on the response.
	After Event = "test"
)

// Scope says which variables a script refers to.
type Scope string

// The scopes, from the one that wins to the one that loses.
const (
	// scopeLocal lasts for one send and is never reported as a change, so it
	// is not a Scope.
	scopeLocal = "local"
	// ScopeEnvironment is saved in the environment's file.
	ScopeEnvironment Scope = "environment"
	// ScopeCollection and ScopeGlobals have no file, so the caller keeps them.
	ScopeCollection Scope = "collection"
	ScopeGlobals    Scope = "globals"
)

// Scopes are the variables a script can read and change. Run works on copies.
type Scopes struct {
	// Local variables last for one send, from the Before script to the After
	// script.
	Local       map[string]string `json:"-"`
	Environment map[string]string `json:"-"`
	Collection  map[string]string `json:"-"`
	Globals     map[string]string `json:"-"`
}

// Request is what a script is told about the request.
type Request struct {
	Method  string
	URL     string
	Headers []engine.Header
	Body    string
}

// Input is everything a script can see.
type Input struct {
	Event   Event
	Request Request
	// Response is nil for a Before script.
	Response *engine.Response
	// ReadBody reads the whole of Response's body, when Body holds only its
	// start; nil if it was not kept. It is called only if the script reads the
	// body, and never for one longer than MaxBody.
	ReadBody func() (string, error)
	Scopes   Scopes
	// HasEnvironment says that an environment is in use. Without one, a script
	// can read variables but has nowhere to save one.
	HasEnvironment bool
}

// Test is the outcome of one test() call.
type Test struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Skipped bool   `json:"skipped"` // Skipped says that test.skip kept it from running.
	Error   string `json:"error"`   // Error says why it failed; it is empty if it passed.
}

// Change is a variable that a script set or removed.
type Change struct {
	Scope   Scope  `json:"scope"`
	Name    string `json:"name"`
	Removed bool   `json:"removed"`
}

// Level says which console method wrote a line.
type Level string

// The console methods a script can call.
const (
	LevelLog   Level = "log"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
	LevelDebug Level = "debug"
)

// levelOf reads the level a script passed. The script could pass anything, so
// a name that is not a level counts as log.
func levelOf(name string) Level {
	switch level := Level(name); level {
	case LevelLog, LevelInfo, LevelWarn, LevelError, LevelDebug:
		return level
	}
	return LevelLog
}

// Log is one line a script wrote to the console.
type Log struct {
	Level Level  `json:"level"`
	Text  string `json:"text"`
}

// Result is what a run found. Error is set when the script itself could not
// run to its end, because of a syntax error, a throw outside a test, or the
// time limit.
// The tests that finished before then are still in Tests.
type Result struct {
	Tests []Test `json:"tests"`
	Logs  []Log  `json:"logs"`
	Error string `json:"error"`
	// Changes are the variables set or removed, other than local ones.
	Changes []Change `json:"changes"`
	// Millis is how long the run took, in milliseconds.
	Millis int64 `json:"millis"`
	// Scopes are the variables as the script left them.
	Scopes Scopes `json:"-"`
}

// Value is the value that a change left the variable with.
func (r Result) Value(c Change) string {
	switch c.Scope {
	case ScopeEnvironment:
		return r.Scopes.Environment[c.Name]
	case ScopeCollection:
		return r.Scopes.Collection[c.Name]
	default:
		return r.Scopes.Globals[c.Name]
	}
}

// Run runs source. It never fails: a script that goes wrong is reported in the
// Result. Cancelling ctx stops the script at once, as the time limit does.
func Run(ctx context.Context, source string, in Input) Result {
	start := time.Now()
	result := run(ctx, source, in, TimeLimit)
	result.Millis = time.Since(start).Milliseconds()
	return result
}

func run(ctx context.Context, source string, in Input, limit time.Duration) Result {
	result := Result{Tests: []Test{}, Logs: []Log{}, Changes: []Change{}}
	vm := goja.New()
	scopes := map[Scope]map[string]string{
		scopeLocal:       maps.Clone(in.Scopes.Local),
		ScopeEnvironment: maps.Clone(in.Scopes.Environment),
		ScopeCollection:  maps.Clone(in.Scopes.Collection),
		ScopeGlobals:     maps.Clone(in.Scopes.Globals),
	}
	for name, values := range scopes {
		if values == nil {
			scopes[name] = map[string]string{}
		}
	}
	before := map[Scope]map[string]string{
		ScopeEnvironment: maps.Clone(scopes[ScopeEnvironment]),
		ScopeCollection:  maps.Clone(scopes[ScopeCollection]),
		ScopeGlobals:     maps.Clone(scopes[ScopeGlobals]),
	}

	fail := func(format string, args ...any) { panic(vm.NewTypeError(fmt.Sprintf(format, args...))) }
	variables := func(call goja.FunctionCall) map[string]string {
		values, ok := scopes[Scope(call.Argument(0).String())]
		if !ok {
			fail("unknown scope %s", call.Argument(0))
		}
		return values
	}
	writable := func(call goja.FunctionCall) map[string]string {
		values := variables(call)
		if Scope(call.Argument(0).String()) == ScopeEnvironment && !in.HasEnvironment {
			fail("No environment is chosen, so there is nowhere to save the variable. Choose one first.")
		}
		return values
	}
	// setErr is the first error from giving the script a value. It stops the
	// script from starting.
	var setErr error
	set := func(name string, value any) {
		if err := vm.Set(name, value); err != nil && setErr == nil {
			setErr = err
		}
	}
	set("__vget", func(call goja.FunctionCall) goja.Value {
		if value, ok := variables(call)[call.Argument(1).String()]; ok {
			return vm.ToValue(value)
		}
		return goja.Undefined()
	})
	set("__vset", func(call goja.FunctionCall) goja.Value {
		values, name, value := writable(call), call.Argument(1).String(), call.Argument(2).String()
		if len(value) > MaxValue {
			fail("The value of %s is longer than %d bytes.", name, MaxValue)
		}
		if _, exists := values[name]; !exists && len(values) >= MaxVariables {
			fail("There can be no more than %d variables.", MaxVariables)
		}
		values[name] = value
		return goja.Undefined()
	})
	set("__vunset", func(call goja.FunctionCall) goja.Value {
		delete(writable(call), call.Argument(1).String())
		return goja.Undefined()
	})
	set("__vclear", func(call goja.FunctionCall) goja.Value {
		clear(writable(call))
		return goja.Undefined()
	})
	set("__vall", func(call goja.FunctionCall) goja.Value {
		all := vm.NewObject()
		for name, value := range variables(call) {
			_ = all.Set(name, value)
		}
		return all
	})

	data, err := json.Marshal(inputValues(in))
	if err != nil {
		result.Error = "The script could not start: " + err.Error()
		return result
	}
	set("__input", string(data))
	set("__body", func() string {
		r := in.Response
		if r.Shown == r.Size {
			return r.Body // the whole of it
		}
		if why := unreadable(in); why != "" {
			fail("%s", why)
		}
		body, err := in.ReadBody()
		if err != nil {
			fail("The body could not be read: %s.", err)
		}
		return body
	})
	set("__log", func(level, line string) {
		if len(result.Logs) < MaxLogs {
			result.Logs = append(result.Logs, Log{levelOf(level), line})
		}
	})
	set("__test", func(call goja.FunctionCall) goja.Value {
		name := call.Argument(0).String()
		if call.Argument(2).ToBoolean() {
			result.Tests = append(result.Tests, Test{Name: name, Skipped: true})
			return goja.Undefined()
		}
		fn, ok := goja.AssertFunction(call.Argument(1))
		if !ok {
			panic(vm.NewTypeError("test(name, fn) needs a function"))
		}
		_, err := fn(goja.Undefined())
		var stopped *goja.InterruptedError
		if errors.As(err, &stopped) {
			return goja.Undefined() // The run reports the interrupt itself.
		}
		t := Test{Name: name, Passed: err == nil}
		if err != nil {
			t.Error = message(err)
		}
		result.Tests = append(result.Tests, t)
		return goja.Undefined()
	})

	// The interrupt stays set once raised, so a script cannot carry on after it.
	timer := time.AfterFunc(limit, func() { vm.Interrupt("time limit") })
	defer timer.Stop()
	cancelled := context.AfterFunc(ctx, func() { vm.Interrupt("cancelled") })
	defer cancelled()

	if setErr != nil {
		result.Error = "The script could not start: " + setErr.Error()
	} else if _, err := vm.RunString(prelude); err != nil {
		result.Error = "The script could not start: " + message(err)
	} else if _, err := vm.RunString(source); err != nil {
		var stopped *goja.InterruptedError
		switch {
		case errors.As(err, &stopped) && ctx.Err() != nil:
			result.Error = "The script was stopped, as the send was cancelled."
		case errors.As(err, &stopped):
			result.Error = fmt.Sprintf("The script ran for more than %s and was stopped.", limit)
		default:
			result.Error = message(err)
		}
	}

	result.Scopes = Scopes{
		Local:       scopes[scopeLocal],
		Environment: scopes[ScopeEnvironment],
		Collection:  scopes[ScopeCollection],
		Globals:     scopes[ScopeGlobals],
	}
	for _, name := range []Scope{ScopeEnvironment, ScopeCollection, ScopeGlobals} {
		result.Changes = append(result.Changes, changes(name, before[name], scopes[name])...)
	}
	return result
}

// changes lists what differs between two states of a scope, by name.
func changes(scope Scope, before, after map[string]string) []Change {
	var found []Change
	for _, name := range slices.Sorted(maps.Keys(after)) {
		if old, ok := before[name]; !ok || old != after[name] {
			found = append(found, Change{Scope: scope, Name: name})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(before)) {
		if _, ok := after[name]; !ok {
			found = append(found, Change{Scope: scope, Name: name, Removed: true})
		}
	}
	return found
}

// inputValues is what goes into the script as plain values.
func inputValues(in Input) map[string]any {
	pairs := func(headers []engine.Header) []any {
		list := make([]any, 0, len(headers))
		for _, h := range headers {
			list = append(list, map[string]any{"key": h.Key, "value": h.Value})
		}
		return list
	}
	values := map[string]any{
		"event": string(in.Event),
		"request": map[string]any{
			"method":  in.Request.Method,
			"url":     in.Request.URL,
			"headers": pairs(in.Request.Headers),
			"body":    in.Request.Body,
		},
		"response": nil,
	}
	if r := in.Response; r != nil {
		cookies := make([]any, 0, len(r.Cookies))
		for _, c := range r.Cookies {
			cookies = append(cookies, map[string]any{"name": c.Name, "value": c.Value, "domain": c.Domain, "path": c.Path, "removed": c.Removed})
		}
		values["response"] = map[string]any{
			"status":     r.Status,
			"line":       r.Line,
			"statusText": strings.TrimSpace(strings.TrimPrefix(r.Line, fmt.Sprint(r.Status))),
			"headers":    pairs(r.Headers),
			"cookies":    cookies,
			"time":       r.Duration,
			"size":       r.Size,
		}
	}
	return values
}

// unreadable says why a script cannot have the whole of a body that Body
// holds only the start of, or "" if it can.
func unreadable(in Input) string {
	r := in.Response
	switch {
	case r.Stopped || r.Size > MaxBody:
		return fmt.Sprintf("The body is %s; a script reads at most %s.", megabytes(r.Size), megabytes(MaxBody))
	case in.ReadBody == nil:
		return fmt.Sprintf("Only the first %s of the %s body was kept, so a script cannot read it.", megabytes(int64(len(r.Body))), megabytes(r.Size))
	}
	return ""
}

// megabytes writes a size as the screen does (lib/format.ts, formatSize).
func megabytes(size int64) string {
	return fmt.Sprintf("%.1f MB", float64(size)/(1<<20))
}

// message is the text of an error. For a throw, it is what was thrown.
func message(err error) string {
	var thrown *goja.Exception
	if !errors.As(err, &thrown) {
		return err.Error()
	}
	if o, ok := thrown.Value().(*goja.Object); ok {
		if m := o.Get("message"); m != nil && !goja.IsUndefined(m) {
			return m.String()
		}
	}
	return thrown.Value().String()
}
