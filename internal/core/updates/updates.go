// Package updates knows whether this copy of the app can replace itself with a
// new version, and the key that proves that a new version is Wayfare's own.
package updates

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
)

// PublicKey is what a new version's signature is checked with. The private key
// is not in the repository: .github/scripts/update.sh signs each release with it.
//
//go:embed update.key.pub
var PublicKey []byte

// Obstacle is why the app cannot replace itself, or empty if it can.
type Obstacle string

// The obstacles.
const (
	// NotRelease means that the app was not built for a release.
	NotRelease Obstacle = "notRelease"
	// Flatpak means that Flatpak updates the app.
	Flatpak Obstacle = "flatpak"
	// Deb and RPM mean that the app was installed as a system package, whose files
	// belong to the system.
	Deb Obstacle = "deb"
	RPM Obstacle = "rpm"
	// Translocated means that macOS runs a downloaded app from a hidden, read-only
	// copy, as it does until the app is moved in Finder.
	Translocated Obstacle = "translocated"
	// ReadOnly means that the user may not change the folder that the app is in.
	ReadOnly Obstacle = "readOnly"
)

const (
	// flatpakInfo is a file that Flatpak puts in the sandbox of every app.
	flatpakInfo = "/.flatpak-info"
	// packaged is where the .deb and the .rpm put the app (build/linux/nfpm).
	packaged = "/usr/local/bin/wayfare"
	// debList is what dpkg keeps about the app, if the .deb installed it.
	debList = "/var/lib/dpkg/info/wayfare.list"
)

// Find says what stops this copy of the app from replacing itself. release is
// whether it was built for one.
func Find(release bool) (Obstacle, error) {
	if !release {
		return NotRelease, nil
	}
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	appImage, mount := os.Getenv("APPIMAGE"), os.Getenv("APPDIR")
	// Both are also there when another AppImage started this app.
	if mount == "" || !strings.HasPrefix(program, filepath.Clean(mount)+"/") {
		appImage = ""
	}
	return find(program, appImage, exists), nil
}

// InFlatpak says whether the app runs as a Flatpak.
func InFlatpak() bool { return exists(flatpakInfo) }

// find is Find for a program, the AppImage that it runs from, if any, and what
// files there are.
func find(program, appImage string, exists func(string) bool) Obstacle {
	switch {
	case exists(flatpakInfo):
		return Flatpak
	case program == packaged && exists(debList):
		return Deb
	case program == packaged:
		return RPM
	case strings.Contains(program, "/AppTranslocation/"):
		return Translocated
	case !writable(filepath.Dir(replaced(program, appImage))):
		return ReadOnly
	}
	return ""
}

// replaced is the file or folder that an update replaces: the AppImage, the whole
// .app on macOS, or else the program.
func replaced(program, appImage string) string {
	if appImage != "" {
		return appImage
	}
	if before, _, bundled := strings.Cut(program, ".app/Contents/"); bundled {
		return before + ".app"
	}
	return program
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// writable tries it, as the permissions of a folder do not tell the whole of it
// on Windows. The updater makes a folder in the same place.
func writable(folder string) bool {
	made, err := os.MkdirTemp(folder, ".wayfare-update-*")
	if err != nil {
		return false
	}
	return os.Remove(made) == nil
}
