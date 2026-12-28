package environment

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/secrets"
)

// UndoIn takes one change out of an environment that was changed again since, and
// returns its file. before and after are the file around that change, and now is
// the file as it is. Each variable is looked at by itself, so that a token which a
// login saved later does not stop the undoing of another variable. One that was
// itself changed since is refused, as that would be lost.
func UndoIn(now, before, after []byte, key secrets.Key) ([]byte, error) {
	var read [3]Environment
	for i, data := range [][]byte{now, before, after} {
		e, err := decode(data)
		if err != nil {
			return nil, err
		}
		// Compared decrypted, as each save encrypts a value to another text.
		e.decrypt(key)
		read[i] = e
	}
	e, was, left := read[0], read[1], read[2]
	if e.Protected {
		return nil, errors.New("the environment was protected since, so it is left as it is")
	}
	if was.Name != left.Name {
		if e.Name != left.Name {
			return nil, errors.New("the environment was renamed since, so undoing this would lose that")
		}
		e.Name = was.Name
	}
	var names []string
	for _, v := range slices.Concat(was.Variables, left.Variables) {
		if name := strings.TrimSpace(v.Key); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, name := range names {
		// All of a name go together, as an environment may have it more than once.
		old := all(was.Variables, name)
		if slices.Equal(old, all(left.Variables, name)) {
			continue
		}
		if !slices.Equal(all(e.Variables, name), all(left.Variables, name)) {
			return nil, fmt.Errorf("the variable %s was changed since, so undoing this would lose that", name)
		}
		at := slices.IndexFunc(e.Variables, named(name))
		if at < 0 { // It was removed, so it goes back to about where it was.
			at = min(slices.IndexFunc(was.Variables, named(name)), len(e.Variables))
		}
		e.Unset(name)
		e.Variables = slices.Insert(e.Variables, min(at, len(e.Variables)), old...)
	}
	variables, err := encrypted(e.Variables, key)
	if err != nil {
		return nil, err
	}
	e.Variables = variables
	return diskfile.EncodeYAML("environment", file{version, e})
}

// all are the variables of a name.
func all(variables []Variable, name string) []Variable {
	return slices.DeleteFunc(slices.Clone(variables), func(v Variable) bool { return !named(name)(v) })
}
