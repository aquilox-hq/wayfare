package extensions

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// onThisComputer says that the tests may change the computer they run on, and
// that a release must be there for them: on GitHub's own computers.
func onThisComputer() bool { return os.Getenv("WAYFARE_TEST_THIS_COMPUTER") == "1" }

// released is the service as the app makes it, but for the server: that has the
// files that `.github/scripts/cli.sh package` left in dist/. The app must know
// them, by dist/release.json in place of internal/core/extensions/release.json.
func released(t *testing.T) *ExtensionService {
	t.Helper()
	s, err := New(filepath.Join(t.TempDir(), "extensions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s.release.Tag == "" {
		if onThisComputer() {
			t.Fatal("this app knows no release: see .github/workflows/systems.yml")
		}
		t.Skip("this app knows no release")
	}
	files := http.FileServer(http.Dir(filepath.Join("..", "..", "..", "dist")))
	server := httptest.NewServer(http.StripPrefix("/"+s.release.Tag, files))
	t.Cleanup(server.Close)
	s.downloads = server.URL
	return s
}

func TestInstallsTheFileOfARelease(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the PATH is the user's own: see TestOnThisComputer")
	}
	t.Setenv("HOME", t.TempDir())
	s := released(t)
	if got, err := s.Install(t.Context()); err != nil || got.State != Installed {
		t.Fatalf("got %+v, %v", got, err)
	}
	out, err := exec.CommandContext(t.Context(), s.store.Program, "--version").CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "wayfare-cli "+s.release.Tag {
		t.Errorf("it says %q, %v", out, err)
	}
}
