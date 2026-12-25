package requests

import (
	"wayfare/internal/core/sending"
	"wayfare/internal/formats/postman"
	"wayfare/internal/services/files"
	"wayfare/internal/store/storage"
)

// ScriptTransfer is what an export or an import of scripts did. Path is "" if
// the user chose no file.
type ScriptTransfer struct {
	Path    string          `json:"path"`
	Request string          `json:"request"` // Request names the request in the file that the scripts came from.
	Scripts sending.Scripts `json:"scripts"`
	Notes   []string        `json:"notes"` // Notes say what could not be carried over.
}

// ExportRequest asks the user where to save a request, and writes it there
// with its scripts, as a Postman collection of one request. Its token is not
// included.
func (s *RequestService) ExportRequest(request storage.Request) (ScriptTransfer, error) {
	path, err := files.PickToSave(request.Name+".postman_collection.json", files.PostmanCollection)
	if err != nil || path == "" {
		return ScriptTransfer{}, err
	}
	return exportRequestTo(request, path)
}

// exportRequestTo writes a request with its scripts to a path.
func exportRequestTo(request storage.Request, path string) (ScriptTransfer, error) {
	data, err := postman.Encode(storage.Tree{Name: request.Name, Requests: []storage.Request{request}})
	if err != nil {
		return ScriptTransfer{}, err
	}
	if err := files.WriteExport(path, data, 0o644); err != nil {
		return ScriptTransfer{}, err
	}
	notes := postman.ScriptNotes(request)
	return ScriptTransfer{Path: path, Request: request.Name, Scripts: sending.Scripts{Pre: request.Pre, Tests: request.Tests}, Notes: notes}, nil
}

// ImportScripts asks for a Postman collection and returns the scripts of the
// request in it that is named name, or of the only request there is.
func (s *RequestService) ImportScripts(name string) (ScriptTransfer, error) {
	path, err := files.PickToOpen("Import scripts from a Postman collection", files.PostmanCollection)
	if err != nil || path == "" {
		return ScriptTransfer{}, err
	}
	return importScriptsFrom(path, name)
}

// importScriptsFrom reads the scripts of a request from the file at path.
func importScriptsFrom(path, name string) (ScriptTransfer, error) {
	data, err := files.ReadImport(path)
	if err != nil {
		return ScriptTransfer{}, err
	}
	tree, notes, err := postman.Decode(data)
	if err != nil {
		return ScriptTransfer{}, err
	}
	chosen, err := postman.ScriptsOf(tree, name)
	if err != nil {
		return ScriptTransfer{}, err
	}
	return ScriptTransfer{Path: path, Request: chosen.Name, Scripts: sending.Scripts{Pre: chosen.Pre, Tests: chosen.Tests}, Notes: notes}, nil
}
