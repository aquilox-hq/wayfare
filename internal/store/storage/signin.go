// This file keeps how a collection or a folder signs in, for the requests in it
// that inherit it.

package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/diskfile"
)

// signInFile is hidden, so that versions of the app without it do not take it
// for a request.
const signInFile = ".folder.yaml"

// SignIn is a way to sign in and what it sends. The zero value sets nothing.
type SignIn struct {
	Auth   AuthType         `json:"auth" yaml:"auth"`
	Bearer Bearer           `json:"bearer" yaml:"bearer,omitempty"`
	Basic  engine.BasicAuth `json:"basic" yaml:"basic,omitempty"`
	APIKey engine.APIKey    `json:"apiKey" yaml:"apikey,omitempty"`
	OAuth2 engine.OAuth2    `json:"oauth2" yaml:"oauth2,omitempty"`
}

type signInContent struct {
	Version int `yaml:"version"`
	SignIn  `yaml:",inline"`
}

// SignIn returns how a request signs in.
func (r Request) SignIn() SignIn {
	return SignIn{r.Auth, r.Bearer, r.Basic, r.APIKey, r.OAuth2}
}

// SetSignIn changes how a request signs in.
func (r *Request) SetSignIn(s SignIn) {
	r.Auth, r.Bearer, r.Basic, r.APIKey, r.OAuth2 = s.Auth, s.Bearer, s.Basic, s.APIKey, s.OAuth2
}

// SetSignIn sets how a collection, or a folder given as collection/folder, signs
// in. No typed secret is written.
func (s Store) SetSignIn(dir string, signIn SignIn) error {
	root, err := s.open()
	if err != nil {
		return err
	}
	defer root.Close()

	if _, err := dirInfo(root, dir, strings.Count(dir, "/")+1); err != nil {
		return err
	}
	return writeSignIn(root, dir, signIn)
}

// writeSignIn keeps the file of a directory only where it says something. A
// folder without one inherits from its collection, and a collection without one
// signs in with nothing.
func writeSignIn(root *os.Root, dir string, signIn SignIn) error {
	at := path.Join(dir, signInFile)
	isFolder := strings.Contains(dir, "/")
	unset := signIn.Auth == "" ||
		(isFolder && signIn.Auth == AuthInherit) ||
		(!isFolder && (signIn.Auth == AuthInherit || signIn.Auth == AuthNone))
	if unset {
		if err := root.Remove(at); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove the sign-in: %w", err)
		}
		return nil
	}
	return diskfile.WriteYAML(root, at, "sign-in", signInContent{version, signIn.withoutSecrets()})
}

// readSignIn returns what a directory sets, and false where it sets nothing.
func readSignIn(root *os.Root, dir string) (SignIn, bool, error) {
	at := path.Join(dir, signInFile)
	info, err := root.Stat(at)
	if errors.Is(err, fs.ErrNotExist) {
		return SignIn{}, false, nil
	}
	if err != nil {
		return SignIn{}, false, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFile {
		return SignIn{}, false, errors.New("not a sign-in file")
	}
	data, err := root.ReadFile(at)
	if err != nil {
		return SignIn{}, false, err
	}
	var f signInContent
	if err := diskfile.ReadYAML(data, version, &f); err != nil {
		return SignIn{}, false, err
	}
	return f.SignIn, true, nil
}
