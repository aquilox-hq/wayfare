package postman

import (
	"strings"
	"testing"

	"wayfare/internal/store/storage"
)

func TestScriptsOfFindsTheRequestByName(t *testing.T) {
	tree := storage.Tree{
		Requests: []storage.Request{{Name: "A", Tests: "a();"}},
		Folders:  []storage.Folder{{Name: "f", Requests: []storage.Request{{Name: "B", Tests: "b();"}, {Name: "C"}}}},
	}
	if got, err := ScriptsOf(tree, "b"); err != nil || got.Tests != "b();" {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := ScriptsOf(tree, "Z"); err == nil || !strings.Contains(err.Error(), "A, B, C") {
		t.Errorf("no match: %v", err)
	}
	if _, err := ScriptsOf(tree, "C"); err == nil || !strings.Contains(err.Error(), "no scripts") {
		t.Errorf("no scripts: %v", err)
	}
	if _, err := ScriptsOf(storage.Tree{}, "x"); err == nil {
		t.Errorf("no requests")
	}
}

func TestScriptsOfTakesTheOnlyRequest(t *testing.T) {
	tree := storage.Tree{Requests: []storage.Request{{Name: "Login", Pre: "p();"}}}
	if got, err := ScriptsOf(tree, "Another name"); err != nil || got.Name != "Login" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestScriptNotesWarnOfWayfareScripts(t *testing.T) {
	if notes := ScriptNotes(storage.Request{Tests: "pm.test('ok', () => {});"}); notes == nil || len(notes) != 0 {
		t.Errorf("pm.* only: %q", notes)
	}
	if notes := ScriptNotes(storage.Request{Pre: "wa.variables.set('a', 1);"}); len(notes) != 1 {
		t.Errorf("wa.*: %q", notes)
	}
}
