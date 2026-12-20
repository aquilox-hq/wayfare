// Package bodies keeps the bodies of responses in files, in a folder of the
// system's temporary folder that only the user can open. A body lives only as
// long as its response: it is released when the response is replaced or its
// tab is closed, and the folder is removed when the app quits.
package bodies

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// prefix starts the name of the folder each run of the app keeps its bodies in.
const prefix = "wayfare-bodies-"

// staleAfter is how old a folder left by another run must be to be removed. A
// folder still in use by another window of the app is newer than this, unless
// it has kept nothing for a day.
const staleAfter = 24 * time.Hour

// ErrGone is returned for a body that was released, or never kept.
var ErrGone = errors.New("that body is no longer kept")

// Body is a kept body: its file and the type the server gave it.
type Body struct {
	Path        string
	ContentType string
}

// Store keeps bodies. The zero value is not ready: use New.
type Store struct {
	temp string // the system's temporary folder

	mu     sync.Mutex
	dir    string // made when the first body is kept
	bodies map[string]*entry
}

// entry is a kept body, with the copy made of it.
type entry struct {
	Body
	// making is held while the copy is made, so that two readers make one.
	making sync.Mutex
	copy   string // the copy's file, empty until it is made; under Store.mu
}

// New makes a store in the temporary folder temp, and removes the folders that
// earlier runs left behind, as when the app was stopped without quitting.
func New(temp string) *Store {
	removeStale(temp, time.Now())
	return &Store{temp: temp, bodies: map[string]*entry{}}
}

func removeStale(temp string, now time.Time) {
	entries, err := os.ReadDir(temp)
	if err != nil {
		return // nothing to clean, or nothing that can be
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		info, err := entry.Info()
		if err == nil && now.Sub(info.ModTime()) > staleAfter {
			_ = os.RemoveAll(filepath.Join(temp, entry.Name()))
		}
	}
}

// Keep writes what r gives to a new file and returns its id. If r fails, the
// part written is removed and the error returned.
func (s *Store) Keep(r io.Reader, contentType string) (string, error) {
	dir, err := s.folder()
	if err != nil {
		return "", err
	}
	// CreateTemp makes a file that only the user can read (0600).
	file, err := os.CreateTemp(dir, "body-")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, r)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	id, err := newID()
	if err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	s.mu.Lock()
	s.bodies[id] = &entry{Body: Body{Path: file.Name(), ContentType: contentType}}
	s.mu.Unlock()
	return id, nil
}

// folder makes the store's folder the first time it is needed.
func (s *Store) folder() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dir == "" {
		// MkdirTemp makes a folder that only the user can open (0700).
		dir, err := os.MkdirTemp(s.temp, prefix)
		if err != nil {
			return "", err
		}
		s.dir = dir
	}
	return s.dir, nil
}

// An id is random, so that it says nothing and cannot be guessed; only one in
// the store's own map names a file.
func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Get gives the body with an id.
func (s *Store) Get(id string) (Body, error) {
	kept, err := s.entry(id)
	if err != nil {
		return Body{}, err
	}
	return kept.Body, nil
}

func (s *Store) entry(id string) (*entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, ok := s.bodies[id]
	if !ok {
		return nil, ErrGone
	}
	return kept, nil
}

// Whole gives the whole of a body, if it is no longer than limit bytes.
func (s *Store) Whole(id string, limit int64) ([]byte, error) {
	body, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(body.Path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	// One byte past the limit says that it is longer.
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("the body is longer than %d bytes", limit)
	}
	return data, nil
}

// ReadAt gives up to length bytes of a body from offset, and its size. Past
// the end, it gives none.
func (s *Store) ReadAt(id string, offset, length int64) ([]byte, int64, error) {
	body, err := s.Get(id)
	if err != nil {
		return nil, 0, err
	}
	return readAt(body.Path, offset, length)
}

// ReadCopyAt is ReadAt for a copy of a body, such as its JSON indented. write
// makes the copy the first time it is read; it is then kept, and released with
// its body. A body has one copy, so every call gives the same write.
func (s *Store) ReadCopyAt(id string, write func(io.Reader, io.Writer) error, offset, length int64) ([]byte, int64, error) {
	path, err := s.copyOf(id, write)
	if err != nil {
		return nil, 0, err
	}
	return readAt(path, offset, length)
}

// copyOf gives the file of a body's copy, making it if there is none.
func (s *Store) copyOf(id string, write func(io.Reader, io.Writer) error) (string, error) {
	kept, err := s.entry(id)
	if err != nil {
		return "", err
	}
	kept.making.Lock()
	defer kept.making.Unlock()
	s.mu.Lock()
	path := kept.copy
	s.mu.Unlock()
	if path != "" {
		return path, nil
	}
	path, err = writeCopy(kept.Path, write)

	// The body may have been released while the copy was made, which can take
	// seconds: then nothing would remove the copy, so it is removed here.
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bodies[id] != kept {
		if err == nil {
			_ = os.Remove(path)
		}
		return "", ErrGone
	}
	if err != nil {
		return "", err
	}
	kept.copy = path
	return path, nil
}

// writeCopy writes a file made from the file at path, beside it.
func writeCopy(path string, write func(io.Reader, io.Writer) error) (string, error) {
	in, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(path), "copy-")
	if err != nil {
		return "", err
	}
	err = write(in, out)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

func readAt(path string, offset, length int64) ([]byte, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, 0, err
	}
	if offset < 0 || offset >= info.Size() {
		return nil, info.Size(), nil
	}
	page := make([]byte, min(length, info.Size()-offset))
	n, err := file.ReadAt(page, offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, 0, err
	}
	return page[:n], info.Size(), nil
}

// Open opens a body to be read whole, as a stream; the caller closes it.
func (s *Store) Open(id string) (*os.File, error) {
	body, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	return os.Open(body.Path)
}

// Release removes a body and its copy. An id that names none is ignored, as the
// body is already gone.
func (s *Store) Release(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, ok := s.bodies[id]
	if !ok {
		return
	}
	delete(s.bodies, id)
	_ = os.Remove(kept.Path)
	if kept.copy != "" {
		_ = os.Remove(kept.copy)
	}
}

// Close removes every body, and the folder.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bodies = map[string]*entry{}
	if s.dir == "" {
		return nil
	}
	err := os.RemoveAll(s.dir)
	s.dir = ""
	return err
}
