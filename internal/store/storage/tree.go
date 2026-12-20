// This file reads and adds a whole collection at once, for export and import.

package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"unicode"

	"wayfare/internal/store/diskfile"
)

// Tree is a collection with everything in it.
type Tree struct {
	Name     string
	SignIn   SignIn
	Requests []Request // Requests are those at the collection's top.
	Folders  []Folder
}

// AllRequests are all the requests of a tree, with those in folders after the
// rest.
func (t Tree) AllRequests() []Request {
	all := append([]Request{}, t.Requests...)
	for _, folder := range t.Folders {
		all = append(all, folder.Requests...)
	}
	return all
}

// Folder is a folder of a Tree.
type Folder struct {
	Name     string
	SignIn   SignIn
	Requests []Request
}

// Read returns a collection, and the files in it that could not be read.
func (s Store) Read(name string) (Tree, []string, error) {
	tree := Tree{Name: name}
	all, err := s.List()
	if err != nil {
		return tree, nil, err
	}
	found := false
	for _, collection := range all.Collections {
		if collection.Name != name {
			continue
		}
		found = true
		tree.SignIn = all.SignIns[name]
		for _, folder := range collection.Folders {
			tree.Folders = append(tree.Folders, Folder{Name: folder, SignIn: all.SignIns[path.Join(name, folder)]})
		}
	}
	if !found {
		return tree, nil, fmt.Errorf("there is no collection named %q", name)
	}
	for _, saved := range all.Requests {
		if saved.Collection != name {
			continue
		}
		if saved.Folder == "" {
			tree.Requests = append(tree.Requests, saved.Request)
			continue
		}
		for i := range tree.Folders {
			if tree.Folders[i].Name == saved.Folder {
				tree.Folders[i].Requests = append(tree.Folders[i].Requests, saved.Request)
			}
		}
	}
	problems := []string{}
	for _, problem := range all.Problems {
		if strings.HasPrefix(problem, name+"/") {
			problems = append(problems, problem)
		}
	}
	return tree, problems, nil
}

// Add saves a Tree as a new collection and returns the name it was given. Names
// that are taken, or that no folder can have, are changed. If it fails, nothing
// is left behind.
func (s Store) Add(tree Tree) (string, error) {
	root, err := s.open()
	if err != nil {
		return "", err
	}
	defer root.Close()

	name, err := makeFree(root, ".", folderName(tree.Name, "Imported collection"))
	if err != nil {
		return "", err
	}
	if err := fill(root, name, tree); err != nil {
		// The collection is new, so everything in it came from this call.
		return "", errors.Join(err, root.RemoveAll(name))
	}
	return name, nil
}

func fill(root *os.Root, collection string, tree Tree) error {
	add := func(dir string, requests []Request) error {
		for _, r := range requests {
			if r.Name = strings.TrimSpace(r.Name); r.Name == "" {
				r.Name = "Request"
			}
			at, err := freePath(root, dir, r.Name)
			if err != nil {
				return err
			}
			if err := write(root, at, r); err != nil {
				return err
			}
		}
		return nil
	}
	if err := writeSignIn(root, collection, tree.SignIn); err != nil {
		return err
	}
	if err := add(collection, tree.Requests); err != nil {
		return err
	}
	for _, folder := range tree.Folders {
		name, err := makeFree(root, collection, folderName(folder.Name, "Folder"))
		if err != nil {
			return err
		}
		dir := path.Join(collection, name)
		if err := writeSignIn(root, dir, folder.SignIn); err != nil {
			return err
		}
		if err := add(dir, folder.Requests); err != nil {
			return err
		}
	}
	return nil
}

// makeFree makes a directory under a name that is not taken: users, then
// users 2, and so on.
func makeFree(root *os.Root, parent, base string) (string, error) {
	for n := 1; ; n++ {
		name := base
		if n > 1 {
			name = fmt.Sprintf("%s %d", base, n)
		}
		err := root.Mkdir(path.Join(parent, name), 0o700)
		if err == nil {
			return name, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("create %q: %w", name, err)
		}
	}
}

// folderName turns any name into one a folder can have.
func folderName(name, fallback string) string {
	runes := []rune(strings.Map(func(c rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, c) || unicode.IsControl(c) {
			return '-'
		}
		return c
	}, name))
	clean := strings.Trim(string(runes[:min(len(runes), diskfile.MaxSlug)]), " .")
	switch {
	case clean == "":
		return fallback
	case diskfile.Reserved(clean):
		return "_" + clean
	}
	return clean
}
