package updates

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"

	"wayfare/internal/core/updates"
)

// host is the app as the updater sees it. It passes the progress on, as the app's
// events do.
type host struct{ progress func(updater.Progress) }

func (h *host) Emit(_ string, data ...any) bool {
	if len(data) == 1 {
		if p, ok := data[0].(updater.Progress); ok {
			h.progress(p)
		}
	}
	return false
}
func (h *host) OnEvent(string, func(any)) func()                      { return func() {} }
func (h *host) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }
func (h *host) Quit()                                                 {}

// release is a server with one version to download, signed with a key.
type release struct {
	version string
	file    []byte
	signed  []byte // signed is what the signature is of; it is the file, but in a forged one.
	key     ed25519.PrivateKey
	hold    chan struct{} // hold keeps the end of the file back until it is closed, if it is set.
}

func (r *release) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == "/app.zip" {
		_, _ = w.Write(r.file[:len(r.file)/2])
		if r.hold != nil {
			_ = http.NewResponseController(w).Flush()
			select {
			case <-r.hold:
			case <-req.Context().Done():
				return
			}
		}
		_, _ = w.Write(r.file[len(r.file)/2:])
		return
	}
	sum := sha512.Sum512(r.signed)
	signature, _ := r.key.Sign(nil, sum[:], &ed25519.Options{Hash: crypto.SHA512})
	_ = json.NewEncoder(w).Encode(map[string]any{
		"schemaVersion": 1, "version": r.version,
		"artifacts": []map[string]any{{
			"url": "app.zip", "platform": runtime.GOOS, "arch": runtime.GOARCH, "size": len(r.file),
			"signatureAlgo": "ed25519ph", "signature": base64.StdEncoding.EncodeToString(signature),
		}},
	})
}

func zipped(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	f, err := w.Create("wayfare")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte("the new version"))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// started is a service of version 1.0.0 that looks at a release, and the states
// that it has pushed.
func started(t *testing.T, r *release, obstacle updates.Obstacle) (*UpdateService, func() []State) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	r.key = private
	r.file = zipped(t)
	if r.signed == nil {
		r.signed = r.file
	}
	server := httptest.NewServer(r)
	t.Cleanup(server.Close)

	var mu sync.Mutex
	var states []State
	s := &UpdateService{
		version:  "1.0.0",
		status:   Status{State: Idle},
		obstacle: func() (updates.Obstacle, error) { return obstacle, nil },
		emit: func(status Status) {
			mu.Lock()
			defer mu.Unlock()
			if len(states) == 0 || states[len(states)-1] != status.State {
				states = append(states, status.State)
			}
		},
	}
	if err := s.setUp(updater.New(&host{progress: s.progress}), server.URL+"/update.json", public); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.ServiceShutdown(); err != nil {
			t.Error(err)
		}
		if left := leftBeside(t); len(left) != 0 {
			t.Errorf("quitting left %v beside the app", left)
		}
	})
	return s, func() []State {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(states)
	}
}

// leftBeside lists what the updater left beside the app, which here is the test.
func leftBeside(t *testing.T) []string {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	left, err := filepath.Glob(filepath.Join(filepath.Dir(program), staged+"*"))
	if err != nil {
		t.Fatal(err)
	}
	return left
}

func TestDownloadsANewVersion(t *testing.T) {
	s, states := started(t, &release{version: "1.1.0"}, "")
	s.Check(t.Context())
	if got := s.Status(); got.State != Available || got.Version != "1.1.0" {
		t.Fatalf("after the check: %+v", got)
	}
	s.Download()
	if got := s.Status(); got.State != Ready || got.Percent != 100 {
		t.Fatalf("after the download: %+v", got)
	}
	if len(leftBeside(t)) != 1 {
		t.Error("the new version is not beside the app")
	}
	s.Check(t.Context()) // It leaves what was downloaded.
	if want := []State{Checking, Available, Downloading, Ready}; !slices.Equal(states(), want) {
		t.Errorf("pushed %v, want %v", states(), want)
	}
}

func TestSaysThatThisIsTheNewestVersion(t *testing.T) {
	for _, version := range []string{"1.0.0", "0.9.0", "1.0.0-beta.3"} {
		s, _ := started(t, &release{version: version}, "")
		s.Check(t.Context())
		if got := s.Status(); got.State != Latest || got.Version != "" {
			t.Errorf("%s: %+v", version, got)
		}
	}
}

func TestRefusesAVersionThatIsNotSigned(t *testing.T) {
	s, _ := started(t, &release{version: "1.1.0", signed: []byte("another file")}, "")
	s.Check(t.Context())
	s.Download()
	if got := s.Status(); got.State != DownloadFailed || !strings.Contains(got.Problem, "not signed by Wayfare") {
		t.Errorf("got %+v", got)
	}
	if left := leftBeside(t); len(left) != 0 {
		t.Errorf("it left %v", left)
	}
}

func TestCancelStopsTheDownload(t *testing.T) {
	r := &release{version: "1.1.0", hold: make(chan struct{})}
	s, _ := started(t, r, "")
	s.Check(t.Context())
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		s.Download()
	}()
	for s.Status().State != Downloading {
		runtime.Gosched()
	}
	s.Cancel()
	<-ended
	if got := s.Status(); got.State != Available || got.Problem != "" {
		t.Fatalf("after the cancel: %+v", got)
	}
	close(r.hold)
	s.Download()
	if got := s.Status(); got.State != Ready {
		t.Errorf("after another try: %+v", got)
	}
}

func TestOnlyACheckThatWasAskedForSaysThatItFailed(t *testing.T) {
	server := httptest.NewServer(nil)
	server.Close()
	s := &UpdateService{version: "1.0.0", status: Status{State: Idle}, emit: func(Status) {},
		obstacle: func() (updates.Obstacle, error) { return "", nil }}
	if err := s.setUp(updater.New(&host{progress: s.progress}), server.URL, nil); err != nil {
		t.Fatal(err)
	}
	s.check(t.Context(), false)
	if got := s.Status(); got.State != Idle {
		t.Errorf("by itself: %+v", got)
	}
	s.Check(t.Context())
	got := s.Status()
	if got.State != CheckFailed || !strings.HasPrefix(got.Problem, "could not reach GitHub") || strings.Contains(got.Problem, "http") {
		t.Errorf("asked for: %+v", got)
	}
}

func TestAnAppThatCannotReplaceItselfOnlyNamesTheVersion(t *testing.T) {
	s, _ := started(t, &release{version: "1.1.0"}, updates.Deb)
	s.Check(t.Context())
	s.Download()
	if got := s.Status(); got.State != Available || got.Version != "1.1.0" || got.Obstacle != updates.Deb {
		t.Errorf("got %+v", got)
	}
}

func TestABuildThatIsNotAReleaseNeverChecks(t *testing.T) {
	s, states := started(t, &release{version: "1.1.0"}, updates.NotRelease)
	s.Check(t.Context())
	s.Download()
	if got := s.Status(); got.State != Idle || got.Obstacle != updates.NotRelease || len(states()) != 0 {
		t.Errorf("got %+v, pushed %v", got, states())
	}
}
