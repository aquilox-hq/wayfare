// Package collections is the service that keeps the user's saved requests,
// folders and collections, exports them as Postman collections, and imports
// those and OpenAPI files.
package collections

import (
	"errors"
	"fmt"
	"sync"

	"wayfare/internal/core/cookies"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/history"
	"wayfare/internal/services/runs"
	"wayfare/internal/store/storage"
)

// CollectionService keeps the user's saved requests.
type CollectionService struct {
	store   storage.Store
	cookies *cookies.Jars
	history *history.HistoryService
	runs    *runs.RunService
	// environments takes the one an import makes.
	environments *environments.EnvironmentService
	mu           sync.Mutex // Calls arrive at the same time, and file names must not collide.
}

// New makes the service, keeping saved requests in a folder. History and runs
// follow a collection that is renamed or deleted, and so do its cookies.
func New(dir string, jars *cookies.Jars, sent *history.HistoryService, ran *runs.RunService, envs *environments.EnvironmentService) *CollectionService {
	return &CollectionService{store: storage.Store{Dir: dir}, cookies: jars, history: sent, runs: ran, environments: envs}
}

// List returns everything that has been saved.
func (s *CollectionService) List() (storage.Library, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.List()
}

// CreateCollection makes an empty collection and returns its name.
func (s *CollectionService) CreateCollection(name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.CreateCollection(name)
}

// RenameCollection renames a collection, and its history and runs with it.
func (s *CollectionService) RenameCollection(collection, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := s.store.RenameCollection(collection, name)
	if err != nil {
		return "", err
	}
	// History and runs left under the old name would go to the next collection
	// that is given that name, so if they cannot follow, the rename is undone.
	if err := s.moveKept(collection, next); err != nil {
		_, undo := s.store.RenameCollection(next, collection)
		return "", errors.Join(err, undo)
	}
	s.cookies.Rename(collection, next)
	return next, nil
}

// moveKept moves a collection's history and runs to its new name. If the runs
// cannot move, the history is moved back, so the two stay together.
func (s *CollectionService) moveKept(from, to string) error {
	if err := s.history.Rename(from, to); err != nil {
		return fmt.Errorf("move the history: %w", err)
	}
	if err := s.runs.Rename(from, to); err != nil {
		return errors.Join(fmt.Errorf("move the runs: %w", err), s.history.Rename(to, from))
	}
	return nil
}

// DeleteCollection removes a collection's requests, and the collection if that
// empties it. Its history and runs are cleared after that, so that a collection
// that could not be deleted keeps them.
func (s *CollectionService) DeleteCollection(collection string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.DeleteCollection(collection); err != nil {
		return err
	}
	s.cookies.Drop(collection)
	// Said, as a later collection of the same name would receive what is left.
	if err := errors.Join(s.history.Drop(collection), s.runs.Drop(collection)); err != nil {
		return fmt.Errorf("the collection was deleted, but its history or runs could not be cleared: %w", err)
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
	return s.store.Create(collection, folder, request)
}

// Update writes over a saved request. Its name is left as it is.
func (s *CollectionService) Update(path string, request storage.Request) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Update(path, request)
}

// Rename changes a saved request's name.
func (s *CollectionService) Rename(path, name string) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Rename(path, name)
}

// Move puts a saved request in another folder of its collection. A folder of
// "" is the collection's top.
func (s *CollectionService) Move(path, folder string) (storage.Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Move(path, folder)
}

// Delete removes a saved request.
func (s *CollectionService) Delete(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Delete(path)
}

// RenameFolder renames a folder, given as collection/folder.
func (s *CollectionService) RenameFolder(folder, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.RenameFolder(folder, name)
}

// DeleteFolder removes a folder's requests, and the folder if that empties it.
func (s *CollectionService) DeleteFolder(folder string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.DeleteFolder(folder)
}

// SetSignIn sets how a collection, or a folder given as collection/folder, signs
// in.
func (s *CollectionService) SetSignIn(path string, signIn storage.SignIn) error {
	return s.store.SetSignIn(path, signIn)
}
