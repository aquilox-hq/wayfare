// Package session keeps which saved requests were open in tabs, in a JSON file, so
// that they open again. It knows nothing about the app.
package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"wayfare/internal/store/diskfile"
)

const version = 1

// Tab is one open request that is saved. What is not saved is never kept here.
type Tab struct {
	// Path is where the request is saved.
	Path string `json:"path"`
}

// Session is the open tabs, in order, and which of them is shown: -1 if that one is
// not saved.
type Session struct {
	Tabs   []Tab `json:"tabs"`
	Active int   `json:"active"`
}

type file struct {
	Version int `json:"version"`
	Session
}

// Store keeps the session in a JSON file, at Path.
type Store struct {
	Path string
}

// Load returns the session as it was left, or an empty one if there is none. A
// file that cannot be read is set aside under another name, which the error gives.
func (s Store) Load() (Session, error) {
	empty := Session{Tabs: []Tab{}}
	root, err := diskfile.OpenFolder(filepath.Dir(s.Path))
	if err != nil {
		return empty, fmt.Errorf("open the folder of the open tabs: %w", err)
	}
	defer root.Close()
	name := filepath.Base(s.Path)
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return empty, nil
	}
	if err != nil {
		return empty, fmt.Errorf("read the open tabs: %w", err)
	}
	var kept file
	err = json.Unmarshal(data, &kept)
	if err == nil && kept.Version != version {
		err = fmt.Errorf("version %d of the file is not known", kept.Version)
	}
	if err != nil {
		aside, asideErr := diskfile.SetAside(root, name)
		if asideErr != nil {
			return empty, errors.Join(fmt.Errorf("read the open tabs: %w", err), asideErr)
		}
		return empty, fmt.Errorf("the list of open tabs cannot be read, and was kept as %s: %w", filepath.Join(filepath.Dir(s.Path), aside), err)
	}
	if kept.Tabs == nil {
		kept.Tabs = []Tab{}
	}
	return kept.Session, nil
}

// SetAside puts the file, if there is one, under another name, so that a save does
// not write over it.
func (s Store) SetAside() error {
	root, err := diskfile.OpenFolder(filepath.Dir(s.Path))
	if err != nil {
		return fmt.Errorf("open the folder of the open tabs: %w", err)
	}
	defer root.Close()
	_, err = diskfile.SetAside(root, filepath.Base(s.Path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Save writes the session.
func (s Store) Save(session Session) error {
	data, err := json.Marshal(file{Version: version, Session: session})
	if err != nil {
		return fmt.Errorf("encode the open tabs: %w", err)
	}
	root, err := diskfile.OpenFolder(filepath.Dir(s.Path))
	if err != nil {
		return fmt.Errorf("open the folder of the open tabs: %w", err)
	}
	defer root.Close()
	if err := diskfile.Write(root, filepath.Base(s.Path), data); err != nil {
		return fmt.Errorf("write the open tabs: %w", err)
	}
	return nil
}
