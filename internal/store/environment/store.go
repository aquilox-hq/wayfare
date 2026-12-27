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
	"wayfare/internal/store/secrets"
)

const (
	// version is written in every file, so that a later format can be told apart.
	version = 2
	// plainVersion is the format before Secret values were encrypted, and is
	// otherwise the same.
	plainVersion = 1
	extension    = ".yaml"
)

// Variable is a name and the value that stands for it.
type Variable struct {
	Key   string `json:"key" yaml:"key"`
	Value string `json:"value" yaml:"value,omitempty"`
	Off   bool   `json:"off" yaml:"disabled,omitempty"`
	// Secret hides the value on screen, keeps it out of an export, and has it
	// encrypted in the file.
	Secret bool `json:"secret" yaml:"secret,omitempty"`
	// Locked is the encrypted value, as the file holds it. Outside this package
	// it is set only when it could not be decrypted, as with a file from another
	// computer: Value is then empty, and a save writes Locked back as it was.
	Locked string `json:"locked,omitempty" yaml:"encrypted,omitempty"`
}

// Environment is one set of variables. Its ID is its file name, which stays
// when the environment is renamed.
type Environment struct {
	ID   string `json:"id" yaml:"-"`
	Name string `json:"name" yaml:"name"`
	// Protected marks an environment to be careful with, such as production:
	// the screen warns while it is in use. It does not stop a send. A file
	// without it is not protected.
	Protected bool       `json:"protected" yaml:"protected,omitempty"`
	Variables []Variable `json:"variables" yaml:"variables,omitempty"`
}

// Values are the variables that are on, by name. Of two with the same name,
// the later one wins. One that could not be decrypted is left out, so that it
// counts as having no value.
func (e Environment) Values() map[string]string {
	values := map[string]string{}
	for _, v := range e.Variables {
		key := strings.TrimSpace(v.Key)
		switch {
		case key == "" || v.Off:
		case v.Locked != "":
			delete(values, key)
		default:
			values[key] = v.Value
		}
	}
	return values
}

// LockedNames are the variables that are on and could not be decrypted.
func (e Environment) LockedNames() []string {
	var names []string
	for _, v := range e.Variables {
		if v.Locked != "" && !v.Off {
			names = append(names, strings.TrimSpace(v.Key))
		}
	}
	return names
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
			e.Variables[i].Value, e.Variables[i].Off, e.Variables[i].Locked = value, false, ""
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
	// Plain are the files whose Secret values could not be encrypted, and why.
	Plain []string `json:"plain"`
}

// Store keeps the environments in a folder. They hold keys and passwords, so
// only the user can read them, and Secret values are encrypted with Key.
type Store struct {
	Dir string
	Key secrets.Key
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
	list := Listing{Environments: []Environment{}, Problems: []string{}, Plain: []string{}}
	root, err := s.open()
	if err != nil {
		return list, err
	}
	defer root.Close()
	ids, err := idsIn(root)
	if err != nil {
		return list, err
	}
	for _, id := range ids {
		e, err := s.load(root, id)
		if err != nil {
			list.Problems = append(list.Problems, fmt.Sprintf("%s: %v", id+extension, err))
			continue
		}
		list.Environments = append(list.Environments, e)
	}
	slices.SortFunc(list.Environments, func(a, b Environment) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return list, nil
}

// idsIn gives the ID of every environment in the folder.
func idsIn(root *os.Root) ([]string, error) {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("read the environments folder: %w", err)
	}
	var ids []string
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), extension)
		if ok && !entry.IsDir() && !strings.HasPrefix(id, ".") {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// EncryptPlain encrypts the Secret values that files still hold as plain text:
// those written in the format before, or by hand. It returns the files where
// that failed, and why. A file that cannot be read is left to List, which
// reports it.
func (s Store) EncryptPlain() ([]string, error) {
	failed := []string{}
	root, err := s.open()
	if err != nil {
		return failed, err
	}
	defer root.Close()
	ids, err := idsIn(root)
	if err != nil {
		return failed, err
	}
	for _, id := range ids {
		data, err := root.ReadFile(id + extension)
		if err != nil {
			continue
		}
		e, err := decode(data)
		if err != nil || !slices.ContainsFunc(e.Variables, isPlain) {
			continue
		}
		e.ID = id
		if err := s.write(root, e); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", id+extension, err))
		}
	}
	return failed, nil
}

// isPlain says whether a variable, as its file holds it, is a Secret with its
// value as plain text.
func isPlain(v Variable) bool { return v.Secret && v.Value != "" }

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
	e, err := s.load(root, id)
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
	return e, s.write(root, e)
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
	return s.write(root, e)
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

func (s Store) load(root *os.Root, id string) (Environment, error) {
	data, err := root.ReadFile(id + extension)
	if err != nil {
		return Environment{}, err
	}
	e, err := decode(data)
	e.ID = id
	e.decrypt(s.Key)
	return e, err
}

// ReadFile reads the environment in one file, wherever it is, decrypting its
// Secret values with a key.
func ReadFile(name string, key secrets.Key) (Environment, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return Environment{}, err
	}
	e, err := decode(data)
	if err != nil {
		return Environment{}, fmt.Errorf("%s: %w", name, err)
	}
	e.decrypt(key)
	return e, nil
}

// decode gives an environment as its file holds it, with the Secret values
// still encrypted.
func decode(data []byte) (Environment, error) {
	var f file
	if err := diskfile.ReadYAML(data, version, &f, plainVersion); err != nil {
		return Environment{}, err
	}
	if f.Variables == nil {
		f.Variables = []Variable{}
	}
	return f.Environment, nil
}

// decrypt gives each variable its value. One that cannot be decrypted keeps the
// encrypted text in Locked, so that the rest of the environment can be used and a
// save loses nothing.
func (e *Environment) decrypt(key secrets.Key) {
	for i := range e.Variables {
		v := &e.Variables[i]
		if v.Locked == "" {
			continue
		}
		if v.Value != "" { // Typed into the file by hand, to replace the encrypted one.
			v.Locked = ""
			continue
		}
		if value, err := key.Decrypt(v.Locked); err == nil {
			v.Value, v.Locked = value, ""
		}
	}
}

// encrypted gives the variables as a file holds them. The ones it is given are
// not changed, as the caller goes on using them.
func encrypted(variables []Variable, key secrets.Key) ([]Variable, error) {
	out := slices.Clone(variables)
	for i := range out {
		v := &out[i]
		if v.Value != "" {
			v.Locked = "" // A new value replaces one that could not be decrypted.
		}
		if !isPlain(*v) {
			continue
		}
		text, err := key.Encrypt(v.Value)
		if err != nil {
			return nil, fmt.Errorf("encrypt the Secret values: %w", err)
		}
		v.Value, v.Locked = "", text
	}
	return out, nil
}

// write replaces the file in one step, so that a crash cannot leave half a
// file.
func (s Store) write(root *os.Root, e Environment) error {
	variables, err := encrypted(e.Variables, s.Key)
	if err != nil {
		return err
	}
	e.Variables = variables
	return diskfile.WriteYAML(root, e.ID+extension, "environment", file{version, e})
}
