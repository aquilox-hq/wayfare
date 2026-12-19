package diskfile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// PerCollection is a folder that holds one file for each collection, named
// after it, such as the history or the runs kept.
type PerCollection struct {
	Dir string
	// Extension ends the name of each file, such as ".json".
	Extension string
	// What names the files in errors, such as "the history".
	What string
}

func (p PerCollection) nameOf(collection string) (string, error) {
	if collection == "" || strings.ContainsAny(collection, `/\`) {
		return "", fmt.Errorf("%q is not a collection", collection)
	}
	return collection + p.Extension, nil
}

func (p PerCollection) open() (*os.Root, error) {
	root, err := OpenFolder(p.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the folder of %s: %w", p.What, err)
	}
	return root, nil
}

// Read returns a collection's file, or nil if it has none yet.
func (p PerCollection) Read(collection string) ([]byte, error) {
	name, err := p.nameOf(collection)
	if err != nil {
		return nil, err
	}
	root, err := p.open()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", p.What, err)
	}
	return data, nil
}

// Write replaces a collection's file whole.
func (p PerCollection) Write(collection string, data []byte) error {
	name, err := p.nameOf(collection)
	if err != nil {
		return err
	}
	root, err := p.open()
	if err != nil {
		return err
	}
	defer root.Close()
	if err := Write(root, name, data); err != nil {
		return fmt.Errorf("write %s: %w", p.What, err)
	}
	return nil
}

// Remove deletes a collection's file, whatever it holds. A collection with no
// file is not an error.
func (p PerCollection) Remove(collection string) error {
	name, err := p.nameOf(collection)
	if err != nil {
		return err
	}
	root, err := p.open()
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clear %s: %w", p.What, err)
	}
	return nil
}

// Rename moves the file of a collection that has been renamed. A collection
// with no file is not an error.
func (p PerCollection) Rename(from, to string) error {
	old, err := p.nameOf(from)
	if err != nil {
		return err
	}
	next, err := p.nameOf(to)
	if err != nil {
		return err
	}
	root, err := p.open()
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.Rename(old, next); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("move %s: %w", p.What, err)
	}
	return nil
}

// ReadJSON decodes a collection's file, which holds a "version", into v. A
// collection with no file leaves v as it is. A file of another version is
// refused, as v may not read its format.
func (p PerCollection) ReadJSON(collection string, version int, v any) error {
	data, err := p.Read(collection)
	if err != nil || data == nil {
		return err
	}
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return fmt.Errorf("read %s: %w", p.What, err)
	}
	if err := checkVersion(p.What, head.Version, version); err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("read %s: %w", p.What, err)
	}
	return nil
}

// WriteJSON encodes v and replaces a collection's file with it whole.
func (p PerCollection) WriteJSON(collection string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode %s: %w", p.What, err)
	}
	return p.Write(collection, data)
}
