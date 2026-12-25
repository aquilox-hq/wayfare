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

// install also puts the program's folder on the PATH.
func install(t *testing.T, s Store) {
	t.Helper()
	if err := errors.Join(s.Install("v1", []byte("v1")), s.AddToPath()); err != nil {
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
	install(t, s)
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
	install(t, s)
	profileIs(t, s, "alias a=b\n\n"+profileMark+"\n"+pathLine+"\n")
}

func TestMakesTheShellsFile(t *testing.T) {
	s := newStore(t)
	s.Profile = Profile{File: filepath.Join(t.TempDir(), ".config", "fish", "config.fish"), Line: pathLine}
	install(t, s)
	if has, err := s.Profile.HasLine(); !has || err != nil {
		t.Errorf("HasLine gave %v, %v", has, err)
	}
}

func TestLeavesALineOfTheUsersOwn(t *testing.T) {
	const mine = "  " + pathLine + "\n"
	s := withProfile(t, mine)
	install(t, s)
	profileIs(t, s, mine)
	remove(t, s)
	profileIs(t, s, mine)
}

func TestInstallAloneLeavesTheShellsFile(t *testing.T) {
	s := withProfile(t, "mine\n")
	for _, version := range []string{"v1", "v2"} {
		if err := s.Install(version, []byte(version)); err != nil {
			t.Fatal(err)
		}
		profileIs(t, s, "mine\n")
	}
}

func TestSaysWhetherTheProgramIsFoundByName(t *testing.T) {
	s := withProfile(t, "")
	found := func(when string, want bool) {
		t.Helper()
		if got, err := s.FoundByName(); err != nil || got != want {
			t.Errorf("%s: got %v, %v", when, got, err)
		}
	}
	found("at first", false)
	install(t, s)
	found("with the line", true)
	remove(t, s)
	found("after Remove", false)
	s.OnPath = true
	found("on the PATH another way", true)
}

// A line that the user changed is theirs.
func TestLeavesALineThatTheUserChanged(t *testing.T) {
	s := withProfile(t, "")
	install(t, s)
	const changed = profileMark + "\nexport PATH=mine\n"
	if err := os.WriteFile(s.Profile.File, []byte(changed), 0o640); err != nil {
		t.Fatal(err)
	}
	remove(t, s)
	profileIs(t, s, changed)
}

// ~/.local/bin is shared, so the line stays while another program needs it, and
// a later install knows it as the app's.
func TestKeepsTheLineThatAnotherProgramNeeds(t *testing.T) {
	s := withProfile(t, "")
	install(t, s)
	other := filepath.Join(filepath.Dir(s.Program), "other")
	if err := os.WriteFile(other, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	remove(t, s)
	profileIs(t, s, s.Profile.block())

	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	if err := s.Install("v2", []byte("v2")); err != nil {
		t.Fatal(err)
	}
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
	install(t, linked)
	remove(t, linked)
	profileIs(t, s, "mine\n")
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link is now %v, %v", info, err)
	}
}

func TestSaysWhenTheShellsFileCannotBeChanged(t *testing.T) {
	s := newStore(t)
	s.Profile = Profile{File: t.TempDir(), Line: pathLine} // a folder
	if err := s.Install("v1", []byte("v1")); err != nil {
		t.Fatal(err)
	}
	err := s.AddToPath()
	if err == nil || !strings.Contains(err.Error(), "shell's file") {
		t.Errorf("got %v", err)
	}
	if err := s.Remove(); err != nil {
		t.Errorf("nothing was added, so there is nothing to take out: %v", err)
	}
}
