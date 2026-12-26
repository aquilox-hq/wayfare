package themes

import "wayfare/internal/core/catalogue"

// Palette is the set of colours that a dark or a light theme is drawn in: one
// that comes with Wayfare, or the ID of an installed theme.
type Palette string

// The palettes that come with Wayfare, one for each mode. Each value names the
// stylesheet that holds its colours. Every other theme is an extension.
const (
	PaletteDark  Palette = "dark"
	PaletteLight Palette = "light"
)

var palettes = map[Palette]Mode{PaletteDark: Dark, PaletteLight: Light}

// Fits says whether a palette can be chosen for a mode. Of an installed theme only
// the shape of its ID is known here: the theme may be gone, and the screen then
// draws Wayfare's own in its place.
func (p Palette) Fits(mode Mode) bool {
	if own, builtIn := palettes[p]; builtIn {
		return own == mode
	}
	return catalogue.ValidID(string(p))
}
