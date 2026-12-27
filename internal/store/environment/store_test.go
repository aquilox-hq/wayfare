package environment

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"wayfare/internal/store/secrets"
)

var encryptedText = regexp.MustCompile(`encrypted: (\S+)`)

func newStore(t *testing.T) Store {
	t.Helper()
	dir := t.TempDir()
	return Store{Dir: filepath.Join(dir, "environments"), Key: secrets.Key{File: filepath.Join(dir, "secrets.key")}}
}

func TestKeepsEnvironments(t *testing.T) {
	s := Store{Dir: filepath.Join(t.TempDir(), "environments")}
	staging, err := s.Create(" Staging ")
	if err != nil {
		t.Fatal(err)
	}
	local, err := s.Create("Local")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "local"} {
		if _, err := s.Create(name); err == nil {
			t.Errorf("%q was accepted", name)
		}
	}

	staging.Name = "Production"
	staging.Variables = []Variable{{Key: "host", Value: "a"}, {Key: " host ", Value: "b"}, {Key: "off", Value: "x", Off: true}, {Value: "nameless"}}
	if err := s.Save(staging); err != nil {
		t.Fatal(err)
	}

	got, err := s.Get(staging.ID) // the ID stays through a rename
	if err != nil {
		t.Fatal(err)
	}
	if values := got.Values(); got.Name != "Production" || len(values) != 1 || values["host"] != "b" {
		t.Errorf("got %q %v", got.Name, values)
	}
	info, err := os.Stat(filepath.Join(s.Dir, staging.ID+extension))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("others can read it: %v", mode)
	}

	if err := s.Delete(local.ID); err != nil {
		t.Fatal(err)
	}
	if gone, err := s.Get(local.ID); err != nil || len(gone.Variables) != 0 {
		t.Errorf("a deleted one gave %+v, %v", gone, err)
	}
	list, err := s.List()
	if err != nil || len(list.Environments) != 1 || len(list.Problems) != 0 {
		t.Errorf("listed %+v, %v", list, err)
	}
}

func TestStaysInItsFolder(t *testing.T) {
	dir := t.TempDir()
	s := Store{Dir: filepath.Join(dir, "environments")}
	if err := os.WriteFile(filepath.Join(dir, "outside.yaml"), []byte("version: 1\nname: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("../outside"); err == nil {
		t.Error("read outside the folder")
	}
	if err := s.Delete("../outside"); err == nil {
		t.Error("deleted outside the folder")
	}
}

func TestAddFindsAFreeName(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	for _, want := range []string{"Local", "Local 2"} {
		got, err := store.Add(Environment{Name: "Local", Variables: []Variable{{Key: "a", Value: "1"}}})
		if err != nil || got.Name != want {
			t.Fatalf("got %q, %v, want %q", got.Name, err, want)
		}
		if saved, err := store.Get(got.ID); err != nil || saved.Values()["a"] != "1" {
			t.Errorf("saved %+v, %v", saved, err)
		}
	}
	if got, err := store.Add(Environment{}); err != nil || got.Name != "Imported" {
		t.Errorf("got %q, %v", got.Name, err)
	}
}

// The file format is the user's: this is what an environment looks like on
// disk, and a change to it needs a new version and a migration.
func TestWritesTheFileFormat(t *testing.T) {
	s := newStore(t)
	e, err := s.Create("Staging")
	if err != nil {
		t.Fatal(err)
	}
	e.Variables = []Variable{{Key: "host", Value: "a"}, {Key: "token", Value: "x", Secret: true}, {Key: "off", Off: true}}
	e.Protected = true
	if err := s.Save(e); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(s.Dir, e.ID+extension))
	if err != nil {
		t.Fatal(err)
	}
	// Each save encrypts with a new nonce, so the text itself cannot be foretold.
	text := encryptedText.FindSubmatch(got)
	if text == nil {
		t.Fatalf("nothing is encrypted in\n%s", got)
	}
	if value, err := s.Key.Decrypt(string(text[1])); err != nil || value != "x" {
		t.Errorf("encrypted %q, %v", value, err)
	}
	got = encryptedText.ReplaceAll(got, []byte("encrypted: TEXT"))
	want := `version: 2
name: Staging
protected: true
variables:
  - key: host
    value: a
  - key: token
    secret: true
    encrypted: TEXT
  - key: "off"
    disabled: true
`
	if string(got) != want {
		t.Errorf("got\n%s", got)
	}
}

func TestAFileThatDoesNotSayIsNotProtected(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if err := os.WriteFile(filepath.Join(s.Dir, "old.yaml"), []byte("version: 1\nname: Old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get("old")
	if err != nil || got.Name != "Old" || got.Protected {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestSetChangesTheVariableInUse(t *testing.T) {
	e := Environment{Variables: []Variable{
		{Key: "token", Value: "old"},
		{Key: " token ", Value: "in use", Off: true},
	}}
	e.Set("token", "new")
	if e.Variables[0].Value != "old" || e.Variables[1].Value != "new" || e.Variables[1].Off {
		t.Errorf("got %+v", e.Variables)
	}
	if e.Values()["token"] != "new" {
		t.Errorf("values = %v", e.Values())
	}
	e.Set("page", "2")
	if len(e.Variables) != 3 || e.Variables[2] != (Variable{Key: "page", Value: "2"}) {
		t.Errorf("got %+v", e.Variables)
	}
}

func TestUnsetRemovesEveryVariableOfAName(t *testing.T) {
	e := Environment{Variables: []Variable{{Key: "token"}, {Key: "base"}, {Key: "token "}}}
	e.Unset("token")
	if len(e.Variables) != 1 || e.Variables[0].Key != "base" {
		t.Errorf("got %+v", e.Variables)
	}
}

func TestEncryptsWhatAnEarlierVersionLeftPlain(t *testing.T) {
	s := newStore(t)
	const plain = "version: 1\nname: Old\nvariables:\n  - key: host\n    value: a\n  - key: token\n    value: hidden\n    secret: true\n"
	const open = "version: 1\nname: Open\nvariables:\n  - key: host\n    value: a\n"
	if err := os.Mkdir(s.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(s.Dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for name, text := range map[string]string{"old.yaml": plain, "open.yaml": open, "broken.yaml": "version: ["} {
		if err := os.WriteFile(filepath.Join(s.Dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if failed, err := s.EncryptPlain(); err != nil || len(failed) != 0 {
		t.Fatalf("failed: %v, %v", failed, err)
	}
	once := read("old.yaml")
	if strings.Contains(once, "hidden") || !strings.Contains(once, "encrypted: ") || !strings.Contains(once, "version: 2") {
		t.Errorf("got\n%s", once)
	}
	if read("open.yaml") != open || read("broken.yaml") != "version: [" {
		t.Error("it wrote a file that has nothing to encrypt")
	}
	if got, err := s.Get("old"); err != nil || got.Values()["token"] != "hidden" || got.Values()["host"] != "a" {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := s.EncryptPlain(); err != nil || read("old.yaml") != once {
		t.Errorf("it wrote an encrypted file again: %v", err)
	}
}

func TestAFailedEncryptionLeavesTheFile(t *testing.T) {
	s := newStore(t)
	const plain = "version: 1\nname: Old\nvariables:\n  - key: token\n    value: hidden\n    secret: true\n"
	if err := os.Mkdir(s.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{filepath.Join(s.Dir, "old.yaml"): plain, s.Key.File: "damaged"} {
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	failed, err := s.EncryptPlain()
	if err != nil || len(failed) != 1 || !strings.HasPrefix(failed[0], "old.yaml: ") {
		t.Errorf("failed: %v, %v", failed, err)
	}
	if got, _ := os.ReadFile(filepath.Join(s.Dir, "old.yaml")); string(got) != plain {
		t.Errorf("got\n%s", got)
	}
}

func TestAValueThatCannotBeDecryptedIsKept(t *testing.T) {
	s := newStore(t)
	e, err := s.Add(Environment{Name: "Staging", Variables: []Variable{
		{Key: "token", Value: "first"}, {Key: "token", Value: "hidden", Secret: true}, {Key: "host", Value: "a"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	other := s
	other.Key.File = filepath.Join(t.TempDir(), "secrets.key")
	locked, err := other.Get(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	// The earlier "token" must not stand in for it.
	if values := locked.Values(); len(values) != 1 || values["host"] != "a" || strings.Join(locked.LockedNames(), ",") != "token" {
		t.Errorf("got %v, locked %v", values, locked.LockedNames())
	}

	// A save on the other computer loses nothing.
	locked.Name = "Renamed"
	if err := other.Save(locked); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get(e.ID); err != nil || got.Name != "Renamed" || got.Values()["token"] != "hidden" {
		t.Errorf("got %+v, %v", got, err)
	}

	// A value that is typed, or set by a script, replaces it.
	locked.Set("token", "new")
	if err := other.Save(locked); err != nil {
		t.Fatal(err)
	}
	if got, err := other.Get(e.ID); err != nil || got.Values()["token"] != "new" || got.LockedNames() != nil {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestSaveLeavesTheVariablesItWasGiven(t *testing.T) {
	s := newStore(t)
	e, err := s.Add(Environment{Name: "Staging", Variables: []Variable{{Key: "token", Value: "x", Secret: true}}})
	if err != nil || e.Variables[0].Value != "x" || e.Variables[0].Locked != "" {
		t.Errorf("got %+v, %v", e, err)
	}
}
