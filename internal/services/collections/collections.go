// Package collections is the service that keeps the user's saved requests,
// folders and collections, exports them as Postman collections, and imports
// those and OpenAPI files.
package collections

import (
	"errors"
	"fmt"
	"path"
	"sync"

	"wayfare/internal/core/cookies"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/history"
	"wayfare/internal/services/runs"
	"wayfare/internal/store/modified"
	"wayfare/internal/store/storage"
	"wayfare/internal/store/typedsecrets"
)

// CollectionService keeps the user's saved requests.
type CollectionService struct {
	store storage.Store
	typed typedsecrets.Store // The secrets typed in the requests, which their files do not hold.
	marks modified.Store     // Who last modified each request.
	// unmarked is why the last mark could not be written, for List to say: the save
	// itself went well.
	unmarked error
	cookies  *cookies.Jars
	history  *history.HistoryService
	runs     *runs.RunService
	// environments takes the one an import makes.
	environments *environments.EnvironmentService
	mu           sync.Mutex // Calls arrive at the same time, and file names must not collide.
}

// New makes the service, keeping saved requests in a folder, the secrets typed in
// them in a store of their own, and who last modified each in another. History and
// runs follow a collection that is renamed or deleted, and so do its cookies.
func New(dir string, typed typedsecrets.Store, marks modified.Store, jars *cookies.Jars, sent *history.HistoryService, ran *runs.RunService, envs *environments.EnvironmentService) *CollectionService {
	return &CollectionService{store: storage.Store{Dir: dir}, typed: typed, marks: marks, cookies: jars, history: sent, runs: ran, environments: envs}
}

// List returns everything that has been saved, with the secrets typed in requests.
func (s *CollectionService) List() (storage.Library, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	library, err := s.store.List()
	if err != nil {
		return library, err
	}
	// The requests are of use without their secrets, so this does not hide them.
	if err := s.typed.Fill(library.Requests); err != nil {
		library.Problems = append(library.Problems, err.Error())
	}
	if err := errors.Join(s.marks.Fill(library.Requests), s.unmarked); err != nil {
		library.Problems = append(library.Problems, err.Error())
	}
	return library, nil
}

// withSecret gives a saved request as List would: its file, and its typed secret.
func (s *CollectionService) withSecret(saved storage.Saved) (storage.Saved, error) {
	saved.Request = storage.WithoutSecrets(saved.Request)
	one := []storage.Saved{saved}
	err := s.typed.Fill(one)
	return one[0], err
}

// CreateCollection makes an empty collection and returns its name.
func (s *CollectionService) CreateCollection(name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.CreateCollection(name)
}

// RenameCollection renames a collection, and its history, runs and typed secrets with it.
func (s *CollectionService) RenameCollection(collection, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := s.store.RenameCollection(collection, name)
	if err != nil {
		return "", err
	}
	// What is left under the old name would go to the next collection
	// that is given that name, so if they cannot follow, the rename is undone.
	if err := s.moveKept(collection, next); err != nil {
		_, undo := s.store.RenameCollection(next, collection)
		return "", errors.Join(err, undo)
	}
	s.cookies.Rename(collection, next)
	s.unmarked = s.marks.Move(collection, next)
	return next, nil
}

// moveKept moves a collection's history, runs and typed secrets to its new name.
// If one cannot move, those before it are moved back, so that they stay together.
func (s *CollectionService) moveKept(from, to string) error {
	if err := s.history.Rename(from, to); err != nil {
		return fmt.Errorf("move the history: %w", err)
	}
	if err := s.runs.Rename(from, to); err != nil {
		return errors.Join(fmt.Errorf("move the runs: %w", err), s.history.Rename(to, from))
	}
	if err := s.typed.Move(from, to); err != nil {
		return errors.Join(err, s.runs.Rename(to, from), s.history.Rename(to, from))
	}
	return nil
}

// DeleteCollection removes a collection's requests, and the collection if that
// empties it. Its history, runs and typed secrets are cleared after that, so that a collection
// that could not be deleted keeps them.
func (s *CollectionService) DeleteCollection(collection string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.DeleteCollection(collection); err != nil {
		return err
	}
	s.cookies.Drop(collection)
	s.unmarked = s.marks.Drop(collection)
	// Said, as a later collection of the same name would receive what is left.
	if err := errors.Join(s.history.Drop(collection), s.runs.Drop(collection), s.typed.Drop(collection)); err != nil {
		return fmt.Errorf("the collection was deleted, but its history, runs or typed secrets could not be cleared: %w", err)
	}
	return nil
}

// CreateFolder makes an empty folder in a collection.
func (s *CollectionService) CreateFolder(collection, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.CreateFolder(collection, name)
}

// Create saves a new request in a collection. A folder of "" is the
// collection's top.
func (s *CollectionService) Create(collection, folder string, request storage.Request) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	saved, err := s.store.Create(collection, folder, request)
	if err != nil {
		return storage.Saved{}, err
	}
	if err := s.typed.Keep(saved.Path, request); err != nil {
		return storage.Saved{}, errors.Join(err, s.store.Delete(saved.Path))
	}
	s.unmarked = s.marks.Saved(saved.Path)
	return s.withSecret(saved)
}

// Update writes over a saved request. Its name is left as it is.
func (s *CollectionService) Update(path string, request storage.Request) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.update(path, request)
}

// Change edits a saved request as it is on disk now, and saves it. Reading and
// writing happen under one lock, so that a save of the user cannot land in between
// and be lost. An error from edit leaves the request as it is. It is for the agent
// service, not the frontend.
//
//wails:ignore
func (s *CollectionService) Change(path string, edit func(storage.Request) (storage.Request, error)) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now, err := s.store.Get(path)
	if err != nil {
		return storage.Saved{}, err
	}
	if now, err = s.withSecret(now); err != nil {
		return storage.Saved{}, err
	}
	next, err := edit(now.Request)
	if err != nil {
		return storage.Saved{}, err
	}
	return s.update(path, next)
}

// update is Update for a caller that holds the lock.
func (s *CollectionService) update(path string, request storage.Request) (storage.Saved, error) {
	// Kept first, so that if it cannot be, the file is as it was.
	if err := s.typed.Keep(path, request); err != nil {
		return storage.Saved{}, err
	}
	saved, err := s.store.Update(path, request)
	if err != nil {
		return storage.Saved{}, err
	}
	s.unmarked = s.marks.Saved(saved.Path)
	return s.withSecret(saved)
}

// Rename changes a saved request's name.
func (s *CollectionService) Rename(path, name string) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	saved, err := s.store.Rename(path, name)
	if err != nil {
		return storage.Saved{}, err
	}
	return s.follow(path, saved)
}

// follow moves what is kept of a request to where its file is now.
func (s *CollectionService) follow(from string, saved storage.Saved) (storage.Saved, error) {
	s.unmarked = errors.Join(s.marks.Drop(from), s.marks.Saved(saved.Path))
	if err := s.typed.Move(from, saved.Path); err != nil {
		return storage.Saved{}, fmt.Errorf("the request is now at %s, but its typed secret could not follow: %w", saved.Path, err)
	}
	return s.withSecret(saved)
}

// Move puts a saved request in another folder of its collection. A folder of
// "" is the collection's top.
func (s *CollectionService) Move(path, folder string) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	saved, err := s.store.Move(path, folder)
	if err != nil {
		return storage.Saved{}, err
	}
	return s.follow(path, saved)
}

// Delete removes a saved request, and the secret typed in it.
func (s *CollectionService) Delete(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Delete(path); err != nil {
		return err
	}
	s.unmarked = s.marks.Drop(path)
	return s.forget(path)
}

// forget drops the typed secrets of what was deleted at a path.
func (s *CollectionService) forget(path string) error {
	if err := s.typed.Drop(path); err != nil {
		return fmt.Errorf("it was deleted, but not the secrets typed in it: %w", err)
	}
	return nil
}

// RenameFolder renames a folder, given as collection/folder.
func (s *CollectionService) RenameFolder(folder, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := s.store.RenameFolder(folder, name)
	if err != nil {
		return "", err
	}
	if err := s.typed.Move(folder, next); err != nil {
		_, undo := s.store.RenameFolder(next, path.Base(folder))
		return "", errors.Join(err, undo)
	}
	s.unmarked = s.marks.Move(folder, next)
	return next, nil
}

// DeleteFolder removes a folder's requests, and the folder if that empties it.
func (s *CollectionService) DeleteFolder(folder string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.DeleteFolder(folder); err != nil {
		return err
	}
	s.unmarked = s.marks.Drop(folder)
	return s.forget(folder)
}

// SetSignIn sets how a collection, or a folder given as collection/folder, signs
// in.
func (s *CollectionService) SetSignIn(path string, signIn storage.SignIn) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.SetSignIn(path, signIn)
}

// Alone does something to the saved requests while nothing else changes them. It
// is for undoing what an agent did.
//
//wails:ignore
func (s *CollectionService) Alone(do func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return do()
}

// Wrote notes that an agent, or the user for "", wrote requests without this
// service, or through it for the agent: see modified.Store.Wrote.
//
//wails:ignore
func (s *CollectionService) Wrote(agent string, files map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unmarked = s.marks.Wrote(agent, files)
}
