package extensions

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// userPath is the user's PATH as the registry holds it.
type userPath struct {
	text string
	kind uint32 // kind is registry.SZ or registry.EXPAND_SZ, or registry.NONE for no PATH.
}

func environment(t *testing.T) registry.Key {
	t.Helper()
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func readPath(t *testing.T) userPath {
	t.Helper()
	key := environment(t)
	defer key.Close()
	text, kind, err := key.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		return userPath{kind: registry.NONE}
	}
	if err != nil {
		t.Fatal(err)
	}
	return userPath{text, kind}
}

func writePath(t *testing.T, p userPath) {
	t.Helper()
	key := environment(t)
	defer key.Close()
	var err error
	switch p.kind {
	case registry.NONE:
		if err = key.DeleteValue("Path"); errors.Is(err, registry.ErrNotExist) {
			err = nil
		}
	case registry.SZ:
		err = key.SetStringValue("Path", p.text)
	default:
		err = key.SetExpandStringValue("Path", p.text)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// This changes the PATH of whoever runs it, and puts it back at the end, so it
// runs only where that is asked for: on GitHub's own computers.
func TestOnThisComputer(t *testing.T) {
	if !onThisComputer() {
		t.Skip("it would change the PATH of this computer's user")
	}
	before := readPath(t)
	t.Cleanup(func() { writePath(t, before) })

	const mine = `%USERPROFILE%\my tools;C:\Other\bin`
	for name, c := range map[string]struct{ start, end userPath }{
		"with names in it": {userPath{mine, registry.EXPAND_SZ}, userPath{mine, registry.EXPAND_SZ}},
		"plain text":       {userPath{`C:\Other\bin`, registry.SZ}, userPath{`C:\Other\bin`, registry.SZ}},
		"none yet":         {userPath{kind: registry.NONE}, userPath{"", registry.EXPAND_SZ}},
	} {
		t.Run(name, func(t *testing.T) {
			writePath(t, c.start)
			s := released(t)
			if got, err := s.Status(); err != nil || got.State != Absent {
				t.Fatalf("at first: got %+v, %v", got, err)
			}
			if now := readPath(t); now != c.start {
				t.Errorf("the PATH was changed without being asked: %+v", now)
			}
			if out, found := inNewTerminal(t); found {
				t.Errorf("found before it was installed: %s", out)
			}

			if got, err := s.Install(t.Context()); err != nil || got.State != Installed {
				t.Fatalf("installed: got %+v, %v", got, err)
			}
			if now := readPath(t); !strings.HasPrefix(now.text, c.start.text) || now.kind != c.end.kind {
				t.Errorf("the PATH is now %+v", now)
			}
			if out, found := inNewTerminal(t); !found || strings.TrimSpace(out) != "wayfare-cli "+s.release.Tag {
				t.Errorf("not found: %s", out)
			}

			if got, err := s.Remove(); err != nil || got.State != Absent {
				t.Fatalf("removed: got %+v, %v", got, err)
			}
			if now := readPath(t); now != c.end {
				t.Errorf("the PATH is %+v at the end, want %+v", now, c.end)
			}
			if out, found := inNewTerminal(t); found {
				t.Errorf("found after Remove: %s", out)
			}
		})
	}
}

// inNewTerminal runs the tool by its name with the PATH that a program started
// now would get: the computer's, then the user's.
func inNewTerminal(t *testing.T) (out string, found bool) {
	t.Helper()
	const script = `$ErrorActionPreference = 'Stop'
$env:Path = [Environment]::GetEnvironmentVariable('Path', 'Machine') + ';' + [Environment]::GetEnvironmentVariable('Path', 'User')
wayfare-cli --version`
	data, err := exec.CommandContext(t.Context(), "powershell", "-NoProfile", "-Command", script).CombinedOutput()
	return string(data), err == nil
}
