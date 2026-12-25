// Package tools is the service that installs and removes the parts of Wayfare
// that not everyone needs. The command line tool is the only one.
package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	release "wayfare/internal/core/tools"
	store "wayfare/internal/store/tools"
)

const (
	program = "wayfare-cli"
	// downloads is where each release has its files, under its tag.
	downloads = "https://github.com/aquilox-hq/wayfare/releases/download"
)

// State says what can be done with a tool.
type State string

// The states of a tool.
const (
	Absent    State = "absent"    // It can be installed.
	Installed State = "installed" // It is of the app's own version.
	Outdated  State = "outdated"  // It is of another version of the app, and can be updated.
	// Foreign is a file in the tool's place that the app did not install, and so
	// leaves alone.
	Foreign State = "foreign"
	// Unavailable means that this app was not built for a release, or the release
	// has no file for this system.
	Unavailable State = "unavailable"
)

// Status is how a tool is now.
type Status struct {
	State State `json:"state"`
	// Version is the one installed, or empty.
	Version string `json:"version"`
	// Latest is the app's own, which Install gets, or empty if there is none.
	Latest string `json:"latest"`
	// Size is that of the download, in bytes.
	Size int64 `json:"size"`
	// Path is where the tool is, or would be.
	Path string `json:"path"`
	// PathLine is what to run once in a terminal to use the tool by its name, or
	// empty if there is nothing to do, or the shell is not one that is known.
	PathLine string `json:"pathLine"`
}

// ToolService installs and removes the command line tool.
type ToolService struct {
	store     store.Store
	release   release.Release
	downloads string
	home      string
	mu        sync.Mutex // One change at a time, as each writes the same files.
}

// New makes the service. note is the file that says what was installed.
func New(note string) (*ToolService, error) {
	current, err := release.Current()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".local", "bin", program)
	if runtime.GOOS == "windows" {
		local, err := os.UserCacheDir() // %LocalAppData%
		if err != nil {
			return nil, err
		}
		path = filepath.Join(local, "Programs", program, program+".exe")
	}
	return &ToolService{store: store.Store{Note: note, Program: path}, release: current, downloads: downloads, home: home}, nil
}

// Status says whether the command line tool is installed. It asks nothing of
// the network.
func (s *ToolService) Status() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status()
}

func (s *ToolService) status() (Status, error) {
	file, available := s.release.For(runtime.GOOS, runtime.GOARCH)
	status := Status{Latest: s.release.Tag, Size: file.Size, Path: s.store.Program}
	version, err := s.store.Installed()
	if err != nil && !errors.Is(err, store.ErrForeign) {
		return Status{}, err
	}
	status.Version = version
	switch {
	case err != nil:
		status.State = Foreign
	case version == "" && !available:
		status.State = Unavailable
	case version == "":
		status.State = Absent
	case available && version != s.release.Tag:
		status.State = Outdated
	default:
		status.State = Installed
	}
	if version != "" {
		status.PathLine = pathLine(runtime.GOOS, os.Getenv("SHELL"), os.Getenv("PATH"), s.home)
	}
	return status, nil
}

// Install downloads the command line tool of the app's own version and puts it
// in its place, over an earlier one. Cancelling the call stops the download,
// and leaves what was there.
func (s *ToolService) Install(ctx context.Context) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, available := s.release.For(runtime.GOOS, runtime.GOARCH)
	if !available {
		return Status{}, errors.New("this version of Wayfare has no command line tool to download")
	}
	// Before the download, so that a file that is in the way does not cost one.
	if _, err := s.store.Installed(); err != nil {
		return Status{}, err
	}
	data, err := release.Download(ctx, s.downloads+"/"+s.release.Tag+"/"+file.Name, file)
	if err != nil {
		return Status{}, err
	}
	tool, err := release.Unpack(file.Name, data, filepath.Base(s.store.Program))
	if err != nil {
		return Status{}, err
	}
	if err := ctx.Err(); err != nil {
		return Status{}, err
	}
	if err := s.store.Install(s.release.Tag, tool); err != nil {
		return Status{}, err
	}
	return s.status()
}

// Remove deletes the command line tool, if the app installed it.
func (s *ToolService) Remove() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Remove(); err != nil {
		return Status{}, err
	}
	return s.status()
}

// pathLine is the command that puts ~/.local/bin on the PATH of the user's
// shell. Windows needs none, as the store does it. An app started from the
// desktop may not see the shell's own PATH, so the line can be offered when it
// is not needed; running it then does no harm.
func pathLine(goos, shell, path, home string) string {
	if goos == "windows" || slices.Contains(filepath.SplitList(path), filepath.Join(home, ".local", "bin")) {
		return ""
	}
	const export = `echo 'export PATH="$HOME/.local/bin:$PATH"' >> `
	switch shell[strings.LastIndex(shell, "/")+1:] {
	case "zsh":
		return export + "~/.zshrc"
	case "bash":
		// macOS opens each terminal as a login shell, which reads another file.
		if goos == "darwin" {
			return export + "~/.bash_profile"
		}
		return export + "~/.bashrc"
	case "fish":
		return "fish_add_path ~/.local/bin"
	}
	return ""
}
