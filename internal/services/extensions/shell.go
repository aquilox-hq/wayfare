package extensions

import (
	"path/filepath"
	"strings"
)

// shown is a file as the user would write it: ~/.zshrc for one in the home
// folder.
func (s *ExtensionService) shown(file string) string {
	if rest, inside := strings.CutPrefix(file, s.home+string(filepath.Separator)); inside {
		return "~/" + rest
	}
	return file
}

// typed is a file as it can be typed in a shell. One with a space, or another
// character that a shell reads as something else, is quoted, and then whole, as
// a quoted ~ is not the home folder.
func (s *ExtensionService) typed(file string) string {
	if !strings.ContainsAny(file, " \t'\"`$\\&|;<>()[]{}*?!#") {
		return s.shown(file)
	}
	return "'" + strings.ReplaceAll(file, "'", `'\''`) + "'"
}
