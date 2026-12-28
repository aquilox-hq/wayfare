// Package modified keeps who last modified each saved request, the user or an
// agent, and when. It is not in the request's own file: Git merges lines without
// knowing who edited last, so after a merge a mark there could be wrong.
package modified

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/storage"
)

// version is written in the file, so that a later format can be told apart.
const version = 1

// Store keeps the marks in File, for the requests in the folder Collections.
type Store struct {
	File        string
	Collections string
}

// mark is who last wrote a request's file, and what was written.
type mark struct {
	// Agent is the name of the agent, or empty for the user.
	Agent string `json:"agent,omitempty"`
	At    int64  `json:"at"` // At is in milliseconds since 1970.
	// File is the fingerprint of the file as it was written. One that no longer has
	// it was changed outside the app.
	File string `json:"file"`
}

type content struct {
	Version  int             `json:"version"`
	Requests map[string]mark `json:"requests"` // Requests are by their paths.
}

// Fill says in each request who last modified it, and when, as far as is known.
func (s Store) Fill(requests []storage.Saved) error {
	kept, err := s.read()
	if err != nil {
		return err
	}
	for i := range requests {
		saved := &requests[i]
		mark, found := kept.Requests[saved.Path]
		if !found {
			continue
		}
		data, written, err := s.file(saved.Path)
		switch {
		case err != nil: // It has just gone, as the next listing will show.
		case diskfile.Fingerprint(data) != mark.File:
			saved.Modified = &storage.Modified{By: storage.ByOutside, At: written.UnixMilli()}
		case mark.Agent != "":
			saved.Modified = &storage.Modified{By: storage.ByAgent, Agent: mark.Agent, At: mark.At}
		default:
			saved.Modified = &storage.Modified{By: storage.ByUser, At: mark.At}
		}
	}
	return nil
}

// file reads a request's file, and when it was written.
func (s Store) file(path string) ([]byte, time.Time, error) {
	root, err := os.OpenRoot(s.Collections)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer root.Close()
	info, err := root.Stat(path)
	if err != nil {
		return nil, time.Time{}, err
	}
	data, err := root.ReadFile(path)
	return data, info.ModTime(), err
}

// Saved notes that the user has just written these requests in the app.
func (s Store) Saved(paths ...string) error {
	files := map[string]string{}
	for _, path := range paths {
		data, _, err := s.file(path)
		if err != nil {
			return fmt.Errorf("read what was saved: %w", err)
		}
		files[path] = diskfile.Fingerprint(data)
	}
	return s.Wrote("", files)
}

// Wrote notes that an agent, or the user for "", has just written requests, given
// as the fingerprint of each file by its path. One with none is gone.
func (s Store) Wrote(agent string, files map[string]string) error {
	return s.change(func(all map[string]mark) {
		for path, file := range files {
			if file == "" {
				delete(all, path)
			} else {
				all[path] = mark{Agent: agent, At: time.Now().UnixMilli(), File: file}
			}
		}
	})
}

// Move follows a request, folder or collection that has a new path.
func (s Store) Move(from, to string) error {
	return s.change(func(all map[string]mark) {
		moved := map[string]mark{}
		for path, mark := range all {
			if under(path, from) {
				moved[to+strings.TrimPrefix(path, from)] = mark
				delete(all, path)
			}
		}
		maps.Copy(all, moved)
	})
}

// Drop forgets a request, or those in a folder or collection.
func (s Store) Drop(at string) error {
	return s.change(func(all map[string]mark) {
		maps.DeleteFunc(all, func(path string, _ mark) bool { return under(path, at) })
	})
}

// under says whether a path is at a place, or in it.
func under(path, place string) bool {
	return path == place || strings.HasPrefix(path, place+"/")
}

// change edits the marks and writes them. A file that cannot be read is replaced:
// the marks are worth less than going on.
func (s Store) change(edit func(map[string]mark)) error {
	kept, err := s.read()
	if err != nil {
		kept = content{Requests: map[string]mark{}}
	}
	before := maps.Clone(kept.Requests)
	edit(kept.Requests)
	if err == nil && maps.Equal(before, kept.Requests) {
		return nil
	}
	kept.Version = version
	data, err := json.Marshal(kept)
	if err != nil {
		return fmt.Errorf("encode who modified the requests: %w", err)
	}
	root, err := diskfile.OpenFolder(filepath.Dir(s.File))
	if err != nil {
		return fmt.Errorf("open the folder of who modified the requests: %w", err)
	}
	defer root.Close()
	if err := diskfile.Write(root, filepath.Base(s.File), data); err != nil {
		return fmt.Errorf("write who modified the requests: %w", err)
	}
	return nil
}

func (s Store) read() (content, error) {
	kept := content{Requests: map[string]mark{}}
	data, err := os.ReadFile(s.File)
	if errors.Is(err, fs.ErrNotExist) {
		return kept, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &kept)
	}
	if err == nil && kept.Version != version {
		err = fmt.Errorf("it is in version %d, which this app cannot read", kept.Version)
	}
	if err != nil {
		return kept, fmt.Errorf("read who modified the requests, in %s: %w", s.File, err)
	}
	if kept.Requests == nil {
		kept.Requests = map[string]mark{}
	}
	return kept, nil
}
