// Package files is how the services reach the user's files: the system's file
// pickers, and the reading and writing of the files chosen in them.
package files

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Kind is what a file picker offers: the name of a kind of file, and the
// extension its files end with. The zero value offers any file.
type Kind struct {
	Label     string
	Extension string // Extension includes its dot, as in ".json".
	// Also are other extensions that a file to open may end with.
	Also []string
}

// PostmanCollection is a collection in Postman's format (v2.1).
var PostmanCollection = Kind{Label: "Postman collection", Extension: ".json"}

// The kinds of file a collection is imported from or exported to.
var (
	WayfareCollection = Kind{Label: "Wayfare collection", Extension: ".json"}
	OpenAPIFile       = Kind{Label: "OpenAPI file", Extension: ".json", Also: []string{".yaml", ".yml"}}
	BrunoCollection   = Kind{Label: "Bruno collection", Extension: ".yml", Also: []string{".yaml"}}
	// PostmanEnvironment is an environment as Postman exports it, apart from
	// its collection.
	PostmanEnvironment = Kind{Label: "Postman environment", Extension: ".json"}
)

// ThemeFile is a theme, as the catalogue and other publishers give it.
var ThemeFile = Kind{Label: "Wayfare theme", Extension: ".json"}

// PickToOpen asks the user for a file of a kind to read. It returns "" if none
// was chosen.
func PickToOpen(title string, kind Kind) (string, error) {
	dialog := application.Get().Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(true)
	if kind.Extension != "" {
		// Wails reads several patterns from one, divided by semicolons.
		patterns := []string{"*" + kind.Extension}
		for _, extension := range kind.Also {
			patterns = append(patterns, "*"+extension)
		}
		dialog.AddFilter(kind.Label, strings.Join(patterns, ";"))
	}
	return dialog.PromptForSingleSelection()
}

// PickToSave asks the user where to write a file of a kind, and suggests a
// name. It returns "" if none was chosen.
func PickToSave(name string, kind Kind) (string, error) {
	return application.Get().Dialog.SaveFile().
		SetFilename(name).
		AddFilter(kind.Label, "*"+kind.Extension).
		CanCreateDirectories(true).
		PromptForSingleSelection()
}

// CopyExport writes what r gives to where the user chose to export it, as a
// stream, for a file too large to hold. perm is as for WriteExport. If r fails,
// the part written is removed.
func CopyExport(path string, r io.Reader, perm os.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("write the file: %w", err)
	}
	_, err = io.Copy(file, r)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write the file: %w", err)
	}
	return nil
}

// maxImport is the largest file that is imported, in bytes.
const maxImport = 50 << 20

// WriteExport writes a file to where the user chose to export it. perm is
// 0o600 for a file that holds keys, so that a new file can be read by the user
// alone.
func WriteExport(path string, data []byte, perm os.FileMode) error {
	if err := os.WriteFile(path, data, perm); err != nil {
		return fmt.Errorf("write the file: %w", err)
	}
	return nil
}

// ReadImport reads a file to be imported, unless it is too large.
func ReadImport(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open the file: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImport+1))
	if err != nil {
		return nil, fmt.Errorf("read the file: %w", err)
	}
	if err := CheckImportSize(len(data)); err != nil {
		return nil, err
	}
	return data, nil
}

// CheckImportSize refuses what is too large to import.
func CheckImportSize(size int) error {
	if size > maxImport {
		return errors.New("the file is larger than 50 MB")
	}
	return nil
}
