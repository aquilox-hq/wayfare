// Package extensions keeps a program that the app installs for the user, and a note
// of what it wrote, so that it never writes over or deletes a file of the
// user's own. It knows nothing about the app.
package extensions

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"wayfare/internal/store/diskfile"
)

// noteVersion is written in the note, so that a later format can be told apart.
const noteVersion = 1

// ErrForeign is returned for a file in the program's place that the app did not
// write.
var ErrForeign = errors.New("there is another file in its place, which Wayfare did not install")

// written is one content of the program that the app wrote.
type written struct {
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

type note struct {
	Version int `json:"version"`
	// Programs are what the app wrote, or was about to write. There are two only
	// if an update was cut short: the file may then be either.
	Programs []written `json:"programs"`
	// OnPath says that the app put the program's folder on the user's PATH, and
	// so takes it out again.
	OnPath bool `json:"onPath"`
	// Profile is the shell's file that the app added a line to, and the line. It
	// is empty if the app added none.
	Profile Profile `json:"profile"`
	// Removed says that the user removed the program, so that the app does not
	// bring it back by itself.
	Removed bool `json:"removed"`
}

// Store installs one program.
type Store struct {
	Note    string // Note is the file that says what was written.
	Program string // Program is the full path of the program.
	Profile Profile
	// OnPath says that the app sees the program's folder on the PATH already.
	OnPath bool
}

// Installed returns the version that is installed, or "" for none. It returns
// ErrForeign if the file there is not the app's.
func (s Store) Installed() (string, error) {
	n, err := s.read()
	if err != nil {
		return "", err
	}
	return s.versionOf(n)
}

func (s Store) versionOf(n note) (string, error) {
	info, err := os.Lstat(s.Program)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	// A link is not what the app writes, even one to the same content.
	if !info.Mode().IsRegular() {
		return "", ErrForeign
	}
	data, err := os.ReadFile(s.Program)
	if err != nil {
		return "", err
	}
	at := slices.IndexFunc(n.Programs, func(w written) bool { return w.SHA256 == fingerprint(data) })
	if at < 0 {
		return "", ErrForeign
	}
	return n.Programs[at].Version, nil
}

// New says that the app never installed the program here, and the user has not
// removed it. One whose file is gone is not new: the user deleted it.
func (s Store) New() (bool, error) {
	n, err := s.read()
	return err == nil && len(n.Programs) == 0 && !n.Removed, err
}

// Install writes a version of the program, over an earlier one that the app
// wrote.
func (s Store) Install(version string, program []byte) error {
	n, err := s.read()
	if err != nil {
		return err
	}
	if _, err := s.versionOf(n); err != nil {
		return err
	}
	// The note comes first, holding the old and the new, so that whichever file
	// a crash leaves is known to be the app's.
	added := written{version, fingerprint(program)}
	n.Programs = append(slices.DeleteFunc(n.Programs, func(w written) bool { return w == added }), added)
	if err := s.write(n); err != nil {
		return err
	}
	if err := replace(s.Program, program); err != nil {
		return err
	}
	n.Programs = []written{added}
	n.Removed = false
	return s.write(n)
}

// FoundByName says whether a terminal finds the program by its name: whether its
// folder is on the user's PATH.
func (s Store) FoundByName() (bool, error) {
	if s.OnPath {
		return true, nil
	}
	if s.Profile.File != "" {
		return s.Profile.HasLine()
	}
	return pathHolds(filepath.Dir(s.Program))
}

// AddToPath puts the program's folder on the user's PATH, and notes what it
// changed, so that Remove can undo it.
func (s Store) AddToPath() error {
	n, err := s.read()
	if err != nil {
		return err
	}
	if s.Profile.File == "" {
		changed, err := addToPath(filepath.Dir(s.Program))
		if err != nil {
			return err
		}
		n.OnPath = n.OnPath || changed
		return s.write(n)
	}
	ours, err := s.Profile.add()
	if err != nil {
		return err
	}
	if ours {
		n.Profile = s.Profile
	}
	return s.write(n)
}

// Remove deletes the program that the app wrote, and undoes what AddToPath did.
// If the program is gone already, it does the rest.
func (s Store) Remove() error {
	n, err := s.read()
	if err != nil {
		return err
	}
	if _, err := s.versionOf(n); err != nil {
		return err
	}
	if err := os.Remove(s.Program); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("could not delete the tool (if it is running, wait for it to end): %w", err)
	}
	if n.OnPath {
		if err := removeFromPath(filepath.Dir(s.Program)); err != nil {
			return err
		}
	}
	left := note{Version: noteVersion, Removed: true}
	if n.Profile.File != "" {
		// ~/.local/bin is shared: while it holds other programs, they need the line.
		others, err := os.ReadDir(filepath.Dir(s.Program))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if len(others) > 0 {
			left.Profile = n.Profile // Still the app's, for a later Remove.
		} else if err := n.Profile.remove(); err != nil {
			return err
		}
	}
	return s.write(left)
}

// replace writes the program in its place, making its folder if there is none.
func replace(name string, program []byte) error {
	// A folder such as ~/.local/bin is shared with other programs, so it is made
	// as they would make it.
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return fmt.Errorf("could not make the tool's folder: %w", err)
	}
	if err := writeWhole(name, program, 0o755); err != nil {
		return fmt.Errorf("could not write the tool (if it is running, wait for it to end): %w", err)
	}
	return nil
}

// writeWhole writes a file beside its place and renames it there, so that
// nobody can read or run half of it.
func writeWhole(name string, data []byte, mode fs.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(name), ".wayfare-tool-")
	if err != nil {
		return err
	}
	_, err = temp.Write(data)
	err = errors.Join(err, temp.Close())
	if err == nil {
		err = os.Chmod(temp.Name(), mode)
	}
	if err == nil {
		err = os.Rename(temp.Name(), name)
	}
	if err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	return nil
}

func fingerprint(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (s Store) read() (note, error) {
	data, err := os.ReadFile(s.Note)
	if errors.Is(err, fs.ErrNotExist) {
		return note{Version: noteVersion}, nil
	}
	if err != nil {
		return note{}, fmt.Errorf("read what was installed: %w", err)
	}
	var n note
	if err := json.Unmarshal(data, &n); err != nil {
		return note{}, fmt.Errorf("read %s: %w", s.Note, err)
	}
	if n.Version != noteVersion {
		return note{}, fmt.Errorf("%s was written by another version of Wayfare", s.Note)
	}
	return n, nil
}

func (s Store) write(n note) error {
	data, err := json.MarshalIndent(n, "", "  ")
	if err != nil {
		return err
	}
	root, err := diskfile.OpenFolder(filepath.Dir(s.Note))
	if err != nil {
		return fmt.Errorf("note what was installed: %w", err)
	}
	defer root.Close()
	if err := diskfile.Write(root, filepath.Base(s.Note), data); err != nil {
		return fmt.Errorf("note what was installed: %w", err)
	}
	return nil
}
