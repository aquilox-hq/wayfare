package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pathLine = `export PATH="$HOME/.local/bin:$PATH"`

// withProfile is a store whose shell's file holds text.
func withProfile(t *testing.T, text string) Store {
	t.Helper()
	s := newStore(t)
	s.Profile = Profile{File: filepath.Join(t.TempDir(), ".zshrc"), Line: pathLine}
	if err := os.WriteFile(s.Profile.File, []byte(text), 0o640); err != nil {
		t.Fatal(err)
	}
	return s
}

func profileIs(t *testing.T, s Store, want string) {
	t.Helper()
	if got, err := os.ReadFile(s.Profile.File); err != nil || string(got) != want {
		t.Errorf("the shell's file is %q, %v, want %q", got, err, want)
	}
}

func install(t *testing.T, s Store, version string) {
	t.Helper()
	if err := s.Install(version, []byte(version)); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, s Store) {
	t.Helper()
	if err := s.Remove(); err != nil {
		t.Fatal(err)
	}
}

func TestAddsTheLineToTheShellsFileAndTakesItOut(t *testing.T) {
	const mine = "alias a=b\n"
	s := withProfile(t, mine)
	install(t, s, "v1")
	profileIs(t, s, mine+"\n"+profileMark+"\n"+pathLine+"\n")
	if has, err := s.Profile.HasLine(); !has || err != nil {
		t.Errorf("HasLine gave %v, %v", has, err)
	}
	remove(t, s)
	profileIs(t, s, mine)
	if info, err := os.Stat(s.Profile.File); err != nil || info.Mode().Perm() != 0o640 {
		t.Errorf("got %v, %v", info, err)
	}
}

func TestAFileWithNoLastLineBreakKeepsItsLastLine(t *testing.T) {
	s := withProfile(t, "alias a=b")
	install(t, s, "v1")
	profileIs(t, s, "alias a=b\n\n"+profileMark+"\n"+pathLine+"\n")
}

func TestMakesTheShellsFile(t *testing.T) {
	s := newStore(t)
	s.Profile = Profile{File: filepath.Join(t.TempDir(), ".config", "fish", "config.fish"), Line: pathLine}
	install(t, s, "v1")
	if has, err := s.Profile.HasLine(); !has || err != nil {
		t.Errorf("HasLine gave %v, %v", has, err)
	}
}

func TestLeavesALineOfTheUsersOwn(t *testing.T) {
	const mine = "  " + pathLine + "\n"
	s := withProfile(t, mine)
	install(t, s, "v1")
	profileIs(t, s, mine)
	remove(t, s)
	profileIs(t, s, mine)
}

func TestAddsNothingWhenTheFolderIsOnThePath(t *testing.T) {
	s := withProfile(t, "")
	s.OnPath = true
	install(t, s, "v1")
	profileIs(t, s, "")
}

// A line that the user took out is not put back by an update.
func TestAnUpdateLeavesTheShellsFile(t *testing.T) {
	s := withProfile(t, "")
	install(t, s, "v1")
	if err := os.WriteFile(s.Profile.File, []byte("mine\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	install(t, s, "v2")
	profileIs(t, s, "mine\n")
	remove(t, s)
	profileIs(t, s, "mine\n")
}

// ~/.local/bin is shared, so the line stays while another program needs it, and
// a later install knows it as the app's.
func TestKeepsTheLineThatAnotherProgramNeeds(t *testing.T) {
	s := withProfile(t, "")
	install(t, s, "v1")
	other := filepath.Join(filepath.Dir(s.Program), "other")
	if err := os.WriteFile(other, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	remove(t, s)
	profileIs(t, s, s.Profile.block())

	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	install(t, s, "v1")
	profileIs(t, s, s.Profile.block())
	remove(t, s)
	profileIs(t, s, "")
}

func TestKeepsALinkToTheShellsFile(t *testing.T) {
	s := withProfile(t, "mine\n")
	link := filepath.Join(t.TempDir(), ".zshrc")
	if err := os.Symlink(s.Profile.File, link); err != nil {
		t.Fatal(err)
	}
	linked := s
	linked.Profile.File = link
	install(t, linked, "v1")
	remove(t, linked)
	profileIs(t, s, "mine\n")
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link is now %v, %v", info, err)
	}
}

func TestLeftoversCanBeRemoved(t *testing.T) {
	const mine = "alias a=b\n"
	s := withProfile(t, mine)
	leftovers := func(when string, want bool) {
		t.Helper()
		if got, err := s.Leftovers(); err != nil || got != want {
			t.Errorf("%s: got %v, %v, want %v", when, got, err, want)
		}
	}
	leftovers("before", false)
	install(t, s, "v1")
	leftovers("installed", false)

	// A folder in place of the shell's file cannot be read, so Remove fails after
	// it has deleted the program.
	aside := s.Profile.File + ".aside"
	if err := errors.Join(os.Rename(s.Profile.File, aside), os.Mkdir(s.Profile.File, 0o700)); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(); err == nil {
		t.Error("Remove gave no error")
	}
	leftovers("a failed Remove", true)
	if err := errors.Join(os.Remove(s.Profile.File), os.Rename(aside, s.Profile.File)); err != nil {
		t.Fatal(err)
	}
	remove(t, s)
	leftovers("removed", false)
	profileIs(t, s, mine)
}

func TestSaysWhenTheShellsFileCannotBeChanged(t *testing.T) {
	s := newStore(t)
	s.Profile = Profile{File: t.TempDir(), Line: pathLine} // a folder
	err := s.Install("v1", []byte("v1"))
	if err == nil || !strings.Contains(err.Error(), "shell's file") {
		t.Errorf("got %v", err)
	}
	installed(t, s, "v1")
	if err := s.Remove(); err != nil {
		t.Error(errors.Join(errors.New("nothing was added, so nothing is taken out"), err))
	}
}
