package agents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/store/secrets"
)

func setupIn(dir string) SetupStore {
	return SetupStore{File: filepath.Join(dir, "mcp.json"), Lock: secrets.Key{File: filepath.Join(dir, "secrets.key")}}
}

func TestKeepsTheSetupWithItsKeyEncrypted(t *testing.T) {
	s := setupIn(t.TempDir())
	first, err := s.Load()
	if err != nil || first.On || first.Port != DefaultPort || first.Servers == nil {
		t.Fatalf("at first: %+v, %v", first, err)
	}
	first.Enabled, first.On, first.Key, first.Servers = true, true, NewKey(), []string{"https://a.test"}
	if err := s.Save(first); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.File)
	if err != nil || strings.Contains(string(data), first.Key) {
		t.Errorf("the file holds the key as it is: %s, %v", data, err)
	}
	got, err := s.Load()
	if err != nil || !got.On || got.Key != first.Key || len(got.Servers) != 1 {
		t.Errorf("got %+v, %v", got, err)
	}

	if err := os.Remove(s.Lock.File); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load(); err != nil || got.Key != "" || len(got.Servers) != 1 {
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
	a, b := NewKey(), NewKey()
	if a == b || len(a) < 50 {
		t.Errorf("got %q and %q", a, b)
	}
}
