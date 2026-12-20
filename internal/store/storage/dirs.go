// This file makes, renames and deletes collections and folders, with the
// requests in them.

package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"unicode"

	"wayfare/internal/store/diskfile"
)

// CreateCollection makes an empty collection and returns its name.
func (s Store) CreateCollection(name string) (string, error) {
	name = strings.TrimSpace(name)
	if err := checkFolder(name); err != nil {
		return "", err
	}
	root, err := s.open()
	if err != nil {
		return "", err
	}
	defer root.Close()
	return name, makeNew(root, name, name)
}

// CreateFolder makes an empty folder in a collection.
func (s Store) CreateFolder(collection, name string) error {
	name = strings.TrimSpace(name)
	if err := checkFolder(name); err != nil {
		return err
	}
	root, err := s.open()
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := dirInfo(root, collection, 1); err != nil {
		return err
	}
	return makeNew(root, path.Join(collection, name), name)
}

// makeNew makes a directory that must not be there yet.
func makeNew(root *os.Root, at, name string) error {
	err := root.Mkdir(at, 0o700)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("there is already a folder or file named %q", name)
	}
	if err != nil {
		return fmt.Errorf("create %q: %w", name, err)
	}
	return nil
}

// RenameCollection renames a collection and returns its new name. The name
// must not be taken by another collection.
func (s Store) RenameCollection(old, name string) (string, error) {
	return s.renameDir(old, name, 1)
}

// RenameFolder renames a folder, given as collection/folder, and returns its new
// path. The name must not be taken by another folder.
func (s Store) RenameFolder(old, name string) (string, error) {
	return s.renameDir(old, name, 2)
}

func (s Store) renameDir(old, name string, depth int) (string, error) {
	name = strings.TrimSpace(name)
	if err := checkFolder(name); err != nil {
		return "", err
	}
	root, err := s.open()
	if err != nil {
		return "", err
	}
	defer root.Close()

	was, err := dirInfo(root, old, depth)
	if err != nil {
		return "", err
	}
	next := path.Join(path.Dir(old), name)
	// On a system where case does not count, a change of case finds the
	// folder itself.
	if taken, err := root.Lstat(next); err == nil && !os.SameFile(was, taken) {
		return "", fmt.Errorf("there is already a folder or file named %q", name)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("check %s: %w", name, err)
	}
	if err := root.Rename(old, next); err != nil {
		return "", fmt.Errorf("rename folder: %w", err)
	}
	return next, nil
}

// DeleteCollection removes the request files in a collection and its folders,
// and then the directories, unless the user keeps something else in them.
func (s Store) DeleteCollection(name string) error {
	return s.deleteDir(name, 1)
}

// DeleteFolder removes the request files in a folder, and then the folder, unless
// the user keeps something else in it.
func (s Store) DeleteFolder(name string) error {
	return s.deleteDir(name, 2)
}

func (s Store) deleteDir(name string, depth int) error {
	root, err := s.open()
	if err != nil {
		return err
	}
	defer root.Close()

	if _, err := dirInfo(root, name, depth); err != nil {
		return err
	}
	// A collection has one level of folders under it, and a folder has none.
	_, err = removeRequests(root, name, 2-depth)
	return err
}

// removeRequests deletes the request files in a directory and the levels of
// folders under it, and says whether the directory can be removed too.
func removeRequests(root *os.Root, dir string, levels int) (bool, error) {
	entries, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return false, fmt.Errorf("list folder: %w", err)
	}
	others := false
	for _, entry := range entries {
		file := entry.Name()
		hidden := strings.HasPrefix(file, ".")
		if entry.IsDir() && !hidden && levels > 0 {
			gone, err := removeRequests(root, path.Join(dir, file), levels-1)
			if err != nil {
				return false, err
			}
			others = others || !gone
			continue
		}
		// The sign-in of a folder goes with its requests.
		request := entry.Type().IsRegular() && strings.HasSuffix(file, extension) && (!hidden || file == signInFile)
		// .DS_Store belongs to macOS, and would otherwise keep every folder.
		if !request && file != ".DS_Store" {
			others = true
			continue
		}
		if err := root.Remove(path.Join(dir, file)); err != nil {
			return false, fmt.Errorf("delete %s: %w", file, err)
		}
	}
	if others {
		return false, nil
	}
	if err := root.Remove(dir); err != nil {
		return false, fmt.Errorf("delete folder: %w", err)
	}
	return true, nil
}

// dirInfo finds a collection (one level deep) or a folder (two levels deep),
// which must be a directory of its own and not a link.
func dirInfo(root *os.Root, at string, depth int) (fs.FileInfo, error) {
	parts := strings.Split(at, "/")
	if len(parts) != depth || slices.ContainsFunc(parts, func(part string) bool {
		return part == "" || strings.HasPrefix(part, ".") || strings.Contains(part, `\`)
	}) {
		return nil, fmt.Errorf("%q is not a folder here", at)
	}
	info, err := root.Lstat(at)
	if err != nil {
		return nil, fmt.Errorf("find %q: %w", at, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a folder", at)
	}
	return info, nil
}

// checkFolder refuses names that some systems cannot use for a folder.
func checkFolder(name string) error {
	if strings.ContainsAny(name, `/\:*?"<>|`) || strings.ContainsFunc(name, unicode.IsControl) ||
		strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") || diskfile.Reserved(name) {
		return fmt.Errorf("%q cannot be used as a folder name", name)
	}
	return nil
}
