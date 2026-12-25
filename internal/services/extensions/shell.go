package extensions

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	store "wayfare/internal/store/extensions"
)

// shellWait is how long the user's shell is waited for, as its files may do
// anything.
const shellWait = 2 * time.Second

// userProfile is the file of the user's shell, in the folder where the user
// keeps it, if that is not the usual one that profileOf gives.
func userProfile(goos, shell, home string) store.Profile {
	profile := profileOf(goos, shell, home)
	if profile.File == "" {
		return profile
	}
	switch filepath.Base(shell) {
	case "zsh":
		if dir := zshFolder(shell, home); dir != "" {
			profile.File = filepath.Join(dir, ".zshrc")
		}
	case "fish":
		if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
			profile.File = filepath.Join(dir, "fish", "config.fish")
		}
	}
	return profile
}

// zshFolder is the folder that ZDOTDIR names, or "" if it names none. Only zsh
// can say: the variable is mostly set in ~/.zshenv, which zsh reads each time it
// starts, and which an app opened from the desktop knows nothing of.
func zshFolder(shell, home string) string {
	ctx, cancel := context.WithTimeout(context.Background(), shellWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-c", `printf '\n%s' "$ZDOTDIR"`)
	cmd.Env = append(os.Environ(), "HOME="+home)
	cmd.WaitDelay = shellWait // For a program that zsh started and that goes on.
	out, err := cmd.Output()
	if err != nil {
		return "" // The usual place is then the best guess.
	}
	// The user's file may print something first, so only the last line counts.
	dir := string(out[strings.LastIndex(string(out), "\n")+1:])
	if !filepath.IsAbs(dir) {
		return ""
	}
	return dir
}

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
