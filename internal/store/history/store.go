// Package history keeps what has been sent, in one JSON file for each
// collection.
// It knows nothing about the app.
package history

import (
	"regexp"
	"slices"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/storage"
)

const (
	// version is written in every file, so that a later format can be told apart.
	version   = 1
	extension = ".json"

	// Max is how many entries a collection keeps.
	Max = 200
	// MaxBody is the longest text body that is kept.
	MaxBody = 256 << 10
)

// Entry is one send of a request.
type Entry struct {
	ID int `json:"id"`
	// At is when it was sent, in milliseconds since 1970.
	At      int64           `json:"at"`
	Request storage.Request `json:"request"`
	// Token is where the bearer token was kept before the request held it. It is
	// read from older files and never written.
	Token    string  `json:"token,omitempty"`
	Status   int     `json:"status"` // Status is 0 if no response came.
	Duration float64 `json:"duration"`
	// BodyLeftOut says that the body was too long to keep.
	BodyLeftOut bool `json:"bodyLeftOut"`
}

type file struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"` // The newest entry is first.
}

// Store keeps the history in a folder that only the user can read.
type Store struct {
	Dir string
}

func (s Store) files() diskfile.PerCollection {
	return diskfile.PerCollection{Dir: s.Dir, Extension: extension, What: "the history"}
}

// List returns a collection's entries, the newest first.
func (s Store) List(collection string) ([]Entry, error) {
	var f file
	if err := s.files().ReadJSON(collection, version, &f); err != nil {
		return nil, err
	}
	if f.Entries == nil {
		f.Entries = []Entry{}
	}
	for i, e := range f.Entries {
		if e.Token != "" {
			f.Entries[i].Request.Bearer.Token, f.Entries[i].Token = e.Token, ""
		}
	}
	return f.Entries, nil
}

// Add records a send without its secrets, and drops the oldest entries beyond
// Max.
func (s Store) Add(collection string, entry Entry) error {
	entries, err := s.List(collection)
	if err != nil {
		return err
	}
	entry.ID = 1
	for _, other := range entries {
		entry.ID = max(entry.ID, other.ID+1)
	}
	entries = append([]Entry{withoutSecrets(entry)}, entries...)
	return s.write(collection, entries[:min(len(entries), Max)])
}

// Delete removes one entry.
func (s Store) Delete(collection string, id int) error {
	entries, err := s.List(collection)
	if err != nil {
		return err
	}
	return s.write(collection, slices.DeleteFunc(entries, func(e Entry) bool { return e.ID == id }))
}

// Clear removes a collection's history, even one that cannot be read.
func (s Store) Clear(collection string) error {
	return s.files().Remove(collection)
}

// Rename moves the history of a collection that has been renamed.
func (s Store) Rename(from, to string) error {
	return s.files().Rename(from, to)
}

func (s Store) write(collection string, entries []Entry) error {
	return s.files().WriteJSON(collection, file{version, entries})
}

// password matches the password in https://name:password@host.
var password = regexp.MustCompile(`^(\s*[A-Za-z][A-Za-z0-9+.-]*://[^/?#@:]*):[^/?#]*@`)

// withoutSecrets takes out what should not be written to disk unasked, as a
// record is made of every send, whether or not the user meant to keep it. The
// name of a variable is not a secret.
func withoutSecrets(e Entry) Entry {
	e.Request, e.Token = storage.WithoutSecrets(e.Request), ""
	e.Request.URL = password.ReplaceAllString(e.Request.URL, "$1@")
	e.Request.URL = withoutSecretQuery(e.Request.URL)
	token := password.ReplaceAllString(e.Request.OAuth2.TokenURL, "$1@")
	e.Request.OAuth2.TokenURL = withoutSecretQuery(token)
	e.Request.Params = withoutSecretRows(e.Request.Params)
	e.Request.Headers = withoutSecretRows(e.Request.Headers)
	e.Request.Body.Form = withoutSecretRows(e.Request.Body.Form)
	e.Request.Body.Multipart = withoutSecretRows(e.Request.Body.Multipart)
	// The scripts were not sent, and may hold a key of their own.
	e.Request.Pre, e.Request.Tests = "", ""
	if len(e.Request.Body.Text) > MaxBody {
		e.Request.Body.Text = ""
		e.BodyLeftOut = true
	}
	return e
}
