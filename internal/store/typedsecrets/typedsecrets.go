// Package typedsecrets keeps the tokens, passwords and keys that are typed in
// saved requests. A request's own file never holds one, as people put those files
// in Git, so they are here: encrypted, in one file, on this computer alone.
package typedsecrets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/storage"
)

// version is written in the file, so that a later format can be told apart.
const version = 1

// Store keeps the typed secrets in File, encrypted with Key.
type Store struct {
	File string
	Key  secrets.Key
}

// content is what the file holds: the encrypted form of an entry for each request
// that has one, by the request's path in the collections folder.
type content struct {
	Version int               `json:"version"`
	Secrets map[string]string `json:"secrets"`
}

// entry is a secret and what it was typed for. The file of a request may change
// outside the app, as by a git pull, and a new address must not be given a secret
// that was typed for another.
type entry struct {
	Auth     storage.AuthType `json:"auth"`
	Server   string           `json:"server"`
	TokenURL string           `json:"tokenUrl"`
	Secret   string           `json:"secret"`
}

// entryOf is what is kept for a request.
func entryOf(r storage.Request) entry {
	e := entry{Auth: r.Auth, Server: serverOf(r.URL), Secret: r.TypedSecret()}
	if r.Auth == storage.AuthOAuth2 {
		e.TokenURL = r.OAuth2.TokenURL
	}
	return e
}

// SameUse says whether two versions of a request sign in the same way and to the
// same server, so that a secret typed for one is good for the other.
func SameUse(a, b storage.Request) bool {
	was, now := entryOf(a), entryOf(b)
	was.Secret, now.Secret = "", ""
	return was == now
}

var server = regexp.MustCompile(`(?i)^([a-z][a-z0-9+.-]*://)?[^/?#\\]*`)

// serverOf is the scheme and server of an address, as written, with {{variables}}
// and a sign-in before an @. Two addresses with the same one go to the same place.
func serverOf(address string) string {
	return server.FindString(strings.TrimSpace(address))
}

// Fill puts each request's secret back in it, if it still signs in the same way
// and to the same server. One that cannot be decrypted is said in SecretLocked.
func (s Store) Fill(requests []storage.Saved) error {
	kept, err := s.read()
	if err != nil {
		return err
	}
	for i := range requests {
		saved := &requests[i]
		text, found := kept.Secrets[saved.Path]
		// A {{variable}} in the file is newer than the secret it replaced.
		field := saved.Request.SecretField()
		if !found || field == nil || *field != "" {
			continue
		}
		was, err := s.decrypt(text)
		if err != nil {
			saved.SecretLocked = true
			continue
		}
		now := entryOf(saved.Request)
		now.Secret = was.Secret
		if now == was {
			*field = was.Secret
		}
	}
	return nil
}

// Keep writes down the secret typed in a request, which is saved at path, or
// forgets the one it had if there is none now.
func (s Store) Keep(path string, r storage.Request) error {
	kept, err := s.read()
	now := entryOf(r)
	if now.Secret == "" {
		if err != nil {
			return nil // Nothing to keep, so a damaged file, which Fill reports, must not stop a save.
		}
		text, found := kept.Secrets[path]
		if !found {
			return nil
		}
		// The user never saw one that cannot be decrypted, so has not cleared it.
		if _, err := s.decrypt(text); err != nil {
			return nil
		}
		delete(kept.Secrets, path)
		return s.write(kept)
	}
	if err != nil {
		return err
	}
	if text, found := kept.Secrets[path]; found {
		if was, err := s.decrypt(text); err == nil && was == now {
			return nil
		}
	}
	data, err := json.Marshal(now)
	if err != nil {
		return fmt.Errorf("encode the typed secret: %w", err)
	}
	if kept.Secrets[path], err = s.Key.Encrypt(string(data)); err != nil {
		return err
	}
	return s.write(kept)
}

// Move follows a request, folder or collection that has a new path.
func (s Store) Move(from, to string) error {
	if from == to {
		return nil
	}
	return s.change(from, func(all map[string]string, path string) {
		all[to+strings.TrimPrefix(path, from)] = all[path]
		delete(all, path)
	})
}

// Drop forgets the secret of a request, or those in a folder or collection.
func (s Store) Drop(at string) error {
	return s.change(at, func(all map[string]string, path string) { delete(all, path) })
}

// Under returns the secrets of what is at a path and under it, still encrypted, by
// the path of each request. A path of "" is that of them all.
func (s Store) Under(at string) (map[string]string, error) {
	kept, err := s.read()
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(kept.Secrets, func(path, _ string) bool {
		return at != "" && path != at && !strings.HasPrefix(path, at+"/")
	})
	return kept.Secrets, nil
}

// Put writes secrets as Under gave them, and forgets those that are "".
func (s Store) Put(encrypted map[string]string) error {
	if len(encrypted) == 0 {
		return nil
	}
	kept, err := s.read()
	if err != nil {
		return err
	}
	for path, text := range encrypted {
		if text == "" {
			delete(kept.Secrets, path)
		} else {
			kept.Secrets[path] = text
		}
	}
	return s.write(kept)
}

// change edits the entry at a path and those under it, and writes the file if
// there was any.
func (s Store) change(at string, edit func(all map[string]string, path string)) error {
	kept, err := s.read()
	if err != nil {
		return err
	}
	// Found first, as the edits add to and take from the map.
	var paths []string
	for path := range kept.Secrets {
		if path == at || strings.HasPrefix(path, at+"/") {
			paths = append(paths, path)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	for _, path := range paths {
		edit(kept.Secrets, path)
	}
	return s.write(kept)
}

func (s Store) decrypt(text string) (entry, error) {
	var e entry
	data, err := s.Key.Decrypt(text)
	if err != nil {
		return e, err
	}
	return e, json.Unmarshal([]byte(data), &e)
}

func (s Store) read() (content, error) {
	kept := content{Version: version, Secrets: map[string]string{}}
	data, err := os.ReadFile(s.File)
	if errors.Is(err, fs.ErrNotExist) {
		return kept, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &kept)
	}
	if err == nil && kept.Version != version {
		err = fmt.Errorf("it is in version %d, which this app cannot read", kept.Version)
	}
	if err != nil {
		return kept, fmt.Errorf("read the typed secrets in %s: %w", s.File, err)
	}
	if kept.Secrets == nil {
		kept.Secrets = map[string]string{}
	}
	return kept, nil
}

func (s Store) write(kept content) error {
	data, err := json.MarshalIndent(kept, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the typed secrets: %w", err)
	}
	root, err := diskfile.OpenFolder(filepath.Dir(s.File))
	if err != nil {
		return fmt.Errorf("open the folder of the typed secrets: %w", err)
	}
	defer root.Close()
	if err := diskfile.Write(root, filepath.Base(s.File), data); err != nil {
		return fmt.Errorf("write the typed secrets: %w", err)
	}
	return nil
}
