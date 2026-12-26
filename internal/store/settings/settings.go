// Package settings keeps the user's settings in a JSON file. It knows nothing
// about the app.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"wayfare/internal/core/engine"
	"wayfare/internal/core/themes"
	"wayfare/internal/core/updates"
	"wayfare/internal/store/diskfile"
)

// MaxTimeout is the longest limit that can be set on a request, in seconds.
const MaxTimeout = 60 * 60

// Theme is the colour theme the user picked.
type Theme string

// The themes: the system's own, dark and light.
const (
	ThemeSystem Theme = "system"
	ThemeDark   Theme = "dark"
	ThemeLight  Theme = "light"
)

// Settings is everything the user can change in the Settings dialog.
type Settings struct {
	Theme Theme `json:"theme"`
	// DarkPalette colours the dark theme, and LightPalette the light one,
	// whether picked or followed from the system. Each may be an installed theme.
	DarkPalette  themes.Palette `json:"darkPalette"`
	LightPalette themes.Palette `json:"lightPalette"`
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
	// CheckForUpdates looks for a new version as the app starts, and once a day.
	CheckForUpdates bool `json:"checkForUpdates"`
	// UpdateChannel is which versions are offered: full releases, or betas too.
	UpdateChannel updates.Channel `json:"updateChannel"`
	// Collection is the one the sidebar shows. If it is empty, or gone, the
	// first one is shown.
	Collection string `json:"collection"`
	// Environment is the ID of the one whose variables are filled in. If it is
	// empty, or gone, no variables are filled in.
	Environment string `json:"environment"`
}

// Defaults are the settings before the user changes any.
func Defaults() Settings {
	return Settings{Theme: ThemeDark, DarkPalette: themes.PaletteDark, LightPalette: themes.PaletteLight, Animations: true, ShowTiming: true, FollowRedirects: true, Cookies: true, CheckForUpdates: true, UpdateChannel: updates.Stable, Timeout: 30, VerifyTLS: true}
}

// Store keeps the settings in a JSON file, at Path. Settings have no version:
// one missing from the file keeps its default.
type Store struct {
	Path string
}

// Load returns the saved settings, or the defaults if none were saved yet.
func (s Store) Load() (Settings, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Defaults(), fmt.Errorf("read settings: %w", err)
	}

	// Start from the defaults, so that a setting missing from the file keeps
	// its default.
	settings := Defaults()
	if err := json.Unmarshal(data, &settings); err != nil {
		return Defaults(), fmt.Errorf("parse %s: %w", s.Path, err)
	}
	if err := settings.validate(); err != nil {
		return Defaults(), fmt.Errorf("%s: %w", s.Path, err)
	}
	return settings, nil
}

// Save writes the settings, replacing the file in one step so that a crash
// cannot leave half of it behind.
func (s Store) Save(settings Settings) error {
	if err := settings.validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}

	root, err := diskfile.OpenFolder(filepath.Dir(s.Path))
	if err != nil {
		return fmt.Errorf("open the settings folder: %w", err)
	}
	defer root.Close()
	if err := diskfile.Write(root, filepath.Base(s.Path), data); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}

// validate refuses a theme it does not know, a palette of the other
// mode, a channel it does not know, and numbers out of range.
func (s Settings) validate() error {
	switch s.Theme {
	case ThemeSystem, ThemeDark, ThemeLight:
	default:
		return fmt.Errorf("unknown theme %q", s.Theme)
	}
	if !s.DarkPalette.Fits(themes.Dark) {
		return fmt.Errorf("unknown dark palette %q", s.DarkPalette)
	}
	if !s.LightPalette.Fits(themes.Light) {
		return fmt.Errorf("unknown light palette %q", s.LightPalette)
	}
	if s.UpdateChannel != updates.Stable && s.UpdateChannel != updates.Beta {
		return fmt.Errorf("unknown update channel %q", s.UpdateChannel)
	}
	if s.Retries < 0 || s.Retries > engine.MaxRetries {
		return fmt.Errorf("retries must be from 0 to %d", engine.MaxRetries)
	}
	if s.Timeout < 0 || s.Timeout > MaxTimeout {
		return fmt.Errorf("the timeout must be from 0 to %d seconds", MaxTimeout)
	}
	return nil
}
