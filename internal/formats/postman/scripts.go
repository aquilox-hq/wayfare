// This file takes the scripts of one request from a collection, and notes what
// will not work when they are exported in one.

package postman

import (
	"errors"
	"fmt"
	"strings"

	"wayfare/internal/store/storage"
)

// ScriptsOf finds, in a collection read from a file, the request whose scripts
// are wanted: the one named name, whatever the case, or else the only request
// there is. A request with no scripts is refused, as there is nothing to take.
func ScriptsOf(tree storage.Tree, name string) (storage.Request, error) {
	requests := tree.AllRequests()
	if len(requests) == 0 {
		return storage.Request{}, errors.New("the file has no requests")
	}
	chosen, found := storage.Request{}, false
	for _, r := range requests {
		if strings.EqualFold(r.Name, name) {
			chosen, found = r, true
			break
		}
	}
	if !found && len(requests) == 1 {
		chosen, found = requests[0], true
	}
	if !found {
		names := make([]string, 0, len(requests))
		for _, r := range requests {
			names = append(names, r.Name)
		}
		return storage.Request{}, fmt.Errorf("the file has several requests and none is named %q: %s", name, strings.Join(names, ", "))
	}
	if strings.TrimSpace(chosen.Pre) == "" && strings.TrimSpace(chosen.Tests) == "" {
		return storage.Request{}, fmt.Errorf("the request %q in the file has no scripts", chosen.Name)
	}
	return chosen, nil
}

// ScriptNotes say what of a request's scripts will not work in Postman. The
// list is never nil, so the frontend always receives a list.
func ScriptNotes(r storage.Request) []string {
	notes := []string{}
	if strings.Contains(r.Pre+r.Tests, "wa.") {
		notes = append(notes, "Scripts that use wa.* run only in Wayfare. Use pm.* where a script must run in Postman too.")
	}
	return notes
}
