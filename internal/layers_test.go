package internal

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// allowed says which groups of internal/ each group may import. core imports
// none of the others, so the logic can be read and tested on its own. formats
// may use store, as the requests and environments they read and write are
// defined there.
var allowed = map[string][]string{
	"core":     {},
	"formats":  {"core", "store"},
	"store":    {"core"},
	"cli":      {"core", "formats", "store"},
	"services": {"core", "formats", "store", "services"},
	"app":      {"core", "formats", "store", "services"},
}

func TestPackagesImportOnlyWhatTheirGroupMay(t *testing.T) {
	const prefix = "wayfare/internal/"
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		group := strings.Split(filepath.ToSlash(path), "/")[0]
		mayImport, grouped := allowed[group]
		if !grouped {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported := strings.Trim(spec.Path.Value, `"`)
			if !strings.HasPrefix(imported, prefix) {
				continue
			}
			target := strings.Split(strings.TrimPrefix(imported, prefix), "/")[0]
			if target == group || contains(mayImport, target) {
				continue
			}
			t.Errorf("%s imports %s: %s may not import %s", path, imported, group, target)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Only the services and the app may use Wails, so that the rest can be built
// into a command with no window.
func TestOnlyServicesAndTheAppImportWails(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		group := strings.Split(filepath.ToSlash(path), "/")[0]
		if group == "services" || group == "app" {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			if strings.HasPrefix(strings.Trim(spec.Path.Value, `"`), "github.com/wailsapp/") {
				t.Errorf("%s imports %s", path, spec.Path.Value)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func contains(list []string, item string) bool {
	for _, s := range list {
		if s == item {
			return true
		}
	}
	return false
}
