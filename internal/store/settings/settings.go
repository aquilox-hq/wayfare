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
	"slices"

	"wayfare/internal/core/engine"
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

// Palette is the set of colours a dark or a light theme is drawn in: Wayfare's
// own, PyCharm's, Apple Music's or Spotify's. Its value names the stylesheet that
// holds them.
type Palette string

// The palettes, four for each theme.
const (
	PaletteDark            Palette = "dark"
	PalettePyCharmDark     Palette = "pycharm-dark"
	PaletteAppleMusicDark  Palette = "apple-music-dark"
	PaletteSpotifyDark     Palette = "spotify-dark"
	PaletteLight           Palette = "light"
	PalettePyCharmLight    Palette = "pycharm-light"
	PaletteAppleMusicLight Palette = "apple-music-light"
	PaletteSpotifyLight    Palette = "spotify-light"
)

// darkPalettes and lightPalettes are the palettes each theme may be drawn in.
var (
	darkPalettes  = []Palette{PaletteDark, PalettePyCharmDark, PaletteAppleMusicDark, PaletteSpotifyDark}
	lightPalettes = []Palette{PaletteLight, PalettePyCharmLight, PaletteAppleMusicLight, PaletteSpotifyLight}
)

// Settings is everything the user can change in the Settings dialog.
type Settings struct {
	Theme Theme `json:"theme"`
	// DarkPalette colours the dark theme, and LightPalette the light one,
	// whether picked or followed from the system.
	DarkPalette  Palette `json:"darkPalette"`
	LightPalette Palette `json:"lightPalette"`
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
	// Collection is the one the sidebar shows. If it is empty, or gone, the
	// first one is shown.
	Collection string `json:"collection"`
	// Environment is the ID of the one whose variables are filled in. If it is
	// empty, or gone, no variables are filled in.
	Environment string `json:"environment"`
}

// Defaults are the settings before the user changes any.
func Defaults() Settings {
	return Settings{Theme: ThemeDark, DarkPalette: PaletteDark, LightPalette: PaletteLight, Animations: true, ShowTiming: true, FollowRedirects: true, Cookies: true, CheckForUpdates: true, Timeout: 30, VerifyTLS: true}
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

// validate refuses a theme or palette it does not know, and numbers out of range.
func (s Settings) validate() error {
	switch s.Theme {
	case ThemeSystem, ThemeDark, ThemeLight:
	default:
		return fmt.Errorf("unknown theme %q", s.Theme)
	}
	if !slices.Contains(darkPalettes, s.DarkPalette) {
		return fmt.Errorf("unknown dark palette %q", s.DarkPalette)
	}
	if !slices.Contains(lightPalettes, s.LightPalette) {
		return fmt.Errorf("unknown light palette %q", s.LightPalette)
	}
	if s.Retries < 0 || s.Retries > engine.MaxRetries {
		return fmt.Errorf("retries must be from 0 to %d", engine.MaxRetries)
	}
	if s.Timeout < 0 || s.Timeout > MaxTimeout {
		return fmt.Errorf("the timeout must be from 0 to %d seconds", MaxTimeout)
	}
	return nil
}
