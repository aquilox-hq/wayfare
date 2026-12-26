package catalogue_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/core/catalogue"
	"wayfare/internal/core/themes"
)

// go test ./internal/core/catalogue -update writes the index of the catalogue.
var update = flag.Bool("update", false, "write extensions/index.json from the manifests")

// folder is the catalogue in the repository.
const folder = "../../../extensions"

// maxImage is the largest image of an extension's page, in bytes.
const maxImage = 1 << 20

// TestCatalogue checks every extension in the repository as the app would, and
// that the index says what they say.
func TestCatalogue(t *testing.T) {
	index := catalogue.Index{Version: catalogue.Format, Extensions: []catalogue.Entry{}}
	for _, kind := range []catalogue.Type{catalogue.TypeTheme, catalogue.TypeTool} {
		manifests, err := filepath.Glob(filepath.Join(folder, string(kind), "*", string(kind)+".json"))
		if err != nil {
			t.Fatal(err)
		}
		folders, err := os.ReadDir(filepath.Join(folder, string(kind)))
		if err != nil {
			t.Fatal(err)
		}
		if len(manifests) != len(folders) {
			t.Errorf("%s/ has %d entries, but %d with a %s.json", kind, len(folders), len(manifests), kind)
		}
		for _, path := range manifests {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			manifest, mode := read(t, kind, path, data)
			if id := filepath.Base(filepath.Dir(path)); manifest.ID != id {
				t.Errorf("%s: its id is %q, not the name of its folder", path, manifest.ID)
			}
			if manifest.Icon != "" && !manifest.HasOwnIcon() {
				t.Errorf("%s: its icon must be in its folder", path)
			} else if manifest.Icon != "" {
				checkPicture(t, filepath.Join(filepath.Dir(path), manifest.Icon), catalogue.MaxIcon)
			}
			for _, image := range manifest.Images {
				checkPicture(t, filepath.Join(filepath.Dir(path), image), maxImage)
			}
			index.Extensions = append(index.Extensions, catalogue.EntryOf(manifest, mode))
		}
	}

	want, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	path := filepath.Join(folder, "index.json")
	if *update {
		if err := os.WriteFile(path, want, 0o644); err != nil { //nolint:gosec // It is a file of the repository.
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("extensions/index.json is out of date; run: go test ./internal/core/catalogue -update")
	}
}

// read reads a manifest with the app's own checks, and is stricter in one thing: a
// colour that Wayfare does not know is a typing mistake here.
func read(t *testing.T, kind catalogue.Type, path string, data []byte) (catalogue.Manifest, string) {
	t.Helper()
	if kind == catalogue.TypeTheme {
		theme, err := themes.Read(data)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if len(theme.Unused) > 0 {
			t.Errorf("%s: these are not colours of Wayfare: %v", path, theme.Unused)
		}
		return theme.Manifest, string(theme.Mode)
	}
	var manifest catalogue.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if err := manifest.CheckFormat(kind); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if err := manifest.Check(); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return manifest, ""
}

func checkPicture(t *testing.T, path string, most int) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Error(err)
		return
	}
	if catalogue.IconExtension(data) != filepath.Ext(path) {
		t.Errorf("%s: it is not the kind of picture that its name says", path)
	}
	if len(data) > most {
		t.Errorf("%s: it is larger than %d KB", path, most>>10)
	}
}

// serve gives a client of a catalogue whose index has the given status and text.
func serve(t *testing.T, status int, text string) catalogue.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(text))
	}))
	t.Cleanup(server.Close)
	return catalogue.Client{Address: server.URL}
}

func TestEntriesLeaveOutWhatThisAppDoesNotKnow(t *testing.T) {
	entries, err := serve(t, 200, `{"version": 1, "extensions": [
		{"id": "good", "type": "theme", "name": "Good", "publisher": "A", "version": "1.0.0", "minAppVersion": "1.0.0", "mode": "dark"},
		{"id": "later", "type": "language", "name": "Later", "publisher": "A", "version": "1.0.0", "minAppVersion": "1.0.0"},
		{"id": "../x", "type": "theme", "name": "Path", "publisher": "A", "version": "1.0.0", "minAppVersion": "1.0.0"},
		{"id": "away", "type": "theme", "name": "Icon", "publisher": "A", "version": "1.0.0", "minAppVersion": "1.0.0", "icon": "https://example.com/i.png"}
	]}`).Entries(t.Context())
	if err != nil || len(entries) != 1 || entries[0].ID != "good" {
		t.Errorf("got %+v, %v", entries, err)
	}
}

func TestEntriesSayWhatWentWrong(t *testing.T) {
	down := httptest.NewServer(nil)
	down.Close()
	for says, client := range map[string]catalogue.Client{
		"could not reach":            {Address: down.URL},
		"not available right now":    serve(t, 404, ""),
		"cannot be read":             serve(t, 200, "<html>"),
		"another version of Wayfare": serve(t, 200, `{"version": 2}`),
		"larger than expected":       serve(t, 200, strings.Repeat(" ", 3<<20)),
	} {
		if _, err := client.Entries(t.Context()); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("got %v, want %q", err, says)
		}
	}
}
