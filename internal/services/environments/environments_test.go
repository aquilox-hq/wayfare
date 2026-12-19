package environments

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/formats/envtransfer"
	"wayfare/internal/store/environment"
)

func TestExportsAndImportsAnEnvironment(t *testing.T) {
	s := New(t.TempDir())
	local, err := s.Create("Local")
	if err != nil {
		t.Fatal(err)
	}
	local.Variables = []environment.Variable{{Key: "token", Value: "abc"}}
	for _, format := range envtransfer.Formats {
		path := filepath.Join(t.TempDir(), "local"+format.Extension())
		if _, err := exportEnvironment(local, format, path); err != nil {
			t.Fatal(err)
		}
		done, err := s.importFrom(path, format)
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if got, err := s.get(done.ID); err != nil || got.Values()["token"] != "abc" {
			t.Errorf("%s: got %+v, %v", format, got, err)
		}
	}
}

func TestImportsAndExportsEnvironmentText(t *testing.T) {
	s := New(t.TempDir())
	done, err := s.ImportText(envtransfer.Bruno, "vars {\n  host: http://a.test\n}\n", "Dev")
	if err != nil || done.Name != "Dev" {
		t.Fatalf("got %+v, %v", done, err)
	}
	text, err := s.ExportText(done.ID, envtransfer.Wayfare)
	if err != nil || !strings.Contains(text, "http://a.test") {
		t.Errorf("got %q, %v", text, err)
	}
	// the wrong format is said, not guessed at
	if _, err := s.ImportText(envtransfer.Postman, text, ""); err == nil || !strings.Contains(err.Error(), "Postman") {
		t.Errorf("got %v", err)
	}
	if _, err := s.ImportText(envtransfer.Bruno, strings.Repeat("x", maxPasted+1), ""); err == nil {
		t.Error("too large text was taken")
	}
}

func TestDuplicateCopiesAnEnvironment(t *testing.T) {
	s := New(t.TempDir())
	made, err := s.Create("Prod")
	if err != nil {
		t.Fatal(err)
	}
	made.Variables = []environment.Variable{{Key: "token", Value: "x", Secret: true}}
	if err := s.Save(made); err != nil {
		t.Fatal(err)
	}
	copied, err := s.Duplicate(made.ID)
	if err != nil {
		t.Fatal(err)
	}
	if copied.ID == made.ID || copied.Name != "Prod copy" || len(copied.Variables) != 1 || !copied.Variables[0].Secret {
		t.Errorf("copied %+v", copied)
	}
}

func TestAnEnvironmentThatIsGoneIsRefused(t *testing.T) {
	s := New(t.TempDir())
	if _, err := s.Duplicate("gone"); !errors.Is(err, errGone) {
		t.Errorf("duplicate: %v", err)
	}
	if err := s.Change("gone", func(*environment.Environment) {}); !errors.Is(err, errGone) {
		t.Errorf("change: %v", err)
	}
	if _, err := s.ExportText("gone", envtransfer.Wayfare); !errors.Is(err, errGone) {
		t.Errorf("export: %v", err)
	}
}
