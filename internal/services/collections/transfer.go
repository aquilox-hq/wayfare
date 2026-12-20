package collections

import (
	"fmt"
	"os"
	"strings"

	"wayfare/internal/formats/postman"
	"wayfare/internal/formats/wayfare"
	"wayfare/internal/services/files"
)

// Transfer is what an export or an import did. Path is "" if the user chose no
// file.
type Transfer struct {
	Collection string `json:"collection"`
	Requests   int    `json:"requests"`
	Path       string `json:"path"`
	// Environments are the names of those an import made, or an export carried.
	Environments []string `json:"environments"`
	Notes        []string `json:"notes"` // Notes say what could not be carried over.
}

// Export asks the user where to save a collection, and writes it there in a
// format: Wayfare's, which carries every environment, or Postman's.
func (s *CollectionService) Export(collection string, format Format) (Transfer, error) {
	name, kind := collection+".wayfare.json", files.WayfareCollection
	switch format {
	case FormatWayfare:
	case FormatPostman:
		name, kind = collection+".postman_collection.json", files.PostmanCollection
	default:
		return Transfer{}, fmt.Errorf("a collection cannot be exported as %q", format)
	}
	path, err := files.PickToSave(name, kind)
	if err != nil || path == "" {
		return Transfer{}, err
	}
	return s.exportTo(collection, format, path)
}

// exportTo writes a collection to a path.
func (s *CollectionService) exportTo(collection string, format Format, path string) (Transfer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tree, problems, err := s.store.Read(collection)
	if err != nil {
		return Transfer{}, err
	}
	done := Transfer{Collection: collection, Path: path, Requests: len(tree.AllRequests()), Environments: []string{}, Notes: []string{}}
	var data []byte
	perm := os.FileMode(0o644)
	if format == FormatWayfare {
		listing, err := s.environments.List()
		if err != nil {
			return Transfer{}, err
		}
		for _, problem := range listing.Problems {
			done.Notes = append(done.Notes, "Left out, as it could not be read: "+problem)
		}
		for _, e := range listing.Environments {
			done.Environments = append(done.Environments, e.Name)
		}
		data, err = wayfare.Encode(tree, listing.Environments)
		if err != nil {
			return Transfer{}, err
		}
		perm = 0o600 // The environments hold keys, so only the user may read it.
	} else if data, err = postman.Encode(tree); err != nil {
		return Transfer{}, err
	}
	if err := files.WriteExport(path, data, perm); err != nil {
		return Transfer{}, err
	}
	if len(problems) > 0 {
		done.Notes = append(done.Notes, "Left out, as they could not be read: "+strings.Join(problems, "; "))
	}
	return done, nil
}
