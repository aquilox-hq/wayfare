package extensions

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// profileMark is the comment over the line that the app adds, so that the user
// knows where it came from, and Remove takes out no line of the user's own.
const profileMark = "# Added by Wayfare, for wayfare-cli"

// Profile is the file that the user's shell reads as it starts, such as
// ~/.zshrc, and the line in it that puts the program's folder on the PATH. It
// is empty on Windows, and for a shell that is not known.
type Profile struct {
	File string `json:"file"`
	Line string `json:"line"`
}

// block is what the app adds: an empty line, the comment and the line.
func (p Profile) block() string {
	return "\n" + profileMark + "\n" + p.Line + "\n"
}

// HasLine says whether the line is in the file, whoever wrote it.
func (p Profile) HasLine() (bool, error) {
	if p.File == "" {
		return false, nil
	}
	text, err := p.read()
	return hasLine(text, p.Line), err
}

func hasLine(text, line string) bool {
	return slices.ContainsFunc(strings.Split(text, "\n"), func(l string) bool { return strings.TrimSpace(l) == line })
}

func (p Profile) read() (string, error) {
	data, err := os.ReadFile(p.File)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("could not read your shell's file: %w", err)
	}
	return string(data), nil
}

// add puts the line at the end of the file, and says whether the line there is
// the app's, to be taken out again. One that the user wrote is not.
func (p Profile) add() (ours bool, err error) {
	text, err := p.read()
	if err != nil {
		return false, err
	}
	if strings.Contains(text, p.block()) {
		return true, nil
	}
	if hasLine(text, p.Line) {
		return false, nil
	}
	added := p.block()
	if text != "" && !strings.HasSuffix(text, "\n") {
		added = "\n" + added
	}
	if err := os.MkdirAll(filepath.Dir(p.File), 0o755); err != nil {
		return false, fmt.Errorf("could not make the folder of your shell's file: %w", err)
	}
	// Written at the end, never whole, so that nothing the user has is at risk.
	file, err := os.OpenFile(p.File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, fmt.Errorf("could not change your shell's file: %w", err)
	}
	_, err = file.WriteString(added)
	if err = errors.Join(err, file.Close()); err != nil {
		return false, fmt.Errorf("could not change your shell's file: %w", err)
	}
	return true, nil
}

// remove takes out what add wrote. If the user has changed it since, it is
// theirs, and stays.
func (p Profile) remove() error {
	text, err := p.read()
	if err != nil {
		return err
	}
	left := strings.Replace(text, p.block(), "", 1)
	if left == text {
		return nil
	}
	// The file may be a link into a folder of dotfiles: the file it leads to is
	// changed, and the link stays.
	file, err := filepath.EvalSymlinks(p.File)
	if err != nil {
		return fmt.Errorf("could not find your shell's file: %w", err)
	}
	info, err := os.Stat(file)
	if err != nil {
		return fmt.Errorf("could not read your shell's file: %w", err)
	}
	if err := writeWhole(file, []byte(left), info.Mode().Perm()); err != nil {
		return fmt.Errorf("could not change your shell's file: %w", err)
	}
	return nil
}
