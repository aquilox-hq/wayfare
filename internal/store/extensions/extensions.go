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
}

// Store installs one program.
type Store struct {
	Note    string // Note is the file that says what was written.
	Program string // Program is the full path of the program.
	Profile Profile
	// OnPath says that the program's folder is on the user's PATH already, so
	// that Install adds no line to the Profile.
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

// Leftovers says whether the program is gone, deleted by the user or by a Remove
// that then failed, while what Install added to the PATH was not taken out.
// Remove does so. The user may have done it by hand, which is not looked for.
func (s Store) Leftovers() (bool, error) {
	n, err := s.read()
	if err != nil {
		return false, err
	}
	version, err := s.versionOf(n)
	if err != nil {
		return false, err
	}
	return version == "" && (n.OnPath || n.Profile.File != ""), nil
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

// Install writes a version of the program, over an earlier one that the app
// wrote. The first time, it also puts the program's folder on the user's PATH;
// an update does not, as the user may have taken it out since.
func (s Store) Install(version string, program []byte) error {
	n, err := s.read()
	if err != nil {
		return err
	}
	earlier, err := s.versionOf(n)
	if err != nil {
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
	if earlier == "" {
		err = s.setPath(&n)
	}
	return errors.Join(err, s.write(n))
}

// Backup is the path that Replace would give the file in the program's place: its
// own with .old after it, or .old-2 and so on if that is taken, so that no earlier
// backup is written over.
func (s Store) Backup() (string, error) {
	for n := 1; ; n++ {
		name := s.Program + ".old"
		if n > 1 {
			name += fmt.Sprintf("-%d", n)
		}
		if _, err := os.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			return name, nil
		} else if err != nil {
			return "", err
		}
	}
}

// Replace is Install for when a file that the app did not write is in the
// program's place. That file is the user's, so it is renamed to Backup, never
// deleted, and it gets its place back if the program could not be written.
func (s Store) Replace(version string, program []byte) error {
	if _, err := s.Installed(); !errors.Is(err, ErrForeign) {
		if err != nil {
			return err
		}
		return s.Install(version, program)
	}
	backup, err := s.Backup()
	if err != nil {
		return err
	}
	if err := os.Rename(s.Program, backup); err != nil {
		return fmt.Errorf("could not rename the file in its place: %w", err)
	}
	err = s.Install(version, program)
	// Install can also fail after it wrote the program, as it changes the PATH.
	if _, missing := os.Lstat(s.Program); err != nil && errors.Is(missing, fs.ErrNotExist) {
		return errors.Join(err, os.Rename(backup, s.Program))
	}
	return err
}

// DeleteForeign deletes a file in the program's place that the app did not write.
// It is the user's, so they must have been asked. The app's own program is left to
// Remove, which also undoes the rest of its install.
func (s Store) DeleteForeign() error {
	_, err := s.Installed()
	if err == nil {
		return errors.New("the file in its place is not another one any more; look at it again")
	}
	if !errors.Is(err, ErrForeign) {
		return err
	}
	// Remove takes a file, a link (not what it leads to) or an empty folder.
	if err := os.Remove(s.Program); err != nil {
		return fmt.Errorf("could not delete the file: %w", err)
	}
	return nil
}

// setPath puts the program's folder on the user's PATH, and notes what it
// changed.
func (s Store) setPath(n *note) error {
	changed, err := addToPath(filepath.Dir(s.Program))
	if err != nil {
		return err
	}
	n.OnPath = n.OnPath || changed
	if s.OnPath || s.Profile.File == "" {
		return nil
	}
	ours, err := s.Profile.add()
	if ours {
		n.Profile = s.Profile
	}
	return err
}

// Remove deletes the program that the app wrote, and undoes what Install did to
// the PATH. If the program is gone already, it does the rest.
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
	if n.Profile.File != "" {
		// ~/.local/bin is shared: while it holds other programs, they need the line.
		others, err := os.ReadDir(filepath.Dir(s.Program))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if len(others) == 0 {
			if err := n.Profile.remove(); err != nil {
				return err
			}
		}
	}
	if err := os.Remove(s.Note); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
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
