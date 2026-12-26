package updates

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestFindSaysWhatStopsAnUpdate(t *testing.T) {
	folder := t.TempDir()
	own := filepath.Join(folder, "wayfare")
	missing := filepath.Join(folder, "missing", "wayfare")
	for name, c := range map[string]struct {
		program, appImage string
		files             []string
		want              Obstacle
	}{
		"a folder of the user's":  {program: own, want: ""},
		"a folder out of reach":   {program: missing, want: ReadOnly},
		"a Flatpak":               {program: "/app/bin/wayfare", files: []string{flatpakInfo}, want: Flatpak},
		"a .deb":                  {program: packaged, files: []string{debList}, want: Deb},
		"an .rpm":                 {program: packaged, want: RPM},
		"an AppImage":             {program: "/tmp/.mount_x/usr/bin/wayfare", appImage: own, want: ""},
		"a Mac app not moved yet": {program: "/private/var/folders/x/AppTranslocation/3F2A/d/wayfare.app/Contents/MacOS/wayfare", want: Translocated},
	} {
		got := find(c.program, c.appImage, func(path string) bool { return slices.Contains(c.files, path) })
		if got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
	if left, _ := os.ReadDir(folder); len(left) != 0 {
		t.Errorf("trying the folder left %v in it", left)
	}
}

func TestFindSeesAFolderTheUserMayNotChange(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("the permissions of a folder stop nobody here")
	}
	folder := t.TempDir()
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
	if got := find(filepath.Join(folder, "wayfare"), "", func(string) bool { return false }); got != ReadOnly {
		t.Errorf("got %q", got)
	}
}

func TestReplacedIsTheWholeMacApp(t *testing.T) {
	if got := replaced("/Applications/wayfare.app/Contents/MacOS/wayfare", ""); got != "/Applications/wayfare.app" {
		t.Errorf("got %s", got)
	}
}

func TestFindGivesNoUpdatesToABuildThatIsNotARelease(t *testing.T) {
	if got, err := Find(false); got != NotRelease || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
}
