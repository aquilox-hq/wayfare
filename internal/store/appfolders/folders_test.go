package appfolders

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFoldersStayUnderWayfare(t *testing.T) {
	config := t.TempDir()
	f := In(config)
	root := filepath.Join(config, "wayfare") + string(filepath.Separator)
	for _, path := range []string{f.Settings, f.Collections, f.Environments, f.History, f.Runs, f.Session, f.Extensions, f.Themes} {
		if !strings.HasPrefix(path, root) {
			t.Errorf("%s is not under %s", path, root)
		}
	}
}

func TestEnvironmentsAreNotInsideTheCollections(t *testing.T) {
	f := In(t.TempDir())
	if strings.HasPrefix(f.Environments, f.Collections) {
		t.Errorf("got %s inside %s", f.Environments, f.Collections)
	}
}
