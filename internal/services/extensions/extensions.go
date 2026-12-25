// Package extensions is the service that installs and removes the parts of Wayfare
// that not everyone needs. The command line tool is the only one.
package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	bundled "wayfare/internal/core/extensions"
	store "wayfare/internal/store/extensions"
)

const program = "wayfare-cli"

// State says what can be done with a tool.
type State string

// The states of a tool.
const (
	Absent    State = "absent"    // It can be installed.
	Installed State = "installed" // It is of the app's own version.
	// Outdated is a tool of another version of the app. The app updates it as it
	// starts, so this is seen only when that failed.
	Outdated State = "outdated"
	// Foreign is a file in the tool's place that the app did not install, and so
	// leaves alone.
	Foreign State = "foreign"
	// Unavailable means that this app was not built for a release, so it has no
	// tool in it.
	Unavailable State = "unavailable"
)

// Status is how a tool is now.
type Status struct {
	State State `json:"state"`
	// Version is the one installed, or empty.
	Version string `json:"version"`
	// Latest is the app's own, which Install writes, or empty if there is none.
	Latest string `json:"latest"`
	// Path is where the tool is, or would be.
	Path string `json:"path"`
	// FoundByName says that a terminal finds the tool by its name.
	FoundByName bool `json:"foundByName"`
	// CanAddToPath says that AddToPath knows how to make a terminal find it. It
	// does not for a shell that is not known.
	CanAddToPath bool `json:"canAddToPath"`
	// PathFile is the shell's file that has the line for the tool's folder, or that
	// AddToPath adds it to, such as ~/.zshrc. It is empty on Windows.
	PathFile string `json:"pathFile"`
	// PathLine is that line.
	PathLine string `json:"pathLine"`
	// Problem is why the app could not set up the tool as it started, or empty.
	Problem string `json:"problem"`
}

// ExtensionService installs and removes the command line tool.
type ExtensionService struct {
	store   store.Store
	tool    bundled.Program
	home    string
	problem string     // What went wrong in Setup, until something else is done.
	mu      sync.Mutex // One change at a time, as each writes the same files.
}

// New makes the service. note is the file that says what was installed.
func New(note string) (*ExtensionService, error) {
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
		store: store.Store{
			Note:    note,
			Program: path,
			Profile: profileOf(runtime.GOOS, os.Getenv("SHELL"), home),
			// An app started from the desktop may not see the shell's own PATH, so this
			// can be false when it is there. A second line then does no harm.
			OnPath: slices.Contains(filepath.SplitList(os.Getenv("PATH")), filepath.Dir(path)),
		},
		tool: bundled.CommandLineTool(),
		home: home,
	}, nil
}

// Setup installs the tool the first time the app runs, and brings one that is
// installed to the app's own version. It never brings back one that the user
// removed. The app calls it as it starts; what goes wrong is in the Status.
//
//wails:ignore
func (s *ExtensionService) Setup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.setup(); err != nil {
		s.problem = err.Error()
	}
}

func (s *ExtensionService) setup() error {
	if s.tool.Version == "" {
		return nil
	}
	version, err := s.store.Installed()
	if errors.Is(err, store.ErrForeign) {
		return nil // The user's own file, which the Status tells of.
	}
	if err != nil {
		return err
	}
	if version == "" {
		if isNew, err := s.store.New(); err != nil || !isNew {
			return err
		}
	}
	if version == s.tool.Version {
		return nil
	}
	return s.install()
}

func (s *ExtensionService) install() error {
	data, err := s.tool.Unpack()
	if err != nil {
		return err
	}
	return s.store.Install(s.tool.Version, data)
}

// Status says whether the command line tool is installed.
func (s *ExtensionService) Status() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status()
}

func (s *ExtensionService) status() (Status, error) {
	version, err := s.store.Installed()
	if err != nil && !errors.Is(err, store.ErrForeign) {
		return Status{}, err
	}
	status := Status{Version: version, Latest: s.tool.Version, Path: s.store.Program, Problem: s.problem}
	switch {
	case err != nil:
		status.State = Foreign
	case version == "" && s.tool.Version == "":
		status.State = Unavailable
	case version == "":
		status.State = Absent
	case s.tool.Version != "" && version != s.tool.Version:
		status.State = Outdated
	default:
		status.State = Installed
	}
	// A shell's file that cannot be read is as one without the line: the user is
	// offered to add it, and AddToPath says what is wrong with the file.
	found, err := s.store.FoundByName()
	status.FoundByName = found && err == nil
	profile := s.store.Profile
	status.CanAddToPath = runtime.GOOS == "windows" || profile.File != ""
	if profile.File != "" {
		status.PathFile = "~" + strings.TrimPrefix(profile.File, s.home)
		status.PathLine = profile.Line
	}
	return status, nil
}

// Install writes the command line tool that is in the app, over an earlier one.
func (s *ExtensionService) Install() (Status, error) {
	return s.change(s.install)
}

// AddToPath makes a terminal find the tool by its name. It changes a file of the
// user's, or the user's PATH on Windows, so it is done only when asked.
func (s *ExtensionService) AddToPath() (Status, error) {
	return s.change(s.store.AddToPath)
}

// Remove deletes the command line tool, if the app installed it.
func (s *ExtensionService) Remove() (Status, error) {
	return s.change(s.store.Remove)
}

func (s *ExtensionService) change(do func() error) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.problem = ""
	if err := do(); err != nil {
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
