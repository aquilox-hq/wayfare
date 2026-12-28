package session

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTheTabsComeBack(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "wayfare", "session.json")}
	if got, err := s.Load(); err != nil || got.Tabs == nil || len(got.Tabs) != 0 {
		t.Fatalf("with no file: %+v, %v", got, err)
	}
	want := Session{Active: 1, Tabs: []Tab{{Path: "Shop/list.yaml"}, {Path: "Shop/Users/add.yaml"}}}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestAFileThatCannotBeReadIsSetAside(t *testing.T) {
	for _, content := range []string{"{", `{"version": 2, "tabs": []}`} {
		dir := t.TempDir()
		s := Store{Path: filepath.Join(dir, "session.json")}
		if err := os.WriteFile(s.Path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Load(); err == nil || !strings.Contains(err.Error(), "session-unreadable.json") {
			t.Errorf("%s: got %v", content, err)
		}
		if kept, err := os.ReadFile(filepath.Join(dir, "session-unreadable.json")); err != nil || string(kept) != content {
			t.Errorf("%s: kept %q, %v", content, kept, err)
		}
		if _, err := s.Load(); err != nil {
			t.Errorf("%s: the next start: %v", content, err)
		}
	}
}

func TestAFileSetAsideDoesNotReplaceAnEarlierOne(t *testing.T) {
	dir := t.TempDir()
	s := Store{Path: filepath.Join(dir, "session.json")}
	for _, content := range []string{"{first", "{second"} {
		if err := os.WriteFile(s.Path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Load(); err == nil {
			t.Fatalf("%s was read", content)
		}
	}
	for name, want := range map[string]string{"session-unreadable.json": "{first", "session-unreadable-2.json": "{second"} {
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(got) != want {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}
