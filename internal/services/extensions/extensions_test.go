package extensions

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	release "wayfare/internal/core/extensions"
	store "wayfare/internal/store/extensions"
)

// service is one whose release holds a program with the given text.
func service(t *testing.T, tag, text string) *ExtensionService {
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
	return &ExtensionService{
		store:     store.Store{Note: filepath.Join(home, "extensions.json"), Program: filepath.Join(home, ".local", "bin", program)},
		downloads: server.URL,
		home:      home,
		release: release.Release{Tag: tag, Files: map[string]release.File{
			runtime.GOOS + "/" + runtime.GOARCH: {Name: "cli.tar.gz", SHA256: hex.EncodeToString(sum[:]), Size: int64(archive.Len())},
		}},
	}
}

func state(t *testing.T, s *ExtensionService, want State, version string) {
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
	if got, err := next.Install(cancelled); err != nil || got != (Status{}) {
		t.Errorf("a cancelled install gave %+v, %v", got, err)
	}
	state(t, next, Outdated, "v1")
	for system, file := range next.release.Files {
		file.SHA256 = "0"
		next.release.Files[system] = file
	}
	if _, err := next.Install(t.Context()); err == nil {
		t.Error("a file with another fingerprint gave no error")
	}
	state(t, next, Outdated, "v1")
}

func TestADownloadHoldsUpNothingElse(t *testing.T) {
	s := service(t, "v1", "one")
	asked := make(chan struct{})
	silent := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(asked)
		<-r.Context().Done()
	}))
	defer silent.Close()
	server := s.downloads
	s.downloads = silent.URL
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ended := make(chan error)
	go func() {
		_, err := s.Install(ctx)
		ended <- err
	}()
	<-asked

	state(t, s, Absent, "")
	if _, err := s.Install(t.Context()); !errors.Is(err, errInstalling) {
		t.Errorf("a second install gave %v", err)
	}
	if _, err := s.Remove(); !errors.Is(err, errInstalling) {
		t.Errorf("a removal gave %v", err)
	}
	cancel()
	if err := <-ended; err != nil {
		t.Errorf("the cancelled install gave %v", err)
	}
	s.downloads = server
	if _, err := s.Install(t.Context()); err != nil {
		t.Errorf("an install after it gave %v", err)
	}
}

func TestSaysWhatADeletedToolLeft(t *testing.T) {
	s := service(t, "v1", "one")
	s.store.Profile = profileOf("linux", "/bin/zsh", s.home)
	if _, err := s.Install(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(s.store.Program); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Status(); err != nil || got.State != Absent || !got.Leftovers {
		t.Errorf("got %+v, %v", got, err)
	}
	if got, err := s.Remove(); err != nil || got.State != Absent || got.Leftovers {
		t.Errorf("after Remove: got %+v, %v", got, err)
	}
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

func TestInstallsNothingFromASandbox(t *testing.T) {
	s := service(t, "v1", "one")
	s.sandboxed = true
	state(t, s, Sandboxed, "")
	if _, err := s.Install(t.Context()); err == nil {
		t.Error("an app in a sandbox installed something")
	}
	if _, err := os.Stat(s.store.Program); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the tool's file: %v", err)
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

func TestSaysHowTheToolGetsOnThePath(t *testing.T) {
	s := service(t, "v1", "one")
	s.store.Profile = profileOf("linux", "/bin/zsh", s.home)
	says := func(when, file, line string) {
		t.Helper()
		if got, err := s.Status(); err != nil || got.PathFile != file || got.PathLine != line {
			t.Errorf("%s: got %+v, %v", when, got, err)
		}
	}
	says("before", "~/.zshrc", "")
	if _, err := s.Install(t.Context()); err != nil {
		t.Fatal(err)
	}
	says("installed", "~/.zshrc", "")
	if err := os.Remove(s.store.Profile.File); err != nil {
		t.Fatal(err)
	}
	says("the line taken out", "", `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc`)
	s.store.OnPath = true
	says("on the PATH another way", "", "")
	if _, err := s.Remove(); err != nil {
		t.Fatal(err)
	}
	says("nothing to add", "", "")
}

func TestReplacesAFileOnlyWhenAsked(t *testing.T) {
	s := service(t, "v1", "one")
	if err := os.MkdirAll(filepath.Dir(s.store.Program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.store.Program, []byte("mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Status(); err != nil || got.State != Foreign || got.Backup != program+".old" {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := s.Install(t.Context()); !errors.Is(err, store.ErrForeign) {
		t.Errorf("Install: got %v", err)
	}

	// A download that fails leaves the user's file in its place.
	good := s.downloads
	s.downloads += "/gone"
	if _, err := s.Replace(t.Context()); err == nil {
		t.Error("no error from a download that is gone")
	}
	state(t, s, Foreign, "")

	s.downloads = good
	if got, err := s.Replace(t.Context()); err != nil || got.State != Installed || got.Backup != "" {
		t.Errorf("Replace: got %+v, %v", got, err)
	}
	if data, err := os.ReadFile(s.store.Program + ".old"); err != nil || string(data) != "mine" {
		t.Errorf("the user's file: got %q, %v", data, err)
	}
}

func TestOffersNoReplaceWithoutATool(t *testing.T) {
	s := service(t, "v1", "one")
	s.release = release.Release{}
	if err := os.MkdirAll(filepath.Dir(s.store.Program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.store.Program, []byte("mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Status(); err != nil || got.State != Foreign || got.Backup != "" {
		t.Errorf("got %+v, %v", got, err)
	}
}
