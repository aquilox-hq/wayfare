package environments

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/store/environment"
)

func TestDuplicateCopiesAnEnvironment(t *testing.T) {
	s := New(t.TempDir(), filepath.Join(t.TempDir(), "secrets.key"))
	made, err := s.Create("Prod")
	if err != nil {
		t.Fatal(err)
	}
	made.Variables = []environment.Variable{{Key: "token", Value: "x", Secret: true}}
	made.Protected = true
	if err := s.Save(made); err != nil {
		t.Fatal(err)
	}
	copied, err := s.Duplicate(made.ID)
	if err != nil {
		t.Fatal(err)
	}
	if copied.ID == made.ID || copied.Name != "Prod copy" || len(copied.Variables) != 1 || !copied.Variables[0].Secret || !copied.Protected {
		t.Errorf("copied %+v", copied)
	}
}

func TestAnEnvironmentThatIsGoneIsRefused(t *testing.T) {
	s := New(t.TempDir(), filepath.Join(t.TempDir(), "secrets.key"))
	if _, err := s.Duplicate("gone"); !errors.Is(err, errGone) {
		t.Errorf("duplicate: %v", err)
	}
	if err := s.Change("gone", func(*environment.Environment) error { return nil }); !errors.Is(err, errGone) {
		t.Errorf("change: %v", err)
	}
}

func TestListEncryptsWhatAnEarlierVersionLeftPlain(t *testing.T) {
	dir := t.TempDir()
	s := New(dir, filepath.Join(t.TempDir(), "secrets.key"))
	file := filepath.Join(dir, "old.yaml")
	if err := os.WriteFile(file, []byte("version: 1\nname: Old\nvariables:\n  - key: token\n    value: hidden\n    secret: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	list, err := s.List()
	if err != nil || len(list.Plain) != 0 || len(list.Environments) != 1 || list.Environments[0].Values()["token"] != "hidden" {
		t.Errorf("listed %+v, %v", list, err)
	}
	if got, err := os.ReadFile(file); err != nil || strings.Contains(string(got), "hidden") {
		t.Errorf("got %s, %v", got, err)
	}
}
