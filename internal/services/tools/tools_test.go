package tools

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	release "wayfare/internal/core/tools"
	store "wayfare/internal/store/tools"
)

// service is one whose release holds a program with the given text.
func service(t *testing.T, tag, text string) *ToolService {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("this would change the user's PATH")
	}
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	files := tar.NewWriter(gz)
	if err := files.WriteHeader(&tar.Header{Name: program, Typeflag: tar.TypeReg, Size: int64(len(text))}); err != nil {
		t.Fatal(err)
	}
	_, _ = files.Write([]byte(text))
	_ = files.Close()
	_ = gz.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/"+tag+"/cli.tar.gz" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(archive.Bytes())
	}))
	t.Cleanup(server.Close)
	sum := sha256.Sum256(archive.Bytes())
	home := t.TempDir()
	return &ToolService{
		store:     store.Store{Note: filepath.Join(home, "tools.json"), Program: filepath.Join(home, ".local", "bin", program)},
		downloads: server.URL,
		home:      home,
		release: release.Release{Tag: tag, Files: map[string]release.File{
			runtime.GOOS + "/" + runtime.GOARCH: {Name: "cli.tar.gz", SHA256: hex.EncodeToString(sum[:]), Size: int64(archive.Len())},
		}},
	}
}

func state(t *testing.T, s *ToolService, want State, version string) {
	t.Helper()
	if got, err := s.Status(); err != nil || got.State != want || got.Version != version {
		t.Errorf("got %+v, %v, want %s %q", got, err, want, version)
	}
}

func TestInstallsUpdatesAndRemovesTheTool(t *testing.T) {
	s := service(t, "v1", "one")
	state(t, s, Absent, "")
	if got, err := s.Install(t.Context()); err != nil || got.State != Installed || got.Version != "v1" {
		t.Fatalf("got %+v, %v", got, err)
	}

	next := service(t, "v2", "two")
	next.store = s.store
	state(t, next, Outdated, "v1")
	if _, err := next.Install(t.Context()); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(s.store.Program); err != nil || string(data) != "two" {
		t.Errorf("the tool is %q, %v", data, err)
	}
	if got, err := next.Remove(); err != nil || got.State != Absent {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestAFailedInstallLeavesWhatWasThere(t *testing.T) {
	s := service(t, "v1", "one")
	if _, err := s.Install(t.Context()); err != nil {
		t.Fatal(err)
	}
	next := service(t, "v2", "two")
	next.store = s.store
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := next.Install(cancelled); err == nil {
		t.Error("a cancelled install gave no error")
	}
	for system, file := range next.release.Files {
		file.SHA256 = "0"
		next.release.Files[system] = file
	}
	if _, err := next.Install(t.Context()); err == nil {
		t.Error("a file with another fingerprint gave no error")
	}
	state(t, next, Outdated, "v1")
}

func TestSaysWhenThereIsNothingToInstall(t *testing.T) {
	s := service(t, "v1", "one")
	if err := os.MkdirAll(filepath.Dir(s.store.Program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.store.Program, []byte("mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	state(t, s, Foreign, "")
	if err := os.Remove(s.store.Program); err != nil {
		t.Fatal(err)
	}
	s.release = release.Release{}
	state(t, s, Unavailable, "")
	if _, err := s.Install(t.Context()); err == nil {
		t.Error("an app with no release installed something")
	}
}

func TestThePathLineIsForTheUsersShell(t *testing.T) {
	const line = `echo 'export PATH="$HOME/.local/bin:$PATH"' >> `
	for _, c := range []struct{ goos, shell, path, want string }{
		{"darwin", "/bin/zsh", "/usr/bin", line + "~/.zshrc"},
		{"darwin", "/bin/bash", "/usr/bin", line + "~/.bash_profile"},
		{"linux", "/usr/bin/bash", "/usr/bin", line + "~/.bashrc"},
		{"linux", "/usr/bin/fish", "/usr/bin", "fish_add_path ~/.local/bin"},
		{"linux", "/bin/other", "/usr/bin", ""},
		{"linux", "", "/usr/bin", ""},
		{"windows", "", "", ""},
	} {
		if got := pathLine(c.goos, c.shell, c.path, "/home/amy"); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
	if runtime.GOOS != "windows" {
		if got := pathLine("linux", "/bin/zsh", "/usr/bin:/home/amy/.local/bin", "/home/amy"); got != "" {
			t.Errorf("already on the PATH: got %q", got)
		}
	}
}
