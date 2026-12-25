// Package environment keeps named sets of variables as YAML files, one for
// each set. It knows nothing about the app.
package environment

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"

	"wayfare/internal/store/diskfile"
)

const (
	// version is written in every file, so that a later format can be told apart.
	version   = 1
	extension = ".yaml"
)

// Variable is a name and the value that stands for it.
type Variable struct {
	Key   string `json:"key" yaml:"key"`
	Value string `json:"value" yaml:"value,omitempty"`
	Off   bool   `json:"off" yaml:"disabled,omitempty"`
	// Secret hides the value on screen and keeps it out of an export.
	Secret bool `json:"secret" yaml:"secret,omitempty"`
}

// Environment is one set of variables. Its ID is its file name, which stays
// when the environment is renamed.
type Environment struct {
	ID   string `json:"id" yaml:"-"`
	Name string `json:"name" yaml:"name"`
	// Protected marks an environment to be careful with, such as production:
	// the screen warns while it is in use. It does not stop a send. A file
	// without it reads as before, so the version stays the same.
	Protected bool       `json:"protected" yaml:"protected,omitempty"`
	Variables []Variable `json:"variables" yaml:"variables,omitempty"`
}

// Values are the variables that are on, by name. Of two with the same name,
// the later one wins.
func (e Environment) Values() map[string]string {
	values := map[string]string{}
	for _, v := range e.Variables {
		if key := strings.TrimSpace(v.Key); key != "" && !v.Off {
			values[key] = v.Value
		}
	}
	return values
}

// named says whether a variable has a name, as Values reads it.
func named(name string) func(Variable) bool {
	return func(v Variable) bool { return strings.TrimSpace(v.Key) == name }
}

// Set gives a variable a value and turns it on. It adds the variable if there
// is none of that name.
func (e *Environment) Set(name, value string) {
	// Of two variables with the same name, the last is the one in use (see
	// Values), so it is the one that is changed.
	for i := len(e.Variables) - 1; i >= 0; i-- {
		if named(name)(e.Variables[i]) {
			e.Variables[i].Value, e.Variables[i].Off = value, false
			return
		}
	}
	e.Variables = append(e.Variables, Variable{Key: name, Value: value})
}

// Unset removes every variable of a name.
func (e *Environment) Unset(name string) {
	e.Variables = slices.DeleteFunc(e.Variables, named(name))
}

type file struct {
	Version     int `yaml:"version"`
	Environment `yaml:",inline"`
}

// Listing is every environment, and the files that could not be read.
type Listing struct {
	Environments []Environment `json:"environments"`
	Problems     []string      `json:"problems"`
}

// Store keeps the environments in a folder. They hold keys and passwords, so
// only the user can read them.
type Store struct {
	Dir string
}

func (s Store) open() (*os.Root, error) {
	root, err := diskfile.OpenFolder(s.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the environments folder: %w", err)
	}
	return root, nil
}

// List returns the environments in the order of their names.
func (s Store) List() (Listing, error) {
	list := Listing{Environments: []Environment{}, Problems: []string{}}
	root, err := s.open()
	if err != nil {
		return list, err
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return list, fmt.Errorf("read the environments folder: %w", err)
	}
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), extension)
		if !ok || entry.IsDir() || strings.HasPrefix(id, ".") {
			continue
		}
		e, err := load(root, id)
		if err != nil {
			list.Problems = append(list.Problems, fmt.Sprintf("%s: %v", entry.Name(), err))
			continue
		}
		list.Environments = append(list.Environments, e)
	}
	slices.SortFunc(list.Environments, func(a, b Environment) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return list, nil
}

// Get returns one environment. An empty ID, or the ID of an environment that
// is gone, gives an environment with no variables.
func (s Store) Get(id string) (Environment, error) {
	if id == "" {
		return Environment{}, nil
	}
	root, err := s.open()
	if err != nil {
		return Environment{}, err
	}
	defer root.Close()
	e, err := load(root, id)
	if errors.Is(err, fs.ErrNotExist) {
		return Environment{}, nil
	}
	if err != nil {
		return Environment{}, fmt.Errorf("read the environment %s: %w", id, err)
	}
	return e, nil
}

// Create makes an empty environment.
func (s Store) Create(name string) (Environment, error) {
	root, err := s.open()
	if err != nil {
		return Environment{}, err
	}
	defer root.Close()
	name, err = s.freeName(name, "")
	if err != nil {
		return Environment{}, err
	}
	// The ID is the name of the file, so it must be free.
	id, err := diskfile.FreeName(root, ".", diskfile.Slug(name, "env"), extension)
	if err != nil {
		return Environment{}, err
	}
	e := Environment{ID: id, Name: name, Variables: []Variable{}}
	return e, write(root, e)
}

// Add saves an environment that came from elsewhere. If its name is taken, or
// it has none, it is given a name that is free.
func (s Store) Add(e Environment) (Environment, error) {
	list, err := s.List()
	if err != nil {
		return Environment{}, err
	}
	taken := func(name string) bool {
		return slices.ContainsFunc(list.Environments, func(other Environment) bool {
			return strings.EqualFold(other.Name, name)
		})
	}
	base := strings.TrimSpace(e.Name)
	if base == "" {
		base = "Imported"
	}
	name := base
	for n := 2; taken(name); n++ {
		name = base + " " + strconv.Itoa(n)
	}
	added, err := s.Create(name)
	if err != nil {
		return Environment{}, err
	}
	if e.Variables != nil {
		added.Variables = e.Variables
	}
	added.Protected = e.Protected
	return added, s.Save(added)
}

// Save writes over an environment that exists, including its name.
func (s Store) Save(e Environment) error {
	root, err := s.open()
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := root.Lstat(e.ID + extension); err != nil {
		return fmt.Errorf("find the environment: %w", err)
	}
	if e.Name, err = s.freeName(e.Name, e.ID); err != nil {
		return err
	}
	return write(root, e)
}

// Delete removes an environment.
func (s Store) Delete(id string) error {
	root, err := s.open()
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.Remove(id + extension); err != nil {
		return fmt.Errorf("delete the environment: %w", err)
	}
	return nil
}

// freeName tidies a name, and refuses a name that another environment has.
func (s Store) freeName(name, own string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("enter a name")
	}
	list, err := s.List()
	if err != nil {
		return "", err
	}
	for _, e := range list.Environments {
		if e.ID != own && strings.EqualFold(e.Name, name) {
			return "", fmt.Errorf("there is already an environment called %q", e.Name)
		}
	}
	return name, nil
}

func load(root *os.Root, id string) (Environment, error) {
	data, err := root.ReadFile(id + extension)
	if err != nil {
		return Environment{}, err
	}
	e, err := decode(data)
	e.ID = id
	return e, err
}

// ReadFile reads the environment in one file, wherever it is.
func ReadFile(name string) (Environment, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return Environment{}, err
	}
	e, err := decode(data)
	if err != nil {
		return Environment{}, fmt.Errorf("%s: %w", name, err)
	}
	return e, nil
}

func decode(data []byte) (Environment, error) {
	var f file
	if err := diskfile.ReadYAML(data, version, &f); err != nil {
		return Environment{}, err
	}
	if f.Variables == nil {
		f.Variables = []Variable{}
	}
	return f.Environment, nil
}

// write replaces the file in one step, so that a crash cannot leave half a
// file.
func write(root *os.Root, e Environment) error {
	return diskfile.WriteYAML(root, e.ID+extension, "environment", file{version, e})
}
