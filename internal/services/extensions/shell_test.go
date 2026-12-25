//go:build !windows

package extensions

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	store "wayfare/internal/store/extensions"
)

// Each shell is really started, in a home folder of the test's own, as only it
// can say whether it reads the file and understands the line. One that is not
// on this computer is skipped; .github/workflows/systems.yml has them all.
func TestANewTerminalFindsTheTool(t *testing.T) {
	for _, name := range []string{"bash", "zsh", "fish"} {
		t.Run(name, func(t *testing.T) {
			shell, err := exec.LookPath(name)
			if err != nil {
				t.Skip("it is not installed")
			}
			s := service(t, "v1", "#!/bin/sh\necho it runs\n")
			s.store.Profile = profileOf(runtime.GOOS, shell, s.home)
			// so that a shell that has a file of the user's is tried, not a new one
			if err := os.MkdirAll(filepath.Dir(s.store.Profile.File), 0o755); err != nil {
				t.Fatal(err)
			}
			const mine = "# mine\n"
			if err := os.WriteFile(s.store.Profile.File, []byte(mine), 0o600); err != nil {
				t.Fatal(err)
			}

			if out, found := inNewTerminal(t, shell, s.home); found {
				t.Fatalf("found before it was installed: %s", out)
			}
			if _, err := s.Install(t.Context()); err != nil {
				t.Fatal(err)
			}
			if out, found := inNewTerminal(t, shell, s.home); !found || !strings.Contains(out, "it runs") {
				t.Errorf("not found: %s", out)
			}
			if _, err := s.Remove(); err != nil {
				t.Fatal(err)
			}
			if out, found := inNewTerminal(t, shell, s.home); found {
				t.Errorf("found after Remove: %s", out)
			}
			if text, err := os.ReadFile(s.store.Profile.File); err != nil || string(text) != mine {
				t.Errorf("the shell's file is now %q, %v", text, err)
			}
		})
	}
}

// ~/.zshenv sets the folder, and prints something, as a user's may.
func TestFindsTheFolderOfZsh(t *testing.T) {
	shell, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("it is not installed")
	}
	t.Setenv("ZDOTDIR", "")
	if err := os.Unsetenv("ZDOTDIR"); err != nil {
		t.Fatal(err)
	}
	s := service(t, "v1", "#!/bin/sh\necho it runs\n")
	if got := userProfile(runtime.GOOS, shell, s.home); got.File != filepath.Join(s.home, ".zshrc") {
		t.Errorf("without ZDOTDIR: got %q", got.File)
	}
	if err := os.WriteFile(filepath.Join(s.home, ".zshenv"), []byte("echo hello\nZDOTDIR=\"$HOME/my zsh\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.findProfile = func() store.Profile { return userProfile(runtime.GOOS, shell, s.home) }
	want := filepath.Join(s.home, "my zsh", ".zshrc")
	if got, err := s.Status(); err != nil || s.store.Profile.File != want || got.PathFile != "~/my zsh/.zshrc" {
		t.Fatalf("got %+v, %v, and the file %q", got, err, s.store.Profile.File)
	}
	if _, err := s.Install(t.Context()); err != nil {
		t.Fatal(err)
	}
	if out, found := inNewTerminal(t, shell, s.home); !found || !strings.Contains(out, "it runs") {
		t.Errorf("not found: %s", out)
	}

	// The line for the user to run works too.
	if err := os.WriteFile(want, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.Status()
	if err != nil || got.PathLine == "" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if out, err := exec.CommandContext(t.Context(), "/bin/sh", "-c", got.PathLine).CombinedOutput(); err != nil {
		t.Fatalf("%s: %s, %v", got.PathLine, out, err)
	}
	if out, found := inNewTerminal(t, shell, s.home); !found {
		t.Errorf("not found after the line was run: %s", out)
	}
}

func TestFindsTheFolderOfFish(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if got := userProfile("linux", "/usr/bin/fish", "/home/amy"); got.File != filepath.Join(dir, "fish", "config.fish") {
		t.Errorf("got %q", got.File)
	}
}

// inNewTerminal runs the tool by its name in a shell started as a terminal
// starts it: interactive, and on macOS a login shell too.
func inNewTerminal(t *testing.T, shell, home string) (out string, found bool) {
	t.Helper()
	flags := "-ic"
	if runtime.GOOS == "darwin" {
		flags = "-lic"
	}
	cmd := exec.CommandContext(t.Context(), shell, flags, program)
	cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin", "TERM=dumb"}
	data, err := cmd.CombinedOutput()
	return string(data), err == nil
}
