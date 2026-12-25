//go:build !windows

package extensions

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	bundled "wayfare/internal/core/extensions"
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
			s := service(t, "v1")
			s.tool = bundled.Program{Version: "v1", Packed: pack(t, "#!/bin/sh\necho it runs\n")}
			s.store.Profile = profileOf(runtime.GOOS, shell, s.home)
			// so that a shell that has a file of the user's is tried, not a new one
			if err := os.MkdirAll(filepath.Dir(s.store.Profile.File), 0o755); err != nil {
				t.Fatal(err)
			}
			const mine = "# mine\n"
			if err := os.WriteFile(s.store.Profile.File, []byte(mine), 0o600); err != nil {
				t.Fatal(err)
			}

			s.Setup()
			if out, found := inNewTerminal(t, shell, s.home); found {
				t.Fatalf("found before it was asked for: %s", out)
			}
			if _, err := s.AddToPath(); err != nil {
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
