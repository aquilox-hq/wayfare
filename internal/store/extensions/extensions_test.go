package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// newStore is one in folders that do not exist yet. Windows is left out, as
// Install would change the PATH of whoever runs the tests.
func newStore(t *testing.T) Store {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("this would change the user's PATH")
	}
	dir := t.TempDir()
	return Store{Note: filepath.Join(dir, "wayfare", "extensions.json"), Program: filepath.Join(dir, ".local", "bin", "wayfare-cli")}
}

func installed(t *testing.T, s Store, want string) {
	t.Helper()
	if got, err := s.Installed(); err != nil || got != want {
		t.Errorf("installed %q, %v, want %q", got, err, want)
	}
}

func TestInstallsUpdatesAndRemoves(t *testing.T) {
	s := newStore(t)
	installed(t, s, "")
	for _, version := range []string{"v1", "v2", "v2"} {
		if err := s.Install(version, []byte("program "+version)); err != nil {
			t.Fatal(err)
		}
		installed(t, s, version)
	}
	info, err := os.Stat(s.Program)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("got %v, %v", info, err)
	}
	entries, err := os.ReadDir(filepath.Dir(s.Program))
	if err != nil || len(entries) != 1 {
		t.Errorf("the folder holds %v, %v", entries, err)
	}

	if err := s.Remove(); err != nil {
		t.Fatal(err)
	}
	installed(t, s, "")
	for _, name := range []string{s.Program, s.Note} {
		if _, err := os.Stat(name); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is still there: %v", name, err)
		}
	}
	if err := s.Remove(); err != nil {
		t.Errorf("removing what is not there: %v", err)
	}
}

func TestLeavesAFileThatIsNotTheApps(t *testing.T) {
	s := newStore(t)
	mine := []byte("my own")
	check := func(what string) {
		t.Helper()
		if _, err := s.Installed(); !errors.Is(err, ErrForeign) {
			t.Errorf("%s: Installed gave %v", what, err)
		}
		if err := s.Install("v2", []byte("new")); !errors.Is(err, ErrForeign) {
			t.Errorf("%s: Install gave %v", what, err)
		}
		if err := s.Remove(); !errors.Is(err, ErrForeign) {
			t.Errorf("%s: Remove gave %v", what, err)
		}
		if data, err := os.ReadFile(s.Program); err != nil || string(data) != string(mine) {
			t.Errorf("%s: the file is now %q, %v", what, data, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(s.Program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Program, mine, 0o755); err != nil {
		t.Fatal(err)
	}
	check("before an install")

	if err := os.Remove(s.Program); err != nil {
		t.Fatal(err)
	}
	if err := s.Install("v1", []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Program, mine, 0o755); err != nil {
		t.Fatal(err)
	}
	check("written over the app's")

	other := filepath.Join(t.TempDir(), "other")
	if err := errors.Join(os.WriteFile(other, mine, 0o755), os.Remove(s.Program), os.Symlink(other, s.Program)); err != nil {
		t.Fatal(err)
	}
	check("a link")
}

// A crash between the note and the program leaves either file, and both are the
// app's.
func TestAnUpdateCutShortCanBeDoneAgain(t *testing.T) {
	s := newStore(t)
	if err := s.Install("v1", []byte("one")); err != nil {
		t.Fatal(err)
	}
	n, err := s.read()
	if err != nil {
		t.Fatal(err)
	}
	n.Programs = append(n.Programs, written{"v2", fingerprint([]byte("two"))})
	if err := s.write(n); err != nil {
		t.Fatal(err)
	}
	installed(t, s, "v1")
	if err := os.WriteFile(s.Program, []byte("two"), 0o755); err != nil {
		t.Fatal(err)
	}
	installed(t, s, "v2")
	if err := s.Install("v2", []byte("two")); err != nil {
		t.Fatal(err)
	}
	installed(t, s, "v2")
}

func TestRemovesTheNoteOfAProgramThatIsGone(t *testing.T) {
	s := newStore(t)
	if err := errors.Join(s.Install("v1", []byte("one")), os.Remove(s.Program)); err != nil {
		t.Fatal(err)
	}
	installed(t, s, "")
	if err := s.Remove(); err != nil {
		t.Fatal(err)
	}
}

func TestSaysWhenItsNoteCannotBeRead(t *testing.T) {
	s := newStore(t)
	for _, text := range []string{"{", `{"version": 2}`} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(s.Note), 0o700), os.WriteFile(s.Note, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Installed(); err == nil || !strings.Contains(err.Error(), "extensions.json") {
			t.Errorf("%s: got %v", text, err)
		}
	}
}

func TestThePathOfWindows(t *testing.T) {
	const mine = `C:\Users\amy\AppData\Local\Programs\wayfare-cli`
	for _, c := range []struct{ list, with string }{
		{``, mine},
		{`C:\a`, `C:\a;` + mine},
		{`%USERPROFILE%\bin;`, `%USERPROFILE%\bin;` + mine},
	} {
		got, added := withFolder(c.list, mine)
		if got != c.with || !added {
			t.Errorf("%q: got %q, %v", c.list, got, added)
		}
		if again, added := withFolder(got, mine); again != got || added {
			t.Errorf("%q: added twice: %q", c.list, again)
		}
		if left := withoutFolder(got, mine); left != strings.TrimSuffix(c.list, ";") {
			t.Errorf("%q: left %q", c.list, left)
		}
	}
	list := `C:\a;"` + strings.ToUpper(mine) + `\";C:\b`
	if _, added := withFolder(list, mine); added {
		t.Error("the same folder, written another way, was added")
	}
	if left := withoutFolder(list, mine); left != `C:\a;C:\b` {
		t.Errorf("left %q", left)
	}
}

// foreign puts a file of the user's in the program's place.
func foreign(t *testing.T, s Store, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(s.Program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Program, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Errorf("%s: got %q, %v, want %q", filepath.Base(path), got, err, want)
	}
}

func TestReplaceKeepsEachFileOfTheUsers(t *testing.T) {
	s := newStore(t)
	for i, backup := range []string{".old", ".old-2"} {
		text := "mine" + backup
		foreign(t, s, text)
		if name, err := s.Backup(); err != nil || name != s.Program+backup {
			t.Errorf("got %s, %v", name, err)
		}
		if err := s.Replace("v1", []byte("program")); err != nil {
			t.Fatal(err)
		}
		installed(t, s, "v1")
		holds(t, s.Program+backup, text)
		if i == 1 {
			holds(t, s.Program+".old", "mine.old")
		}
	}
	// With nothing of the user's in the way, it only installs.
	if err := s.Replace("v2", []byte("program 2")); err != nil {
		t.Fatal(err)
	}
	installed(t, s, "v2")
	if name, _ := s.Backup(); name != s.Program+".old-3" {
		t.Errorf("the app's own program was kept: next is %s", name)
	}
}

func TestReplaceGivesTheFileBackWhenItFails(t *testing.T) {
	s := newStore(t)
	foreign(t, s, "mine")
	// The note cannot be written, so the program is not either.
	if err := os.Mkdir(filepath.Dir(s.Note), 0o500); err != nil {
		t.Fatal(err)
	}
	if err := s.Replace("v1", []byte("program")); err == nil {
		t.Fatal("no error")
	}
	holds(t, s.Program, "mine")
	if _, err := os.Lstat(s.Program + ".old"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the backup is still there: %v", err)
	}
}

func TestDeletesOnlyAFileThatIsNotTheApps(t *testing.T) {
	s := newStore(t)
	if err := s.DeleteForeign(); err == nil {
		t.Error("no error with nothing there")
	}
	// Of a link, only the link goes.
	target := filepath.Join(t.TempDir(), "mine")
	if err := os.WriteFile(target, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(s.Program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, s.Program); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteForeign(); err != nil {
		t.Fatal(err)
	}
	holds(t, target, "mine")
	installed(t, s, "")

	if err := s.Install("v1", []byte("program")); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteForeign(); err == nil {
		t.Error("the app's own program was deleted")
	}
	installed(t, s, "v1")
}
