// Package environments is the service that keeps the user's environments, and
// keeps them as files.
package environments

import (
	"errors"
	"sync"

	"wayfare/internal/store/environment"
	"wayfare/internal/store/secrets"
)

// EnvironmentService keeps the user's environments.
type EnvironmentService struct {
	store environment.Store
	mu    sync.Mutex // Calls arrive at the same time, and names must not collide.
}

// New makes the service, keeping environments in a folder, and their Secret
// values encrypted with the key in keyFile.
func New(dir, keyFile string) *EnvironmentService {
	return &EnvironmentService{store: environment.Store{Dir: dir, Key: secrets.Key{File: keyFile}}}
}

// List returns every environment. The screen asks for it at the start, so it
// first encrypts the Secret values that an earlier version left as plain text.
func (s *EnvironmentService) List() (environment.Listing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	plain, err := s.store.EncryptPlain()
	if err != nil {
		return environment.Listing{}, err
	}
	list, err := s.store.List()
	list.Plain = plain
	return list, err
}

// Create makes an empty environment.
func (s *EnvironmentService) Create(name string) (environment.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Create(name)
}

// Duplicate saves a copy of an environment, under a name that is free.
func (s *EnvironmentService) Duplicate(id string) (environment.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.existing(id)
	if err != nil {
		return environment.Environment{}, err
	}
	e.Name += " copy"
	return s.store.Add(e)
}

// Add saves an environment that came from elsewhere, under a name that is free.
//
//wails:ignore
func (s *EnvironmentService) Add(e environment.Environment) (environment.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Add(e)
}

// Save writes over an environment.
func (s *EnvironmentService) Save(e environment.Environment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Save(e)
}

// Delete removes an environment.
func (s *EnvironmentService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Delete(id)
}

// DeleteNamed removes the environment of a name. It is for undoing an import.
//
//wails:ignore
func (s *EnvironmentService) DeleteNamed(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.store.List()
	if err != nil {
		return err
	}
	for _, e := range list.Environments {
		if e.Name == name {
			return s.store.Delete(e.ID)
		}
	}
	return nil
}

// Load reads an environment as it is on disk now. An empty ID, or the ID of an
// environment that is gone, gives an empty environment. It is for the request service, not the
// frontend.
//
//wails:ignore
func (s *EnvironmentService) Load(id string) (environment.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Get(id)
}

// Change edits an environment as it is on disk now and saves it. Reading and
// writing happen under one lock, so that a save from the Environments dialog,
// or from another send's script, cannot land in between and be lost. An error from
// edit leaves the file as it is. It is for the other services, not the frontend.
//
//wails:ignore
func (s *EnvironmentService) Change(id string, edit func(*environment.Environment) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.existing(id)
	if err != nil {
		return err
	}
	if err := edit(&e); err != nil {
		return err
	}
	return s.store.Save(e)
}

// Alone does something to the files of the environments while nothing else changes
// them. It is for undoing what an agent did.
//
//wails:ignore
func (s *EnvironmentService) Alone(do func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return do()
}

// errGone is returned for an environment that was deleted.
var errGone = errors.New("the environment is gone")

// existing reads an environment, refusing one that is gone. The caller holds
// the lock.
func (s *EnvironmentService) existing(id string) (environment.Environment, error) {
	e, err := s.store.Get(id)
	if err != nil {
		return environment.Environment{}, err
	}
	if e.ID == "" {
		return environment.Environment{}, errGone
	}
	return e, nil
}
