package collections

import (
	"strings"

	"wayfare/internal/formats/postman"
	"wayfare/internal/services/files"
)

// Transfer is what an export or an import did. Collection is "" if the user
// chose no file.
type Transfer struct {
	Collection string   `json:"collection"`
	Requests   int      `json:"requests"`
	Path       string   `json:"path"`
	Notes      []string `json:"notes"` // Notes say what could not be carried over.
}

// Export asks the user where to save a collection, and writes it there for
// Postman and other tools.
func (s *CollectionService) Export(collection string) (Transfer, error) {
	path, err := files.PickToSave(collection+".postman_collection.json", files.PostmanCollection)
	if err != nil || path == "" {
		return Transfer{}, err
	}
	return s.exportTo(collection, path)
}

// exportTo writes a collection to a path.
func (s *CollectionService) exportTo(collection, path string) (Transfer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tree, problems, err := s.store.Read(collection)
	if err != nil {
		return Transfer{}, err
	}
	data, err := postman.Encode(tree)
	if err != nil {
		return Transfer{}, err
	}
	if err := files.WriteExport(path, data, 0o644); err != nil {
		return Transfer{}, err
	}
	done := Transfer{Collection: collection, Path: path, Requests: len(tree.AllRequests()), Notes: []string{}}
	if len(problems) > 0 {
		done.Notes = append(done.Notes, "Left out, as they could not be read: "+strings.Join(problems, "; "))
	}
	return done, nil
}

// Import asks for a Postman collection and saves it as a new collection.
func (s *CollectionService) Import() (Transfer, error) {
	path, err := files.PickToOpen("Import a Postman collection", files.PostmanCollection)
	if err != nil || path == "" {
		return Transfer{}, err
	}
	return s.importFrom(path)
}

// importFrom reads the collection in the file at path and saves it.
func (s *CollectionService) importFrom(path string) (Transfer, error) {
	data, err := files.ReadImport(path)
	if err != nil {
		return Transfer{}, err
	}
	tree, notes, err := postman.Decode(data)
	if err != nil {
		return Transfer{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	name, err := s.store.Add(tree)
	if err != nil {
		return Transfer{}, err
	}
	return Transfer{Collection: name, Path: path, Requests: len(tree.AllRequests()), Notes: notes}, nil
}
