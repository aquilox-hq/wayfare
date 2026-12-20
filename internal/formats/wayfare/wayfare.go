// Package wayfare writes and reads a collection, with the environments, as one
// JSON file of Wayfare's own. A file that is read is not trusted: no secret and
// no file path is taken from it.
package wayfare

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"wayfare/internal/formats/envtransfer"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// mark says that a JSON file is a Wayfare collection, and version which form of
// it. A change to the form raises the version.
const (
	mark    = "wayfare-collection"
	version = 1
)

// These notes say what an import may have to leave out.
const (
	lostSecrets = "Typed tokens, passwords and keys were not imported. Enter them on the Auth tab."
	lostFiles   = "Files to upload were not linked. Choose them again."
	lostAuth    = "Sign-in of a kind this Wayfare does not know was left out."
)

type file struct {
	Format       string            `json:"format"`
	Version      int               `json:"version"`
	Name         string            `json:"name"`
	SignIn       storage.SignIn    `json:"signIn"`
	Requests     []storage.Request `json:"requests"`
	Folders      []folder          `json:"folders"`
	Environments []json.RawMessage `json:"environments"`
}

type folder struct {
	Name     string            `json:"name"`
	SignIn   storage.SignIn    `json:"signIn"`
	Requests []storage.Request `json:"requests"`
}

// Encode writes a collection and environments. Typed secrets are left out of
// the requests, as in their own files, and Secret values out of the
// environments, as in an environment's export.
func Encode(tree storage.Tree, environments []environment.Environment) ([]byte, error) {
	out := file{Format: mark, Version: version, Name: tree.Name, SignIn: withoutSecrets(tree.SignIn),
		Requests: requests(tree.Requests), Folders: []folder{}, Environments: []json.RawMessage{}}
	for _, f := range tree.Folders {
		out.Folders = append(out.Folders, folder{Name: f.Name, SignIn: withoutSecrets(f.SignIn), Requests: requests(f.Requests)})
	}
	for _, e := range environments {
		data, err := envtransfer.Encode(e, envtransfer.Wayfare)
		if err != nil {
			return nil, err
		}
		out.Environments = append(out.Environments, data)
	}
	return json.MarshalIndent(out, "", "\t")
}

func requests(in []storage.Request) []storage.Request {
	out := []storage.Request{}
	for _, r := range in {
		out = append(out, storage.WithoutSecrets(r))
	}
	return out
}

func withoutSecrets(s storage.SignIn) storage.SignIn {
	var r storage.Request
	r.SetSignIn(s)
	return storage.WithoutSecrets(r).SignIn()
}

type reader struct{ notes []string }

func (r *reader) note(what string) {
	if !slices.Contains(r.notes, what) {
		r.notes = append(r.notes, what)
	}
}

// Decode reads a collection and its environments, and says what of them could
// not be kept.
func Decode(data []byte) (storage.Tree, []environment.Environment, []string, error) {
	var in file
	if err := json.Unmarshal(data, &in); err != nil || in.Format != mark {
		if err == nil || json.Valid(data) {
			return storage.Tree{}, nil, nil, errors.New("not a Wayfare collection")
		}
		return storage.Tree{}, nil, nil, fmt.Errorf("not a Wayfare collection: %w", err)
	}
	if in.Version > version {
		return storage.Tree{}, nil, nil, fmt.Errorf("it was written by a newer Wayfare (version %d)", in.Version)
	}
	r := &reader{notes: []string{}}
	tree := storage.Tree{Name: in.Name, SignIn: r.signIn(in.SignIn, false), Requests: r.requests(in.Requests)}
	for _, f := range in.Folders {
		tree.Folders = append(tree.Folders, storage.Folder{Name: f.Name, SignIn: r.signIn(f.SignIn, true), Requests: r.requests(f.Requests)})
	}
	var environments []environment.Environment
	for _, raw := range in.Environments {
		e, err := envtransfer.Decode(raw, envtransfer.Wayfare, "")
		if err != nil {
			return storage.Tree{}, nil, nil, fmt.Errorf("read an environment: %w", err)
		}
		environments = append(environments, e)
	}
	return tree, environments, r.notes, nil
}

// known are the ways to sign in that a file may name.
var known = []storage.AuthType{storage.AuthNone, storage.AuthBearer, storage.AuthBasic,
	storage.AuthAPIKey, storage.AuthOAuth2, storage.AuthInherit}

// signIn keeps a sign-in, without a typed secret. Only a folder or a request may
// inherit.
func (r *reader) signIn(in storage.SignIn, mayInherit bool) storage.SignIn {
	if !slices.Contains(known, in.Auth) || (in.Auth == storage.AuthInherit && !mayInherit) {
		if in.Auth != "" {
			r.note(lostAuth)
		}
		in = storage.SignIn{Auth: storage.AuthNone}
		if mayInherit {
			in.Auth = storage.AuthInherit
		}
	}
	kept := withoutSecrets(in)
	if kept != in {
		r.note(lostSecrets)
	}
	return kept
}

func (r *reader) requests(in []storage.Request) []storage.Request {
	out := []storage.Request{}
	for _, request := range in {
		request.SetSignIn(r.signIn(request.SignIn(), true))
		// A file is never sent because a file said so.
		if request.Body.File != "" {
			request.Body.File = ""
			r.note(lostFiles)
		}
		for i := range request.Body.Multipart {
			if row := &request.Body.Multipart[i]; row.File {
				row.Value = ""
				r.note(lostFiles)
			}
		}
		out = append(out, request)
	}
	return out
}
