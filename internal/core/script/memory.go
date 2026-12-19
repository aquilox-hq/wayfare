package script

import (
	"errors"
	"fmt"
	"maps"
	"sync"

	"wayfare/internal/core/engine"
)

// Merged is every scope in one, the most specific winning.
func (s Scopes) Merged() map[string]string {
	all := map[string]string{}
	for _, values := range []map[string]string{s.Globals, s.Collection, s.Environment, s.Local} {
		maps.Copy(all, values)
	}
	return all
}

// RequestOf is what a script is told of a request.
func RequestOf(r engine.Request) Request {
	return Request{Method: r.Method, URL: r.URL, Headers: r.Headers, Body: r.Body}
}

// errNotInMemory is returned for a scope that Memory does not keep.
var errNotInMemory = errors.New("only collection and global variables are kept in memory")

// Memory keeps the variables that scripts set and that have no file to live
// in: each collection's, and the global ones. They last until the app closes.
// The zero value is ready to use, and sends running at once may share it.
type Memory struct {
	mu          sync.Mutex
	globals     map[string]string
	collections map[string]map[string]string
}

// ofCollection is the map of a collection's variables, made if need be. The
// caller holds the lock.
func (m *Memory) ofCollection(collection string) map[string]string {
	if m.collections == nil {
		m.collections = map[string]map[string]string{}
	}
	if m.collections[collection] == nil {
		m.collections[collection] = map[string]string{}
	}
	return m.collections[collection]
}

// ofGlobals is the map of the global variables, made if need be. The caller
// holds the lock.
func (m *Memory) ofGlobals() map[string]string {
	if m.globals == nil {
		m.globals = map[string]string{}
	}
	return m.globals
}

// Scopes are the variables that the scripts of a request in a collection see,
// given the values of the environment in use. They are copies.
func (m *Memory) Scopes(collection string, environment map[string]string) Scopes {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Scopes{
		Local:       map[string]string{},
		Environment: environment,
		Collection:  maps.Clone(m.ofCollection(collection)),
		Globals:     maps.Clone(m.globals),
	}
}

// Keep puts what a script changed in a collection's variables and the global
// ones. It says whether the script also changed the environment's, which have
// a file, so the caller keeps them.
func (m *Memory) Keep(collection string, result Result) (environmental bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, change := range result.Changes {
		var values map[string]string
		switch change.Scope {
		case ScopeCollection:
			values = m.ofCollection(collection)
		case ScopeGlobals:
			values = m.ofGlobals()
		default:
			environmental = true
			continue
		}
		if change.Removed {
			delete(values, change.Name)
		} else {
			values[change.Name] = result.Value(change)
		}
	}
	return environmental
}

// Values are copies of a collection's variables and of the global ones.
func (m *Memory) Values(collection string) (ofCollection, globals map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.ofCollection(collection)), maps.Clone(m.ofGlobals())
}

// Replace sets a collection's variables, or the global ones, to values. The
// limits are those a script has, so that a script reading them still runs.
func (m *Memory) Replace(scope Scope, collection string, values map[string]string) error {
	if scope != ScopeCollection && scope != ScopeGlobals {
		return errNotInMemory
	}
	for name, value := range values {
		if len(value) > MaxValue {
			return fmt.Errorf("the value of %s is longer than %d bytes", name, MaxValue)
		}
	}
	if len(values) > MaxVariables {
		return fmt.Errorf("there can be no more than %d variables", MaxVariables)
	}
	values = maps.Clone(values)
	m.mu.Lock()
	defer m.mu.Unlock()
	if scope == ScopeGlobals {
		m.globals = values
		return nil
	}
	if m.collections == nil {
		m.collections = map[string]map[string]string{}
	}
	m.collections[collection] = values
	return nil
}

// Clear forgets a collection's variables, or the global ones.
func (m *Memory) Clear(scope Scope, collection string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch scope {
	case ScopeCollection:
		delete(m.collections, collection)
	case ScopeGlobals:
		m.globals = nil
	default:
		return errNotInMemory
	}
	return nil
}
