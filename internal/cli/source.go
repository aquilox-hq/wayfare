package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"wayfare/internal/formats/envtransfer"
	"wayfare/internal/formats/imported"
	"wayfare/internal/formats/postman"
	"wayfare/internal/formats/wayfare"
	"wayfare/internal/store/appfolders"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/storage"
)

// source is where a run comes from: a collection, and what an exported file
// says beside it.
type source struct {
	library      storage.Library
	environments []environment.Environment // Those in the exported file.
	notes        []string                  // What of the exported file cannot be run.
}

// sourceOf reads the collection asked for: a folder or an exported file at that
// path, or else the one of the app's collections with that name. The path comes
// first, so that a pipeline never depends on what a computer has in the app.
func sourceOf(collection string) (source, error) {
	at := collection
	info, err := os.Stat(at)
	if err != nil {
		if at = named(collection, func(app appfolders.Folders) string { return app.Collections }); at == "" {
			return source{}, notFound(collection, "there is no file or folder %q, and no collection of that name in the app")
		}
	} else if !info.IsDir() {
		from, err := exported(at)
		if err != nil {
			return source{}, fmt.Errorf("could not read %s as an exported Wayfare or Postman collection: %w", at, err)
		}
		return from, nil
	}
	library, err := storage.ReadCollection(at)
	if err != nil {
		return source{}, fmt.Errorf("could not read the collection: %w", err)
	}
	return source{library: library}, nil
}

// notFound is the error for what is neither at a path nor the name of something,
// with the words for it. Something may be there that cannot be reached, as in a
// folder of another user, and then that is what to say.
func notFound(asked, words string) error {
	if _, err := os.Stat(asked); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("could not open %q: %w", asked, err)
	}
	return fmt.Errorf(words, asked)
}

// named returns the path of what has a name in one of the app's folders, or ""
// if there is none. A name is one word of a path, so it cannot lead out of the
// folder.
func named(name string, in func(appfolders.Folders) string) string {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		return ""
	}
	at := filepath.Join(appFolder(in), name)
	if _, err := os.Stat(at); err != nil {
		return ""
	}
	return at
}

// appFolder is one of the app's folders. With no config folder, as in a bare
// container, there is no app either, and so nothing at the path it gives.
func appFolder(in func(appfolders.Folders) string) string {
	config, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return in(appfolders.In(config))
}

// secretsKey is the app's key, which decrypts the Secret values of its
// environments. On another computer, such as a CI server, there is none.
func secretsKey() secrets.Key {
	return secrets.Key{File: appFolder(func(app appfolders.Folders) string { return app.SecretsKey })}
}

// exported reads a collection that the app or Postman exported as one file.
func exported(name string) (source, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return source{}, err
	}
	// Each says what it is: Postman's by its schema, Wayfare's by a mark of its
	// own, which its reader looks for.
	var kind struct {
		Info struct {
			Schema string `json:"schema"`
		} `json:"info"`
	}
	if err := json.Unmarshal(data, &kind); err != nil {
		return source{}, err
	}
	var (
		from source
		tree storage.Tree
	)
	if kind.Info.Schema != "" {
		tree, from.notes, err = postman.Decode(data)
	} else {
		tree, from.environments, from.notes, err = wayfare.Decode(data)
	}
	if err != nil {
		return source{}, err
	}
	from.library, err = libraryOf(tree)
	return from, err
}

// libraryOf saves a collection as an import into the app does, in a folder that
// is then deleted, and reads it back. So its folders have the same names and its
// requests the same order as they would have there.
func libraryOf(tree storage.Tree) (library storage.Library, err error) {
	temp, err := os.MkdirTemp("", "wayfare-cli-")
	if err != nil {
		return library, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	name, err := storage.Store{Dir: temp}.Add(tree)
	if err != nil {
		return library, err
	}
	return storage.ReadCollection(filepath.Join(temp, name))
}

// warnings are the notes of an import, in the words of a run.
func warnings(notes []string) []string {
	var all []string
	for _, note := range notes {
		switch note {
		case imported.LostSecrets:
			// Each request that misses one is warned of by its name.
		case imported.LostFiles:
			all = append(all, "The files to upload are not in an exported file, so they are not sent. Run the collection's folder instead.")
		default:
			all = append(all, note)
		}
	}
	return all
}

// environmentOf returns the environment asked for, with the variables given as
// flags set in it. It is never saved.
func environmentOf(c choices, from source) (environment.Environment, error) {
	var env environment.Environment
	if c.env != "" {
		var err error
		if env, err = findEnvironment(c.env, from.environments); err != nil {
			return env, err
		}
	}
	for _, v := range c.variables {
		env.Set(v.name, v.value)
	}
	return env, nil
}

// findEnvironment looks for a file at that path, and then for the name: in the
// exported file, and in the app. A folder is no environment, so one that has the
// name of an environment does not hide it.
func findEnvironment(asked string, exported []environment.Environment) (environment.Environment, error) {
	if info, err := os.Stat(asked); err == nil && !info.IsDir() {
		env, err := environmentFile(asked)
		if err != nil {
			return env, fmt.Errorf("could not read the environment: %w", err)
		}
		return env, nil
	}
	all, problems := exported, []string(nil)
	dir := appFolder(func(app appfolders.Folders) string { return app.Environments })
	// Looked for first, as List makes the folder if there is none.
	if _, err := os.Stat(dir); err == nil {
		listing, err := environment.Store{Dir: dir, Key: secretsKey()}.List()
		if err != nil {
			return environment.Environment{}, fmt.Errorf("could not read the app's environments: %w", err)
		}
		all, problems = append(all, listing.Environments...), listing.Problems
	}
	for _, env := range all {
		if env.Name == asked {
			return env, nil
		}
	}
	err := notFound(asked, "there is no file %q, and no environment of that name")
	if len(problems) > 0 {
		err = fmt.Errorf("%w; these could not be read: %s", err, strings.Join(problems, "; "))
	}
	return environment.Environment{}, err
}

// environmentFile reads an environment's own file, or one that Postman exported.
func environmentFile(name string) (environment.Environment, error) {
	if !strings.EqualFold(filepath.Ext(name), ".json") {
		return environment.ReadFile(name, secretsKey())
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return environment.Environment{}, err
	}
	env, err := envtransfer.Decode(data, envtransfer.Postman, filepath.Base(name))
	if err != nil {
		return env, fmt.Errorf("%s: %w", name, err)
	}
	return env, nil
}
