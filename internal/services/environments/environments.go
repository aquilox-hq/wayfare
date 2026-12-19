package environments

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"wayfare/internal/formats/envtransfer"
	"wayfare/internal/services/files"
	"wayfare/internal/store/environment"
)

// EnvironmentService keeps the user's environments.
type EnvironmentService struct {
	store environment.Store
	mu    sync.Mutex // calls arrive at the same time, and names must not collide
}

// New makes the service, keeping environments in a folder.
func New(dir string) *EnvironmentService {
	return &EnvironmentService{store: environment.Store{Dir: dir}}
}

// List returns every environment.
func (s *EnvironmentService) List() (environment.Listing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.List()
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

// EnvironmentTransfer is what an export or an import did. Name is "" if the user
// chose no file.
type EnvironmentTransfer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// maxPasted is the most text taken from the box on the import page.
const maxPasted = 5 << 20

// ExportFile asks where, and writes an environment there in a format.
func (s *EnvironmentService) ExportFile(id string, format envtransfer.Format) (EnvironmentTransfer, error) {
	e, err := s.get(id)
	if err != nil {
		return EnvironmentTransfer{}, err
	}
	path, err := files.PickToSave(e.ID+exportSuffix(format), files.EnvironmentFile(format))
	if err != nil || path == "" {
		return EnvironmentTransfer{}, err
	}
	return exportEnvironment(e, format, path)
}

// ExportText gives an environment as text in a format, to be shown or copied.
func (s *EnvironmentService) ExportText(id string, format envtransfer.Format) (string, error) {
	e, err := s.get(id)
	if err != nil {
		return "", err
	}
	data, err := envtransfer.Encode(e, format)
	return string(data), err
}

// ImportFile asks for a file in a format and saves what is in it as a new environment.
func (s *EnvironmentService) ImportFile(format envtransfer.Format) (EnvironmentTransfer, error) {
	path, err := files.PickToOpen("Import a "+format.Label()+" environment", files.EnvironmentFile(format))
	if err != nil || path == "" {
		return EnvironmentTransfer{}, err
	}
	return s.importFrom(path, format)
}

// ImportText saves the text of an environment in a format as a new one. A
// format whose files have no name gives it name.
func (s *EnvironmentService) ImportText(format envtransfer.Format, text, name string) (EnvironmentTransfer, error) {
	if len(text) > maxPasted {
		return EnvironmentTransfer{}, errors.New("the text is larger than 5 MB")
	}
	return s.add([]byte(text), format, name, "")
}

// Load reads an environment as it is on disk now. An ID of "", or of one that
// is gone, gives an empty environment. It is for the request service, not the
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
// or from another send's script, cannot land in between and be lost. It is for
// the request service, not the frontend.
//
//wails:ignore
func (s *EnvironmentService) Change(id string, edit func(*environment.Environment)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.existing(id)
	if err != nil {
		return err
	}
	edit(&e)
	return s.store.Save(e)
}

// errGone is returned for an environment that was deleted.
var errGone = errors.New("the environment is gone")

// get reads an environment, refusing one that is gone.
func (s *EnvironmentService) get(id string) (environment.Environment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.existing(id)
}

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

// exportSuffix is the end of the name that a file of the format is offered under.
func exportSuffix(format envtransfer.Format) string {
	if format == envtransfer.Postman {
		return ".postman_environment.json"
	}
	return format.Extension()
}

func exportEnvironment(e environment.Environment, format envtransfer.Format, path string) (EnvironmentTransfer, error) {
	data, err := envtransfer.Encode(e, format)
	if err != nil {
		return EnvironmentTransfer{}, err
	}
	// it holds keys
	if err := files.WriteExport(path, data, 0o600); err != nil {
		return EnvironmentTransfer{}, err
	}
	return EnvironmentTransfer{ID: e.ID, Name: e.Name, Path: path}, nil
}

func (s *EnvironmentService) importFrom(path string, format envtransfer.Format) (EnvironmentTransfer, error) {
	data, err := files.ReadImport(path)
	if err != nil {
		return EnvironmentTransfer{}, err
	}
	// a file with no name for the environment gives its own
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return s.add(data, format, name, path)
}

func (s *EnvironmentService) add(data []byte, format envtransfer.Format, name, path string) (EnvironmentTransfer, error) {
	decoded, err := envtransfer.Decode(data, format, name)
	if err != nil {
		return EnvironmentTransfer{}, fmt.Errorf("read it as a %s environment: %w", format.Label(), err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	added, err := s.store.Add(decoded)
	if err != nil {
		return EnvironmentTransfer{}, err
	}
	return EnvironmentTransfer{ID: added.ID, Name: added.Name, Path: path}, nil
}
