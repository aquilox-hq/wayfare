package requests

import (
	"maps"
	"slices"
	"strings"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
	"wayfare/internal/store/environment"
)

// Scripts are the two scripts of a request.
type Scripts struct {
	Pre   string `json:"pre"`   // Pre runs before the request is sent.
	Tests string `json:"tests"` // Tests runs on the response.
}

// Sent is what a send brought back: the response, and what each script found.
// A script that was not given, or not run, is nil.
type Sent struct {
	Response engine.Response `json:"response"`
	Pre      *script.Result  `json:"pre"`
	Tests    *script.Result  `json:"tests"`
}

// Scopes are the variables that the scripts of a request in a collection see.
// It is for the run service, not the frontend.
//
//wails:ignore
func (s *RequestService) Scopes(collection string, env environment.Environment) script.Scopes {
	return s.memory.Scopes(collection, env.Values())
}

// keep puts what a script changed where it belongs: the environment's variables
// in its file, and the others in memory. A problem is added to the result's
// error, as the script itself ran.
func (s *RequestService) keep(collection string, env environment.Environment, result *script.Result) {
	if !s.memory.Keep(collection, *result) {
		return
	}
	if err := s.keepEnvironment(env.ID, result); err != nil {
		result.Error = strings.TrimSpace(result.Error + "\nThe variables could not be saved: " + err.Error())
	}
}

// keepEnvironment writes the changes into the environment as it is on disk now,
// so that an edit made in the meantime is not lost.
func (s *RequestService) keepEnvironment(id string, result *script.Result) error {
	return s.environments.Change(id, func(fresh *environment.Environment) {
		for _, change := range result.Changes {
			if change.Scope != script.ScopeEnvironment {
				continue
			}
			if change.Removed {
				fresh.Unset(change.Name)
			} else {
				fresh.Set(change.Name, result.Value(change))
			}
		}
	})
}

// ScriptVariable is a variable that a script set.
type ScriptVariable struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ScriptVariables are the variables that scripts have set and that no file
// holds: those of a collection, and the global ones.
type ScriptVariables struct {
	Collection []ScriptVariable `json:"collection"`
	Globals    []ScriptVariable `json:"globals"`
}

// sorted lists variables in the order of their names.
func sorted(values map[string]string) []ScriptVariable {
	list := make([]ScriptVariable, 0, len(values))
	for _, name := range slices.Sorted(maps.Keys(values)) {
		list = append(list, ScriptVariable{name, values[name]})
	}
	return list
}

// ScriptVariables lists what scripts have set in memory, for a collection and
// for all of them.
func (s *RequestService) ScriptVariables(collection string) ScriptVariables {
	ofCollection, globals := s.memory.Values(collection)
	return ScriptVariables{Collection: sorted(ofCollection), Globals: sorted(globals)}
}

// SetScriptVariables replaces a collection's variables, or the global ones, with
// an edited list. A row with no name is left out, and of two rows with the same
// name, the last one stands.
func (s *RequestService) SetScriptVariables(scope script.Scope, collection string, variables []ScriptVariable) error {
	values := map[string]string{}
	for _, v := range variables {
		if name := strings.TrimSpace(v.Name); name != "" {
			values[name] = v.Value
		}
	}
	return s.memory.Replace(scope, collection, values)
}

// ClearScriptVariables forgets a collection's variables, or the global ones.
func (s *RequestService) ClearScriptVariables(scope script.Scope, collection string) error {
	return s.memory.Clear(scope, collection)
}
