// Package storage keeps saved requests as YAML files, one for each request, in
// a folder the user owns: collection/request.yaml, or
// collection/folder/request.yaml. It knows nothing about the app.
package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"wayfare/internal/store/diskfile"
)

const (
	// version is written in every file, so that a later format can be told apart.
	version   = 1
	extension = ".yaml"
	maxFile   = 10 << 20

	// DefaultCollection is made when there is no collection, so that there is
	// always one.
	DefaultCollection = "My Collection"
)

type file struct {
	Version int `yaml:"version"`
	Request `yaml:",inline"`
}

// Saved is a request and where it is kept.
type Saved struct {
	// Path is relative to the collections folder, with forward slashes.
	Path       string  `json:"path"`
	Collection string  `json:"collection"`
	Folder     string  `json:"folder"` // Folder is its name, or empty at the collection's top.
	Request    Request `json:"request"`
}

// Collection is a collection and the folders in it.
type Collection struct {
	Name    string   `json:"name"`
	Folders []string `json:"folders"`
}

// Library is everything that has been saved.
type Library struct {
	Dir         string       `json:"dir"`
	Collections []Collection `json:"collections"`
	Requests    []Saved      `json:"requests"`
	// SignIns holds what collections and folders set, each under its path.
	SignIns map[string]SignIn `json:"signIns"`
	// Problems names the files that could not be read.
	Problems []string `json:"problems"`
}

func savedAt(at string, r Request) Saved {
	parts := strings.Split(at, "/")
	s := Saved{Path: at, Collection: parts[0], Request: r}
	if len(parts) == 3 {
		s.Folder = parts[1]
	}
	return s
}

// Store reads and writes the files under Dir. Everything goes through os.Root,
// so that no path or link can lead outside it.
type Store struct {
	Dir string
}

func (s Store) open() (*os.Root, error) {
	root, err := diskfile.OpenFolder(s.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the collections folder: %w", err)
	}
	return root, nil
}

// List returns the saved requests. A file that cannot be read is reported, and
// does not hide the others.
func (s Store) List() (Library, error) {
	all := Library{Dir: s.Dir, Collections: []Collection{}, Requests: []Saved{}, SignIns: map[string]SignIn{}, Problems: []string{}}
	root, err := s.open()
	if err != nil {
		return all, err
	}
	defer root.Close()

	// read takes in the requests of one directory and returns the folders in it.
	read := func(dir string) ([]string, error) {
		folders := []string{}
		entries, err := fs.ReadDir(root.FS(), dir)
		if err != nil {
			return folders, fmt.Errorf("list requests: %w", err)
		}
		for _, entry := range entries {
			name := entry.Name()
			switch {
			case strings.HasPrefix(name, "."):
			case entry.IsDir():
				folders = append(folders, name)
			case dir != "." && entry.Type().IsRegular() && strings.HasSuffix(name, extension):
				at := path.Join(dir, name)
				request, err := load(root, at)
				if err != nil {
					all.Problems = append(all.Problems, fmt.Sprintf("%s: %v", at, err))
					continue
				}
				all.Requests = append(all.Requests, savedAt(at, request))
			}
		}
		return folders, nil
	}

	names, err := read(".")
	if err != nil {
		return all, err
	}
	if len(names) == 0 {
		if err := root.Mkdir(DefaultCollection, 0o700); err != nil {
			return all, fmt.Errorf("create collection: %w", err)
		}
		names = []string{DefaultCollection}
	}
	signIn := func(dir string) {
		got, set, err := readSignIn(root, dir)
		if err != nil {
			all.Problems = append(all.Problems, fmt.Sprintf("%s/%s: %v", dir, signInFile, err))
		} else if set {
			all.SignIns[dir] = got
		}
	}
	for _, name := range names {
		signIn(name)
		folders, err := read(name)
		if err != nil {
			all.Problems = append(all.Problems, fmt.Sprintf("%s: %v", name, err))
		}
		for _, folder := range folders {
			signIn(path.Join(name, folder))
			if _, err := read(path.Join(name, folder)); err != nil {
				all.Problems = append(all.Problems, fmt.Sprintf("%s/%s: %v", name, folder, err))
			}
		}
		all.Collections = append(all.Collections, Collection{name, folders})
	}
	slices.SortStableFunc(all.Requests, func(a, b Saved) int {
		return strings.Compare(strings.ToLower(a.Request.Name), strings.ToLower(b.Request.Name))
	})
	return all, nil
}

// destination is the directory for a request: in a collection, which must
// exist, and in a folder of it, which is made if it is missing, or "" for the
// collection's top.
func destination(root *os.Root, collection, folder string) (string, error) {
	if _, err := dirInfo(root, collection, 1); err != nil {
		return "", err
	}
	folder = strings.TrimSpace(folder)
	if folder == "" {
		return collection, nil
	}
	if err := checkFolder(folder); err != nil {
		return "", err
	}
	dir := path.Join(collection, folder)
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create folder: %w", err)
	}
	return dir, nil
}

// Create saves a new request in a collection, in a folder of it or at its top.
func (s Store) Create(collection, folder string, r Request) (Saved, error) {
	if err := clean(&r); err != nil {
		return Saved{}, err
	}
	root, err := s.open()
	if err != nil {
		return Saved{}, err
	}
	defer root.Close()

	dir, err := destination(root, collection, folder)
	if err != nil {
		return Saved{}, err
	}
	at, err := freePath(root, dir, r.Name)
	if err != nil {
		return Saved{}, err
	}
	return savedAt(at, r), write(root, at, r)
}

// Update writes over a saved request, keeping its name and its place.
func (s Store) Update(at string, r Request) (Saved, error) {
	root, err := s.open()
	if err != nil {
		return Saved{}, err
	}
	defer root.Close()

	old, err := load(root, at)
	if err != nil {
		return Saved{}, fmt.Errorf("%s: %w", at, err)
	}
	r.Name = old.Name
	if err := clean(&r); err != nil {
		return Saved{}, err
	}
	return savedAt(at, r), write(root, at, r)
}

// Rename changes a saved request's name, and the name of its file to match.
func (s Store) Rename(at, name string) (Saved, error) {
	root, err := s.open()
	if err != nil {
		return Saved{}, err
	}
	defer root.Close()

	r, err := load(root, at)
	if err != nil {
		return Saved{}, fmt.Errorf("%s: %w", at, err)
	}
	r.Name = name
	if err := clean(&r); err != nil {
		return Saved{}, err
	}
	next := at
	// Only a change that shows in the file name moves the file.
	if diskfile.Slug(r.Name, "request")+extension != path.Base(at) {
		if next, err = freePath(root, path.Dir(at), r.Name); err != nil {
			return Saved{}, err
		}
	}
	if err := write(root, next, r); err != nil {
		return Saved{}, err
	}
	if next != at {
		if err := root.Remove(at); err != nil {
			return Saved{}, fmt.Errorf("remove the old file: %w", err)
		}
	}
	return savedAt(next, r), nil
}

// Move puts a saved request in another folder of its collection, which is made
// if it is missing. "" is the collection's top.
func (s Store) Move(at, folder string) (Saved, error) {
	root, err := s.open()
	if err != nil {
		return Saved{}, err
	}
	defer root.Close()

	r, err := load(root, at)
	if err != nil {
		return Saved{}, fmt.Errorf("%s: %w", at, err)
	}
	dir, err := destination(root, savedAt(at, r).Collection, folder)
	if err != nil {
		return Saved{}, err
	}
	if dir == path.Dir(at) {
		return savedAt(at, r), nil
	}
	next, err := freePath(root, dir, r.Name)
	if err != nil {
		return Saved{}, err
	}
	// The file itself is moved, so that its content is not rewritten.
	if err := root.Rename(at, next); err != nil {
		return Saved{}, fmt.Errorf("move request: %w", err)
	}
	return savedAt(next, r), nil
}

// Delete removes a saved request.
func (s Store) Delete(at string) error {
	if !strings.HasSuffix(at, extension) {
		return fmt.Errorf("%s: not a request file", at)
	}
	root, err := s.open()
	if err != nil {
		return err
	}
	defer root.Close()

	if err := root.Remove(at); err != nil {
		return fmt.Errorf("delete request: %w", err)
	}
	return nil
}

func clean(r *Request) error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return errors.New("enter a name")
	}
	return nil
}

// freePath finds a file name that is not taken: list.yaml, then list-2.yaml,
// and so on.
func freePath(root *os.Root, folder, name string) (string, error) {
	free, err := diskfile.FreeName(root, folder, diskfile.Slug(name, "request"), extension)
	if err != nil {
		return "", err
	}
	return path.Join(folder, free+extension), nil
}

func load(root *os.Root, at string) (Request, error) {
	info, err := root.Stat(at)
	if err != nil {
		return Request{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFile {
		return Request{}, errors.New("not a request file")
	}
	data, err := root.ReadFile(at)
	if err != nil {
		return Request{}, err
	}
	var f file
	if err := diskfile.ReadYAML(data, version, &f); err != nil {
		return Request{}, err
	}
	return f.Request, nil
}

// write replaces the file in one step, so that a crash cannot leave half a
// file. Every request is written here, and so none with a typed secret.
func write(root *os.Root, at string, r Request) error {
	return diskfile.WriteYAML(root, at, "request", file{version, WithoutSecrets(r)})
}
