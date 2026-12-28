// This file holds the tools that delete, and those that put back what agents
// changed, which the user can do too.

package agents

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	agentfile "wayfare/internal/store/agents"
)

type deleteIn struct {
	Path        string `json:"path,omitempty" jsonschema:"a collection (Shop), a folder (Shop/Orders) or the path of a request"`
	Environment string `json:"environment,omitempty" jsonschema:"or the name of an environment"`
}

// Done is something that an agent changed, for the list of changes.
type Done struct {
	ID    int    `json:"id"`
	At    int64  `json:"at"` // At is in milliseconds since 1970.
	Agent string `json:"agent"`
	// What was done, such as "Delete a request", and On what.
	What   string `json:"what"`
	On     string `json:"on"`
	Undone bool   `json:"undone"`
}

type changesIn struct {
	Newest int `json:"newest,omitempty" jsonschema:"how many to give, the newest first; 20 if left out"`
}

type changesOut struct {
	Changes []Done `json:"changes"`
}

type undoIn struct {
	ID int `json:"id" jsonschema:"the id of a change, as list_changes gives it"`
}

func (s *AgentService) addUndo(server *mcp.Server) {
	tool(s, server, &mcp.Tool{Name: "delete", Annotations: &mcp.ToolAnnotations{Title: "Delete", DestructiveHint: yes(), OpenWorldHint: no()},
		Description: "Delete a request, a folder or a collection with all in it, or an environment. undo_change brings it back."}, s.remove)
	tool(s, server, &mcp.Tool{Name: "list_changes", Annotations: reads("List changes"),
		Description: "List what agents changed in the saved work, which can be undone."}, func(_ context.Context, _ *call, in changesIn) (changesOut, error) {
		all, err := s.Changes()
		return changesOut{all[:newest(in.Newest, len(all))]}, err
	})
	tool(s, server, &mcp.Tool{Name: "undo_change", Annotations: changes("Undo a change"),
		Description: "Put back what was there before a change of an agent. It is refused if something was changed there since. A request that was sent cannot be undone."}, func(_ context.Context, c *call, in undoIn) (doneOut, error) {
		return doneOut{"It is as it was before."}, s.undo(in.ID, c.agent)
	})
}

func (s *AgentService) remove(_ context.Context, c *call, in deleteIn) (doneOut, error) {
	done := doneOut{"It is deleted. undo_change brings it back."}
	if (in.Path == "") == (in.Environment == "") {
		return doneOut{}, errors.New("give either path or environment")
	}
	c.on(in.Path + in.Environment)
	if in.Environment != "" {
		e, err := s.environmentNamed(in.Environment)
		if err != nil {
			return doneOut{}, err
		}
		return done, s.change(c, []string{inEnvironments(e.ID)}, changedEnvironments, func() error { return s.app.Environments.Delete(e.ID) })
	}
	library, _, err := s.library("")
	if err != nil {
		return doneOut{}, err
	}
	what, err := kindOf(library, in.Path)
	if err != nil {
		return doneOut{}, err
	}
	scope, changed := []string{inCollections(in.Path)}, changedCollections
	remove := s.app.Collections.Delete
	switch what {
	case aFolder:
		remove = s.app.Collections.DeleteFolder
	case aCollection:
		remove = s.app.Collections.DeleteCollection
		// Its history and runs go with it, and come back with it.
		scope = append(scope, string(agentfile.History)+"/"+in.Path+".json", string(agentfile.Runs)+"/"+in.Path+".json")
		changed.History, changed.Runs = true, true
	}
	return done, s.change(c, scope, changed, func() error { return remove(in.Path) })
}

// Changes lists what agents changed, the newest first.
func (s *AgentService) Changes() ([]Done, error) {
	s.changeMu.Lock()
	defer s.changeMu.Unlock()
	kept, err := s.changes.List()
	all := make([]Done, 0, len(kept))
	for _, c := range kept {
		all = append(all, Done{c.ID, c.At, c.Agent, c.What, c.On, c.Undone})
	}
	return all, err
}

// Undo puts back what was there before a change. It is refused if something was
// changed there since.
func (s *AgentService) Undo(id int) error {
	return s.undo(id, "")
}

// undo is Undo by an agent, or by the user for "".
func (s *AgentService) undo(id int, agent string) error {
	s.changeMu.Lock()
	defer s.changeMu.Unlock()
	undone, err := s.changes.Undo(id, func(r agentfile.Rename) error {
		_, err := s.renameFolder(r)
		return err
	}, func(put func() error) error {
		// Nothing else changes these files meanwhile.
		return s.app.Collections.Alone(func() error { return s.app.Environments.Alone(put) })
	})
	if err == nil {
		s.app.Collections.Wrote(agent, undone.Requests(true))
	}
	s.emit(ChangedEvent, Changed{Collections: true, Environments: true, History: true, Runs: true})
	return err
}
