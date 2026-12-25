package extensions

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	bundled "wayfare/internal/core/extensions"
	store "wayfare/internal/store/extensions"
)

func toolOf(t *testing.T, version string) bundled.Program {
	t.Helper()
	return bundled.Program{Version: version, Packed: pack(t, "tool "+version)}
}

func pack(t *testing.T, text string) []byte {
	t.Helper()
	var packed bytes.Buffer
	w := gzip.NewWriter(&packed)
	_, _ = w.Write([]byte(text))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

// service is that of an app that was never run, with a tool in it.
func service(t *testing.T, version string) *ExtensionService {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the PATH is the user's own: see TestOnThisComputer")
	}
	home := t.TempDir()
	return &ExtensionService{
		store: store.Store{
			Note:    filepath.Join(home, "extensions.json"),
			Program: filepath.Join(home, ".local", "bin", program),
			Profile: profileOf("linux", "/bin/zsh", home),
		},
		tool: toolOf(t, version),
		home: home,
	}
}

func state(t *testing.T, s *ExtensionService, want State, version string) {
	t.Helper()
	if got, err := s.Status(); err != nil || got.State != want || got.Version != version || got.Problem != "" {
		t.Errorf("got %+v, %v, want %s %q", got, err, want, version)
	}
}

func TestSetsUpTheToolAndKeepsItInStep(t *testing.T) {
	s := service(t, "v1")
	state(t, s, Absent, "")
	s.Setup()
	state(t, s, Installed, "v1")
	if _, err := os.Stat(s.store.Profile.File); err == nil {
		t.Error("the shell's file was changed without being asked")
	}

	s.tool = toolOf(t, "v2") // The app is updated.
	state(t, s, Outdated, "v1")
	s.Setup()
	state(t, s, Installed, "v2")
	if data, err := os.ReadFile(s.store.Program); err != nil || string(data) != "tool v2" {
		t.Errorf("the tool is %q, %v", data, err)
	}
}

func TestARemovedToolStaysAwayUntilItIsInstalled(t *testing.T) {
	s := service(t, "v1")
	s.Setup()
	if got, err := s.Remove(); err != nil || got.State != Absent {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, version := range []string{"v1", "v2"} {
		s.tool = toolOf(t, version)
		s.Setup()
		state(t, s, Absent, "")
	}
	if got, err := s.Install(); err != nil || got.State != Installed || got.Version != "v2" {
		t.Errorf("got %+v, %v", got, err)
	}
	// deleted by hand, which is a removal too
	if err := os.Remove(s.store.Program); err != nil {
		t.Fatal(err)
	}
	s.Setup()
	state(t, s, Absent, "")
}

func TestSetupLeavesTheUsersOwnFile(t *testing.T) {
	s := service(t, "v1")
	if err := os.MkdirAll(filepath.Dir(s.store.Program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.store.Program, []byte("mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	s.Setup()
	state(t, s, Foreign, "")
	if data, err := os.ReadFile(s.store.Program); err != nil || string(data) != "mine" {
		t.Errorf("the file is %q, %v", data, err)
	}
}

func TestSaysWhySetupFailed(t *testing.T) {
	s := service(t, "v1")
	good := s.tool
	s.tool.Packed = []byte("broken")
	s.Setup()
	if got, err := s.Status(); err != nil || got.State != Absent || got.Problem == "" {
		t.Errorf("got %+v, %v", got, err)
	}
	s.tool = good
	if got, err := s.Install(); err != nil || got.State != Installed || got.Problem != "" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestAnAppWithNoToolInIt(t *testing.T) {
	s := service(t, "v1")
	s.tool = bundled.Program{}
	s.Setup()
	state(t, s, Unavailable, "")
	if _, err := s.Install(); err == nil {
		t.Error("it installed something")
	}
}

func TestAddsTheToolToThePathOnlyWhenAsked(t *testing.T) {
	s := service(t, "v1")
	s.Setup()
	got, err := s.Status()
	if err != nil || got.FoundByName || !got.CanAddToPath || got.PathFile != "~/.zshrc" || got.PathLine != `export PATH="$HOME/.local/bin:$PATH"` {
		t.Errorf("before: got %+v, %v", got, err)
	}
	if got, err := s.AddToPath(); err != nil || !got.FoundByName {
		t.Errorf("after: got %+v, %v", got, err)
	}
	if got, err := s.Remove(); err != nil || got.FoundByName {
		t.Errorf("removed: got %+v, %v", got, err)
	}
	s.store.Profile = store.Profile{}
	if got, err := s.Status(); err != nil || got.CanAddToPath {
		t.Errorf("a shell that is not known: got %+v, %v", got, err)
	}
	if _, err := s.AddToPath(); err == nil {
		t.Error("a shell that is not known was set up")
	}
}

func TestTheProfileIsOfTheUsersShell(t *testing.T) {
	home := t.TempDir()
	for _, c := range []struct{ goos, shell, want string }{
		{"darwin", "/bin/zsh", ".zshrc"},
		{"darwin", "/bin/bash", ".bash_profile"},
		{"linux", "/usr/bin/bash", ".bashrc"},
		{"linux", "/usr/bin/fish", filepath.Join(".config", "fish", "config.fish")},
		{"linux", "/bin/other", ""},
		{"linux", "", ""},
		{"windows", "/bin/bash", ""},
	} {
		want := ""
		if c.want != "" {
			want = filepath.Join(home, c.want)
		}
		if got := profileOf(c.goos, c.shell, home); got.File != want || (got.Line == "") != (want == "") {
			t.Errorf("%+v: got %+v", c, got)
		}
	}
	// a new .bash_profile would hide this one
	if err := os.WriteFile(filepath.Join(home, ".profile"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := profileOf("darwin", "/bin/bash", home); got.File != filepath.Join(home, ".profile") {
		t.Errorf("got %+v", got)
	}
}
