// Package extensions is the service that lists the extensions of the catalogue, and
// installs and removes the command line tool. Themes have a service of their own.
package extensions

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"wayfare/internal/core/catalogue"
	release "wayfare/internal/core/extensions"
	"wayfare/internal/core/updates"
	store "wayfare/internal/store/extensions"
)

const (
	program = "wayfare-cli"
	// downloads is where each release has its files, under its tag.
	downloads = "https://github.com/aquilox-hq/wayfare/releases/download"
)

var errInstalling = errors.New("the command line tool is being installed; wait for it to end")

// State says what can be done with a tool.
type State string

// The states of a tool.
const (
	Absent    State = "absent"    // It can be installed.
	Installed State = "installed" // It is of the app's own version.
	Outdated  State = "outdated"  // It is of another version of the app, and can be updated.
	// Foreign is a file in the tool's place that the app did not install, and so
	// leaves alone, unless the user asks to replace or delete it.
	Foreign State = "foreign"
	// Unavailable means that this app was not built for a release, or the release
	// has no file for this system.
	Unavailable State = "unavailable"
	// Sandboxed means that the app runs as a Flatpak. The user's own folders are
	// out of its reach, so the user has to install the tool by hand.
	Sandboxed State = "sandboxed"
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
	// It is empty in a sandbox.
	Path string `json:"path"`
	// PathFile is the shell's file that puts the tool's folder on the PATH, such as
	// ~/.zshrc. Before an install, it is the one that Install will add a line to.
	// It is empty if no file is changed.
	PathFile string `json:"pathFile"`
	// PathLine is what to run once in a terminal to use the tool by its name, when
	// it is installed and its folder is not on the PATH. It is empty if there is
	// nothing to do, or the shell is not one that is known.
	PathLine string `json:"pathLine"`
	// Leftovers says that the tool is gone, but that what the app added to the
	// PATH was not taken out. Remove does so.
	Leftovers bool `json:"leftovers"`
	// Backup is the name that Replace would give the file in the tool's place, when
	// the state is Foreign. It is empty if there is no tool to put there.
	Backup string `json:"backup"`
}

// ExtensionService lists the catalogue, and installs and removes the command line
// tool.
type ExtensionService struct {
	// findProfile finds the store's Profile the first time that the status is
	// asked, not as the app starts, as it may have to ask the user's shell.
	findProfile func() store.Profile

	store     store.Store
	release   release.Release
	catalogue catalogue.Client
	downloads string
	home      string
	sandboxed bool       // It says that the app runs as a Flatpak.
	mu        sync.Mutex // It guards the files and installing, and is not held during a download.
	// installing is set from the start of an Install to its end, so that nothing
	// else changes the tool meanwhile.
	installing bool
}

// New makes the service. note is the file that says what was installed.
func New(note string) (*ExtensionService, error) {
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
	return &ExtensionService{
		sandboxed: updates.InFlatpak(),
		store: store.Store{
			Note:    note,
			Program: path,
			// An app started from the desktop may not see the shell's own PATH, so this
			// can be false when it is there. A second line then does no harm.
			OnPath: slices.Contains(filepath.SplitList(os.Getenv("PATH")), filepath.Dir(path)),
		},
		release: current, catalogue: catalogue.Client{Address: catalogue.Address()}, downloads: downloads, home: home,
		findProfile: func() store.Profile { return userProfile(runtime.GOOS, os.Getenv("SHELL"), home) },
	}, nil
}

// Status says whether the command line tool is installed. It asks nothing of
// the network.
func (s *ExtensionService) Status() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status()
}

func (s *ExtensionService) status() (Status, error) {
	if s.sandboxed {
		return Status{State: Sandboxed}, nil
	}
	if s.findProfile != nil {
		s.store.Profile = s.findProfile()
		s.findProfile = nil
	}
	file, available := s.release.For(runtime.GOOS, runtime.GOARCH)
	status := Status{Latest: s.release.Tag, Size: file.Size, Path: s.store.Program}
	version, err := s.store.Installed()
	if err != nil && !errors.Is(err, store.ErrForeign) {
		return Status{}, err
	}
	status.Version = version
	if version == "" && err == nil {
		if status.Leftovers, err = s.store.Leftovers(); err != nil {
			return Status{}, err
		}
	}
	switch {
	case err != nil:
		status.State = Foreign
		if available {
			backup, err := s.store.Backup()
			if err != nil {
				return Status{}, err
			}
			status.Backup = filepath.Base(backup)
		}
	case version == "" && !available:
		status.State = Unavailable
	case version == "":
		status.State = Absent
	case available && version != s.release.Tag:
		status.State = Outdated
	default:
		status.State = Installed
	}
	s.addPath(&status)
	return status, nil
}

// addPath says how the tool's folder gets on the PATH of the user's shell.
func (s *ExtensionService) addPath(status *Status) {
	profile := s.store.Profile
	nothingToInstall := status.State == Unavailable || (status.State == Foreign && status.Backup == "")
	if profile.File == "" || nothingToInstall {
		return
	}
	// A file that cannot be read is as one without the line: the user is given
	// the line to run, and Install says what is wrong with the file.
	has, err := profile.HasLine()
	has = has && err == nil
	file := s.shown(profile.File)
	switch {
	case status.State == Absent, status.State == Foreign:
		if !has && !s.store.OnPath {
			status.PathFile = file
		}
	case has:
		status.PathFile = file
	case !s.store.OnPath:
		status.PathLine = "echo '" + profile.Line + "' >> " + s.typed(profile.File)
	}
}

// Install downloads the command line tool of the app's own version and puts it
// in its place, over an earlier one. Cancelling the call stops the download,
// and leaves what was there; it then returns nothing, and no error, as the
// frontend has stopped listening and an error would be logged as a failure.
func (s *ExtensionService) Install(ctx context.Context) (Status, error) {
	return s.install(ctx, false)
}

// Replace is Install for when the state is Foreign: the file in the tool's place is
// renamed to the status's Backup, once the tool is downloaded and checked. The user
// must have been asked.
func (s *ExtensionService) Replace(ctx context.Context) (Status, error) {
	return s.install(ctx, true)
}

func (s *ExtensionService) install(ctx context.Context, replace bool) (Status, error) {
	if s.sandboxed {
		return Status{}, errors.New("a Flatpak cannot install the command line tool")
	}
	file, available := s.release.For(runtime.GOOS, runtime.GOARCH)
	if !available {
		return Status{}, errors.New("this version of Wayfare has no command line tool to download")
	}
	if err := s.begin(replace); err != nil {
		return Status{}, err
	}
	defer s.end()
	data, err := release.Download(ctx, s.downloads+"/"+s.release.Tag+"/"+file.Name, file)
	if ctx.Err() != nil {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, err
	}
	tool, err := release.Unpack(file.Name, data, filepath.Base(s.store.Program))
	if err != nil {
		return Status{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	write := s.store.Install
	if replace {
		write = s.store.Replace
	}
	if err := write(s.release.Tag, tool); err != nil {
		return Status{}, err
	}
	return s.status()
}

// begin marks the start of an Install. It looks for a file that is in the way
// first, so that it does not cost a download, unless that file is to be replaced.
func (s *ExtensionService) begin(replace bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.installing {
		return errInstalling
	}
	if _, err := s.store.Installed(); err != nil && (!replace || !errors.Is(err, store.ErrForeign)) {
		return err
	}
	s.installing = true
	return nil
}

func (s *ExtensionService) end() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.installing = false
}

// DeleteForeign deletes the file in the tool's place for good, when the state is
// Foreign. The user must have been asked.
func (s *ExtensionService) DeleteForeign() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.installing {
		return Status{}, errInstalling
	}
	if err := s.store.DeleteForeign(); err != nil {
		return Status{}, err
	}
	return s.status()
}

// Remove deletes the command line tool, if the app installed it, and what an
// earlier one left on the PATH.
func (s *ExtensionService) Remove() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.installing {
		return Status{}, errInstalling
	}
	if err := s.store.Remove(); err != nil {
		return Status{}, err
	}
	return s.status()
}

// profileOf is the file that the user's shell reads as it starts, and the line
// that puts ~/.local/bin on its PATH. Windows needs none, as the store changes
// the PATH itself, and for a shell that is not known it is empty.
func profileOf(goos, shell, home string) store.Profile {
	if goos == "windows" {
		return store.Profile{}
	}
	const export = `export PATH="$HOME/.local/bin:$PATH"`
	switch shell[strings.LastIndex(shell, "/")+1:] {
	case "zsh":
		return store.Profile{File: filepath.Join(home, ".zshrc"), Line: export}
	case "bash":
		if goos != "darwin" {
			return store.Profile{File: filepath.Join(home, ".bashrc"), Line: export}
		}
		// macOS opens each terminal as a login shell, which reads only the first of
		// these that exists. Making an earlier one would hide the user's own.
		for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
			file := filepath.Join(home, name)
			if _, err := os.Stat(file); err == nil {
				return store.Profile{File: file, Line: export}
			}
		}
		return store.Profile{File: filepath.Join(home, ".bash_profile"), Line: export}
	case "fish":
		return store.Profile{File: filepath.Join(home, ".config", "fish", "config.fish"), Line: "set -gx PATH $HOME/.local/bin $PATH"}
	}
	return store.Profile{}
}
