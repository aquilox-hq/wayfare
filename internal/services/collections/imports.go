// This file imports other tools' files, and Wayfare's own, as new collections
// and environments.

package collections

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"wayfare/internal/formats/bruno"
	"wayfare/internal/formats/envtransfer"
	"wayfare/internal/formats/openapi"
	"wayfare/internal/formats/postman"
	"wayfare/internal/formats/wayfare"
	"wayfare/internal/services/files"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// Format is a kind of file that can be imported. Wayfare and Postman
// collections can also be exported.
type Format string

// The formats that can be imported.
const (
	FormatWayfare            Format = "wayfare"             // A collection with the environments, as Wayfare exports it.
	FormatPostman            Format = "postman"             // A Postman collection, version 2.0 or 2.1.
	FormatPostmanEnvironment Format = "postman-environment" // A Postman environment, which Postman keeps apart.
	FormatOpenAPI            Format = "openapi"             // An OpenAPI 3 file, in JSON or YAML.
	FormatBruno              Format = "bruno"               // A Bruno collection as one OpenCollection YAML file.
)

// picked says how the file picker asks for a file of each format.
var picked = map[Format]struct {
	title string
	kind  files.Kind
}{
	FormatWayfare:            {"Import a Wayfare collection", files.WayfareCollection},
	FormatPostman:            {"Import a Postman collection", files.PostmanCollection},
	FormatPostmanEnvironment: {"Import a Postman environment", files.PostmanEnvironment},
	FormatOpenAPI:            {"Import an OpenAPI file", files.OpenAPIFile},
	FormatBruno:              {"Import a Bruno collection", files.BrunoCollection},
}

// Import asks for a file of a format and saves what it holds.
func (s *CollectionService) Import(format Format) (Transfer, error) {
	ask, ok := picked[format]
	if !ok {
		return Transfer{}, fmt.Errorf("unknown format %q", format)
	}
	path, err := files.PickToOpen(ask.title, ask.kind)
	if err != nil || path == "" {
		return Transfer{}, err
	}
	return s.importFrom(format, path)
}

// ImportText saves what was dropped on the window. name is the file's, to say
// what was imported.
func (s *CollectionService) ImportText(format Format, name, text string) (Transfer, error) {
	if err := files.CheckImportSize(len(text)); err != nil {
		return Transfer{}, err
	}
	return s.add(format, name, []byte(text))
}

// importFrom reads the file at path and saves it.
func (s *CollectionService) importFrom(format Format, path string) (Transfer, error) {
	data, err := files.ReadImport(path)
	if err != nil {
		return Transfer{}, err
	}
	return s.add(format, path, data)
}

// read is what a file holds. A Postman environment holds no collection.
type read struct {
	tree         *storage.Tree
	environments []environment.Environment
	notes        []string
}

// decode reads data as the format the user chose. path names the file, for a
// format whose files carry no name.
func decode(format Format, path string, data []byte) (read, error) {
	switch format {
	case FormatWayfare:
		tree, envs, notes, err := wayfare.Decode(data)
		return read{&tree, envs, notes}, err
	case FormatPostman:
		tree, notes, err := postman.Decode(data)
		return read{&tree, nil, notes}, err
	case FormatPostmanEnvironment:
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		e, err := envtransfer.Decode(data, envtransfer.Postman, name)
		return read{nil, []environment.Environment{e}, []string{}}, err
	case FormatOpenAPI:
		result, notes, err := openapi.Decode(data)
		return read{&result.Tree, []environment.Environment{result.Environment}, notes}, err
	case FormatBruno:
		tree, envs, notes, err := bruno.Decode(data)
		return read{&tree, envs, notes}, err
	}
	return read{}, fmt.Errorf("unknown format %q", format)
}

// add reads data as the format the user chose, and saves what it holds: the
// collection first, then the environments, under names that are free.
func (s *CollectionService) add(format Format, path string, data []byte) (Transfer, error) {
	got, err := decode(format, path, data)
	if err != nil {
		return Transfer{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	done := Transfer{Path: path, Environments: []string{}, Notes: got.notes}
	if got.tree != nil {
		name, err := s.store.Add(*got.tree)
		if err != nil {
			return Transfer{}, err
		}
		done.Collection, done.Requests = name, len(got.tree.AllRequests())
		s.unmarked = s.markAll(name)
		// OpenAPI's one environment is made for this collection, so it shares
		// the name the collection was given.
		if format == FormatOpenAPI {
			got.environments[0].Name = name
		}
	}
	for _, e := range got.environments {
		added, err := s.environments.Add(e)
		if err != nil {
			// What was saved is no use without its variables, so it is undone.
			if done.Collection != "" {
				err = errors.Join(err, s.store.DeleteCollection(done.Collection))
			}
			for _, name := range done.Environments {
				err = errors.Join(err, s.environments.DeleteNamed(name))
			}
			return Transfer{}, err
		}
		done.Environments = append(done.Environments, added.Name)
	}
	return done, nil
}

// markAll notes that the user has just made every request of a collection.
func (s *CollectionService) markAll(collection string) error {
	library, err := s.store.List()
	if err != nil {
		return err
	}
	var paths []string
	for _, saved := range library.Requests {
		if saved.Collection == collection {
			paths = append(paths, saved.Path)
		}
	}
	return s.marks.Saved(paths...)
}
