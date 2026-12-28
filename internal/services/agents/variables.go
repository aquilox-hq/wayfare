// This file holds the tools that make environments and set variables.

package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/core/script"
	"wayfare/internal/services/requests"
	agentfile "wayfare/internal/store/agents"
	"wayfare/internal/store/environment"
)

type environmentIn struct {
	Name     string `json:"name" jsonschema:"the name it gets"`
	CopyOf   string `json:"copyOf,omitempty" jsonschema:"make it a copy of this environment, with its secret values"`
	RenameOf string `json:"renameOf,omitempty" jsonschema:"rename this environment instead of making one"`
}

type variableIn struct {
	Name   string  `json:"name"`
	Value  *string `json:"value,omitempty" jsonschema:"left out, the value stays as it is"`
	Secret *bool   `json:"secret,omitempty" jsonschema:"true stores it encrypted and never shows it to you; only the user can undo that"`
	Remove bool    `json:"remove,omitempty"`
}

type variablesIn struct {
	Environment string       `json:"environment,omitempty" jsonschema:"the name of an environment"`
	Collection  string       `json:"collection,omitempty" jsonschema:"or a collection, whose variables last until Wayfare closes"`
	Global      bool         `json:"global,omitempty" jsonschema:"or true for all collections, until Wayfare closes"`
	Variables   []variableIn `json:"variables"`
}

func (s *AgentService) addVariables(server *mcp.Server) {
	tool(s, server, &mcp.Tool{Name: "save_environment", Annotations: changes("Save an environment"),
		Description: "Make an environment, empty or as a copy of another, or rename one. The user chooses which one is in use; name it in send_request and run_collection."}, s.saveEnvironment)
	tool(s, server, &mcp.Tool{Name: "set_variables", Annotations: changes("Set variables"),
		Description: "Set or remove variables. Mark a token, password or key as secret. Those of an environment are saved and can be undone."}, s.setVariables)
}

// inEnvironments is the scope of an environment.
func inEnvironments(id string) string { return string(agentfile.Environments) + "/" + id + ".yaml" }

var changedEnvironments = Changed{Environments: true}

func (s *AgentService) saveEnvironment(_ context.Context, c *call, in environmentIn) (variablesOut, error) {
	c.on(in.Name)
	if strings.TrimSpace(in.Name) == "" || in.CopyOf != "" && in.RenameOf != "" {
		return variablesOut{}, errors.New("give a name, and at most one of copyOf and renameOf")
	}
	var from environment.Environment
	var err error
	if other := in.CopyOf + in.RenameOf; other != "" {
		if from, err = s.environmentNamed(other); err != nil {
			return variablesOut{}, err
		}
	}
	if in.RenameOf != "" {
		err := s.change(c, []string{inEnvironments(from.ID)}, changedEnvironments, func() error {
			from.Name = in.Name
			return s.app.Environments.Save(from)
		})
		if err != nil {
			return variablesOut{}, err
		}
		return s.shownVariables(from)
	}
	from.Name = in.Name
	err = s.change(c, []string{string(agentfile.Environments)}, changedEnvironments, func() (err error) {
		from, err = s.app.Environments.Add(from)
		return err
	})
	if err != nil {
		return variablesOut{}, err
	}
	return s.shownVariables(from)
}

func (s *AgentService) setVariables(_ context.Context, c *call, in variablesIn) (variablesOut, error) {
	places := 0
	for _, given := range []bool{in.Environment != "", in.Collection != "", in.Global} {
		if given {
			places++
		}
	}
	if places != 1 || len(in.Variables) == 0 {
		return variablesOut{}, errors.New("give variables, and one of environment, collection or global")
	}
	for _, v := range in.Variables {
		if strings.TrimSpace(v.Name) == "" {
			return variablesOut{}, errors.New("each variable needs a name")
		}
		if v.Value != nil && strings.Contains(*v.Value, agentrules.Hidden) {
			return variablesOut{}, fmt.Errorf("%s: %s stands for a value that is not shown to you, so it cannot be set", v.Name, agentrules.Hidden)
		}
	}
	if in.Environment == "" {
		return s.setInMemory(c, in)
	}
	e, err := s.environmentNamed(in.Environment)
	if err != nil {
		return variablesOut{}, err
	}
	c.on(e.Name)
	// Tried on a copy first, so that what is refused does not write the file.
	trial := e
	trial.Variables = slices.Clone(e.Variables)
	if err := setIn(&trial, in.Variables); err != nil {
		return variablesOut{}, err
	}
	var refused error
	err = s.change(c, []string{inEnvironments(e.ID)}, changedEnvironments, func() error {
		err := s.app.Environments.Change(e.ID, func(fresh *environment.Environment) {
			// Checked again, on the file as it is now.
			before := *fresh
			before.Variables = slices.Clone(fresh.Variables)
			if fresh.Protected {
				refused = fmt.Errorf("the environment %q is protected, so agents cannot use or change it", fresh.Name)
			} else {
				refused = setIn(fresh, in.Variables)
			}
			if refused != nil {
				*fresh = before
			}
			e = *fresh
		})
		return errors.Join(refused, err)
	})
	if err != nil {
		return variablesOut{}, err
	}
	return s.shownVariables(e)
}

// setIn sets variables in an environment. A mark as secret is only ever added, or
// an agent could take one off and read the value.
func setIn(e *environment.Environment, variables []variableIn) error {
	for _, v := range variables {
		name := strings.TrimSpace(v.Name)
		same := func(other environment.Variable) bool { return strings.TrimSpace(other.Key) == name }
		if v.Remove {
			e.Unset(name)
			continue
		}
		there := slices.ContainsFunc(e.Variables, same)
		if v.Secret != nil && !*v.Secret && slices.ContainsFunc(e.Variables, func(other environment.Variable) bool { return same(other) && other.Secret }) {
			return fmt.Errorf("%s is a secret, and only the user can change that, in Wayfare", name)
		}
		if v.Value != nil {
			e.Set(name, *v.Value)
		} else if !there {
			e.Variables = append(e.Variables, environment.Variable{Key: name})
		}
		if v.Secret != nil && *v.Secret {
			// All of the name, as one that is not in use may hold an old value.
			for i := range e.Variables {
				if same(e.Variables[i]) {
					e.Variables[i].Secret = true
				}
			}
		}
	}
	return nil
}

// setInMemory sets the variables of a collection, or the global ones, which have
// no file, and so nothing to undo.
func (s *AgentService) setInMemory(c *call, in variablesIn) (variablesOut, error) {
	scope, place := script.ScopeGlobals, "all collections"
	if in.Collection != "" {
		if _, _, err := s.library(in.Collection); err != nil {
			return variablesOut{}, err
		}
		scope, place = script.ScopeCollection, in.Collection
	}
	c.on(place)
	s.changeMu.Lock()
	defer s.changeMu.Unlock()
	now := s.app.Requests.ScriptVariables(in.Collection)
	list := now.Globals
	if scope == script.ScopeCollection {
		list = now.Collection
	}
	for _, v := range in.Variables {
		if v.Secret != nil && *v.Secret {
			return variablesOut{}, fmt.Errorf("%s: only a variable of an environment can be a secret", v.Name)
		}
		if !v.Remove && v.Value == nil {
			return variablesOut{}, fmt.Errorf("%s: give its value", v.Name)
		}
		list = slices.DeleteFunc(list, func(other requests.ScriptVariable) bool { return other.Name == strings.TrimSpace(v.Name) })
		if !v.Remove {
			list = append(list, requests.ScriptVariable{Name: v.Name, Value: *v.Value})
		}
	}
	if err := s.app.Requests.SetScriptVariables(scope, in.Collection, list); err != nil {
		return variablesOut{}, err
	}
	s.emit(ChangedEvent, changedEnvironments)
	shown := environment.Environment{Name: place}
	for _, v := range list {
		shown.Variables = append(shown.Variables, environment.Variable{Key: v.Name, Value: v.Value})
	}
	return s.shownVariables(shown)
}
