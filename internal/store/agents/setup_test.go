package agents

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"wayfare/internal/store/secrets"
)

func setupIn(dir string) SetupStore {
	return SetupStore{File: filepath.Join(dir, "mcp.json"), Lock: secrets.Key{File: filepath.Join(dir, "secrets.key")}}
}

func TestKeepsTheSetupWithItsKeysEncrypted(t *testing.T) {
	s := setupIn(t.TempDir())
	first, err := s.Load()
	if err != nil || first.On || first.Port != DefaultPort || first.Servers == nil {
		t.Fatalf("at first: %+v, %v", first, err)
	}
	first.Enabled, first.On, first.Servers = true, true, []string{"https://a.test"}
	if err := errors.Join(first.AddKey("One"), first.AddKey("Two")); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(first); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.File)
	if err != nil || strings.Contains(string(data), first.Keys[0].Text) || strings.Contains(string(data), first.Keys[1].Text) {
		t.Errorf("the file holds a key as it is: %s, %v", data, err)
	}
	got, err := s.Load()
	if err != nil || !got.On || !slices.Equal(got.Keys, first.Keys) || len(got.Servers) != 1 {
		t.Errorf("got %+v, %v", got, err)
	}

	if err := os.Remove(s.Lock.File); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err != nil || len(got.Keys) != 0 || len(got.Servers) != 1 {
		t.Errorf("without the app's key: %+v, %v", got, err)
	}
}

func TestADisabledServerIsNeverOn(t *testing.T) {
	s := setupIn(t.TempDir())
	if err := os.WriteFile(s.File, []byte(`{"version":1,"on":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err != nil || got.On || got.Enabled {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestADamagedSetupIsReportedAndOff(t *testing.T) {
	s := setupIn(t.TempDir())
	if err := os.WriteFile(s.File, []byte(`{"version":1,"on":true,`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err == nil || got.On {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestEachKeyIsNewAndLong(t *testing.T) {
	a, b := newKey(), newKey()
	if a == b || len(a) < 50 {
		t.Errorf("got %q and %q", a, b)
	}
}

func TestReadsTheOneKeyOfVersion1(t *testing.T) {
	s := setupIn(t.TempDir())
	text, err := s.Lock.Encrypt("wf_old")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.File, fmt.Appendf(nil, `{"version":1,"enabled":true,"on":true,"port":2000,"key":%q}`, text), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || !got.On || got.Port != 2000 || !slices.Equal(got.Keys, []Key{{1, "Key 1", "wf_old"}}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := errors.Join(got.AddKey("Mine"), s.Save(got)); err != nil {
		t.Fatal(err)
	}
	if again, err := s.Load(); err != nil || !slices.Equal(again.Keys, got.Keys) {
		t.Errorf("written again: %+v, %v", again, err)
	}
}

func TestThereAreThreeKeysAtMost(t *testing.T) {
	var s Setup
	if err := errors.Join(s.AddKey("One"), s.AddKey("Two"), s.AddKey("Three")); err != nil {
		t.Fatal(err)
	}
	if err := s.AddKey("Four"); err == nil {
		t.Error("a fourth was made")
	}
	// The number that is free is given again; the others keep theirs.
	s.Keys = slices.Delete(s.Keys, 1, 2)
	if err := s.AddKey("Two"); err != nil || s.Keys[0].ID != 1 || s.Keys[1].ID != 3 || s.Keys[2].ID != 2 {
		t.Errorf("got %+v, %v", s.Keys, err)
	}
}

func TestAKeyNeedsANameOfItsOwn(t *testing.T) {
	var s Setup
	if err := s.AddKey("  My agent "); err != nil || s.Keys[0].Name != "My agent" {
		t.Fatalf("got %+v, %v", s.Keys, err)
	}
	for _, name := range []string{"", "  ", "my AGENT", strings.Repeat("é", MaxKeyName+1)} {
		if err := s.AddKey(name); err == nil {
			t.Errorf("%q was taken", name)
		}
	}
	if err := s.AddKey(strings.Repeat("é", MaxKeyName)); err != nil {
		t.Error(err)
	}
}
