// Package themes reads the themes that can be installed: JSON files that give
// Wayfare its colours. A theme comes from anyone, so each part of it is checked.
// The package knows nothing about the app.
package themes

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"

	"wayfare/internal/core/catalogue"
)

// MaxSize is the largest theme file that is read, in bytes.
const MaxSize = 256 << 10

// Mode says whether a theme is dark or light.
type Mode string

// The modes of a theme.
const (
	Dark  Mode = "dark"
	Light Mode = "light"
)

// Theme is a theme as its file describes it.
type Theme struct {
	catalogue.Manifest
	Mode Mode `json:"mode"`
	// Colors are the design tokens that the theme sets, each as #rrggbb. Those that
	// it leaves out are worked out by the screen.
	Colors map[string]string `json:"colors"`
	// Unused are the names in its colours that Wayfare does not know. It is worked
	// out here, never taken from the file.
	Unused []string `json:"unused"`
}

// needed are the colours that a theme must set.
var needed = []string{
	"ground", "surface", "raised", "selected", "border", "text", "text-muted",
	"accent", "accent-ink", "success", "warning", "danger", "info",
}

// optional are the colours that a theme may leave out.
var optional = []string{
	"pane", "well", "well-soft", "field", "field-soft", "selected-hover", "border-strong",
	"text-faint", scrim, "accent-wash",
	"method-get", "method-post", "method-put", "method-patch", "method-delete", "method-options",
	"timing-dns", "timing-tcp", "timing-tls", "timing-waiting", "timing-download",
}

// scrim dims the app behind a dialog, so it is the one colour that may be seen
// through.
const scrim = "scrim"

// Only hex is taken, as a colour is written into a style rule, where a url() would
// call a server.
var (
	solid       = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	transparent = regexp.MustCompile(`^#[0-9a-fA-F]{8}$`)
)

// Read reads a theme and refuses one that breaks a rule. It does not ask whether
// this app is new enough, which the manifest's NeedsNewer does.
func Read(data []byte) (Theme, error) {
	if len(data) > MaxSize {
		return Theme{}, fmt.Errorf("the file is larger than %d KB", MaxSize>>10)
	}
	// The format comes first: in a newer one, the other fields may not be as here.
	var manifest catalogue.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Theme{}, fmt.Errorf("it is not a theme file: %w", err)
	}
	if err := manifest.CheckFormat(catalogue.TypeTheme); err != nil {
		return Theme{}, err
	}
	var theme Theme
	if err := json.Unmarshal(data, &theme); err != nil {
		return Theme{}, fmt.Errorf("it is not a theme file: %w", err)
	}
	if err := theme.Check(); err != nil {
		return Theme{}, err
	}
	if _, taken := palettes[Palette(theme.ID)]; taken {
		return Theme{}, fmt.Errorf("its id, %s, is that of a theme that comes with Wayfare", theme.ID)
	}
	if theme.Mode != Dark && theme.Mode != Light {
		return Theme{}, errors.New("its mode must be dark or light")
	}
	theme.Unused = dropUnknown(theme.Colors)
	if err := checkColors(theme.Colors); err != nil {
		return Theme{}, err
	}
	return theme, nil
}

// dropUnknown takes out the colours that are not tokens, and returns their names.
func dropUnknown(colors map[string]string) []string {
	unknown := []string{}
	for _, name := range slices.Sorted(maps.Keys(colors)) {
		if !slices.Contains(needed, name) && !slices.Contains(optional, name) {
			unknown = append(unknown, name)
			delete(colors, name)
		}
	}
	return unknown
}

func checkColors(colors map[string]string) error {
	for _, name := range needed {
		if colors[name] == "" {
			return fmt.Errorf("it does not set the colour %s", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(colors)) {
		value := colors[name]
		if !solid.MatchString(value) && (name != scrim || !transparent.MatchString(value)) {
			return fmt.Errorf("its colour %s must be written as #rrggbb", name)
		}
	}
	// With text that cannot be read, the user could not find the way back to Settings.
	for _, ground := range []string{"ground", "surface", "raised"} {
		if contrast(colors["text"], colors[ground]) < minContrast {
			return fmt.Errorf("its text cannot be read on its %s: the two colours are too close", ground)
		}
	}
	return nil
}
