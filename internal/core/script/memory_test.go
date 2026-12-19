package script

import (
	"fmt"
	"strings"
	"testing"
)

func TestMergedLetsTheMostSpecificScopeWin(t *testing.T) {
	scopes := Scopes{
		Globals:     map[string]string{"a": "global", "b": "global", "c": "global", "d": "global"},
		Collection:  map[string]string{"b": "collection", "c": "collection", "d": "collection"},
		Environment: map[string]string{"c": "environment", "d": "environment"},
		Local:       map[string]string{"d": "local"},
	}
	got := scopes.Merged()
	want := map[string]string{"a": "global", "b": "collection", "c": "environment", "d": "local"}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s = %q, want %q", name, got[name], value)
		}
	}
}

func TestMemoryKeepsWhatAScriptChanged(t *testing.T) {
	var m Memory
	result := Result{
		Changes: []Change{
			{Scope: ScopeCollection, Name: "page"},
			{Scope: ScopeGlobals, Name: "who"},
			{Scope: ScopeCollection, Name: "gone", Removed: true},
		},
		Scopes: Scopes{Collection: map[string]string{"page": "2"}, Globals: map[string]string{"who": "all"}},
	}
	if m.Keep("c", result) {
		t.Errorf("no environment variable changed")
	}
	scopes := m.Scopes("c", map[string]string{"base": "x"})
	if scopes.Collection["page"] != "2" || scopes.Globals["who"] != "all" || scopes.Environment["base"] != "x" {
		t.Errorf("got %+v", scopes)
	}
	// another collection shares only the globals
	if other := m.Scopes("d", nil); len(other.Collection) != 0 || other.Globals["who"] != "all" {
		t.Errorf("another collection: %+v", other)
	}
	// a change to the environment is left to the caller
	if !m.Keep("c", Result{Changes: []Change{{Scope: ScopeEnvironment, Name: "token"}}}) {
		t.Errorf("the environment changed")
	}
}

func TestMemoryHandsOutCopies(t *testing.T) {
	var m Memory
	if err := m.Replace(ScopeCollection, "c", map[string]string{"a": "1"}); err != nil {
		t.Fatal(err)
	}
	scopes := m.Scopes("c", nil)
	scopes.Collection["a"] = "changed"
	collection, _ := m.Values("c")
	collection["a"] = "changed too"
	if again, _ := m.Values("c"); again["a"] != "1" {
		t.Errorf("got %q", again["a"])
	}
}

func TestMemoryReplacesAndClears(t *testing.T) {
	var m Memory
	if err := m.Replace(ScopeGlobals, "", map[string]string{"g": "x"}); err != nil {
		t.Fatal(err)
	}
	if err := m.Replace(ScopeCollection, "c", map[string]string{"a": "1"}); err != nil {
		t.Fatal(err)
	}
	if err := m.Clear(ScopeCollection, "c"); err != nil {
		t.Fatal(err)
	}
	if collection, globals := m.Values("c"); len(collection) != 0 || globals["g"] != "x" {
		t.Errorf("after clearing the collection's: %v, %v", collection, globals)
	}
	if err := m.Clear(ScopeGlobals, ""); err != nil {
		t.Fatal(err)
	}
	if _, globals := m.Values("c"); len(globals) != 0 {
		t.Errorf("after clearing the globals: %v", globals)
	}
	if m.Replace(ScopeEnvironment, "c", nil) == nil || m.Clear(ScopeEnvironment, "c") == nil {
		t.Errorf("the environment is not kept in memory")
	}
}

func TestMemoryKeepsAScriptsLimits(t *testing.T) {
	var m Memory
	if err := m.Replace(ScopeGlobals, "", map[string]string{"big": strings.Repeat("x", MaxValue+1)}); err == nil {
		t.Errorf("a value over the limit")
	}
	many := map[string]string{}
	for i := range MaxVariables + 1 {
		many[fmt.Sprintf("v%d", i)] = ""
	}
	if err := m.Replace(ScopeCollection, "c", many); err == nil {
		t.Errorf("more variables than a script may have")
	}
}
