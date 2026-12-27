package diskfile

import (
	"os"
	"path/filepath"
	"testing"
)

type note struct {
	Version int    `yaml:"version"`
	Text    string `yaml:"text"`
	Lines   []int  `yaml:"lines"`
}

func TestWriteYAMLThenReadYAML(t *testing.T) {
	dir := t.TempDir()
	root, err := OpenFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := WriteYAML(root, "n.yaml", "note", note{Version: 1, Text: "hi", Lines: []int{1, 2}}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "n.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// lists are indented by two spaces
	if want := "version: 1\ntext: hi\nlines:\n  - 1\n  - 2\n"; string(data) != want {
		t.Errorf("got %q", data)
	}
	var got note
	if err := ReadYAML(data, 1, &got); err != nil || got.Text != "hi" || len(got.Lines) != 2 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestReadYAMLRefusesAnotherVersion(t *testing.T) {
	for _, data := range []string{"version: 2\ntext: hi\n", "text: hi\n"} {
		var got note
		err := ReadYAML([]byte(data), 1, &got)
		if err == nil || got.Text != "" {
			t.Errorf("%q was read: %+v", data, got)
		}
	}
	err := ReadYAML([]byte("version: 2\n"), 1, &note{})
	if want := "the file is in version 2, which this app cannot read"; err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
}

func TestReadYAMLRefusesWhatIsNotYAML(t *testing.T) {
	if err := ReadYAML([]byte("version: [1\n"), 1, &note{}); err == nil {
		t.Error("it was read")
	}
}

func TestWriteYAMLStaysInsideTheFolder(t *testing.T) {
	root, err := OpenFolder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := WriteYAML(root, "../outside.yaml", "note", note{Version: 1}); err == nil {
		t.Error("wrote outside the folder")
	}
}

func TestReadYAMLReadsTheOlderVersionsItIsGiven(t *testing.T) {
	var got note
	if err := ReadYAML([]byte("version: 1\ntext: hi\n"), 2, &got, 1); err != nil || got.Text != "hi" {
		t.Errorf("got %+v, %v", got, err)
	}
	if err := ReadYAML([]byte("version: 3\n"), 2, &got, 1); err == nil {
		t.Error("read a later version")
	}
}
