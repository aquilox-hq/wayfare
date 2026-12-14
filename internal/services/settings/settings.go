package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/diskfile"
)

// The longest limit that can be set on a request, in seconds.
const maxTimeout = 60 * 60

// Theme is the colour theme the user picked.
type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeDark   Theme = "dark"
	ThemeLight  Theme = "light"
)

// Settings is everything the user can change in the Settings dialog.
type Settings struct {
	Theme Theme `json:"theme"`
	// Animations are the app's short fades and movements.
	Animations bool `json:"animations"`
	// ShowTiming draws the timing chart above a response's body.
	ShowTiming      bool `json:"showTiming"`
	FollowRedirects bool `json:"followRedirects"`
	// Retries is how many times a failed request is sent again.
	Retries int `json:"retries"`
	// Timeout is how many seconds a request may take; zero sets no limit.
	Timeout int `json:"timeout"`
	// VerifyTLS checks a server's certificate before sending to it.
	VerifyTLS bool `json:"verifyTls"`
	// ReuseConnections keeps a server's connection for the next request.
	ReuseConnections bool `json:"reuseConnections"`
	// Cookies keeps the cookies servers set and sends them back.
	Cookies bool `json:"cookies"`
	// Collection is the one the sidebar shows; empty, or gone, means the first.
	Collection string `json:"collection"`
	// Environment is the ID of the one whose variables are filled in; empty, or
	// gone, means none.
	Environment string `json:"environment"`
}

func defaultSettings() Settings {
	return Settings{Theme: ThemeDark, Animations: true, ShowTiming: true, FollowRedirects: true, Cookies: true, Timeout: 30, VerifyTLS: true}
}

// SettingsService keeps the settings in a JSON file on the user's machine.
type SettingsService struct {
	path string
	mu   sync.Mutex
}

// New makes the service, keeping the settings in a file.
func New(path string) *SettingsService {
	return &SettingsService{path: path}
}

// Load returns the saved settings, or the defaults if none were saved yet.
func (s *SettingsService) Load() (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return defaultSettings(), nil
	}
	if err != nil {
		return defaultSettings(), fmt.Errorf("read settings: %w", err)
	}

	// Start from the defaults, so a setting missing from the file keeps its own.
	settings := defaultSettings()
	if err := json.Unmarshal(data, &settings); err != nil {
		return defaultSettings(), fmt.Errorf("parse %s: %w", s.path, err)
	}
	if err := settings.validate(); err != nil {
		return defaultSettings(), fmt.Errorf("%s: %w", s.path, err)
	}
	return settings, nil
}

// Save writes the settings, replacing the file in one step so that a crash
// cannot leave half of it behind.
func (s *SettingsService) Save(settings Settings) error {
	if err := settings.validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	root, err := diskfile.OpenFolder(filepath.Dir(s.path))
	if err != nil {
		return fmt.Errorf("open the settings folder: %w", err)
	}
	defer root.Close()
	if err := diskfile.Write(root, filepath.Base(s.path), data); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}

func (s Settings) validate() error {
	switch s.Theme {
	case ThemeSystem, ThemeDark, ThemeLight:
	default:
		return fmt.Errorf("unknown theme %q", s.Theme)
	}
	if s.Retries < 0 || s.Retries > engine.MaxRetries {
		return fmt.Errorf("retries must be from 0 to %d", engine.MaxRetries)
	}
	if s.Timeout < 0 || s.Timeout > maxTimeout {
		return fmt.Errorf("the timeout must be from 0 to %d seconds", maxTimeout)
	}
	return nil
}
