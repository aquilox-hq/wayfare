package environments

import (
	"errors"
	"testing"

	"wayfare/internal/store/environment"
)

func TestDuplicateCopiesAnEnvironment(t *testing.T) {
	s := New(t.TempDir())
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
	s := New(t.TempDir())
	if _, err := s.Duplicate("gone"); !errors.Is(err, errGone) {
		t.Errorf("duplicate: %v", err)
	}
	if err := s.Change("gone", func(*environment.Environment) {}); !errors.Is(err, errGone) {
		t.Errorf("change: %v", err)
	}
}
