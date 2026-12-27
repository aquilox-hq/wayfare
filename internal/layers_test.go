package internal

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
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
	eachImport(t, func(path, group, imported string) {
		mayImport, grouped := allowed[group]
		if !grouped || !strings.HasPrefix(imported, prefix) {
			return
		}
		target, _, _ := strings.Cut(strings.TrimPrefix(imported, prefix), "/")
		if target != group && !slices.Contains(mayImport, target) {
			t.Errorf("%s imports %s: %s may not import %s", path, imported, group, target)
		}
	})
}

// Only the services and the app may use Wails, so that the rest can be built
// into a command with no window.
func TestOnlyServicesAndTheAppImportWails(t *testing.T) {
	eachImport(t, func(path, group, imported string) {
		if group != "services" && group != "app" && strings.HasPrefix(imported, "github.com/wailsapp/") {
			t.Errorf("%s imports %s", path, imported)
		}
	})
}

// eachImport calls check for every import of every Go file under internal/, with the
// file's path and its group, the first folder of that path.
func eachImport(t *testing.T, check func(path, group, imported string)) {
	t.Helper()
	files := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		group, _, _ := strings.Cut(filepath.ToSlash(path), "/")
		for _, spec := range file.Imports {
			check(path, group, strings.Trim(spec.Path.Value, `"`))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
