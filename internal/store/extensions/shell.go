package extensions

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// shellWait is how long the user's shell is waited for, as its files may do
// anything.
const shellWait = 2 * time.Second

// UserProfile is the Profile of the user's shell, whose file is in the folder where
// the user keeps it, if that is not the usual one that profileOf gives. shell is the
// path of the shell, as $SHELL has it. To find the file of zsh, it is started.
func UserProfile(goos, shell, home string) Profile {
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

// profileOf is the file that the user's shell reads as it starts, and the line
// that puts ~/.local/bin on its PATH. Windows needs none, as addToPath changes
// the PATH there, and for a shell that is not known it is empty.
func profileOf(goos, shell, home string) Profile {
	if goos == "windows" {
		return Profile{}
	}
	const export = `export PATH="$HOME/.local/bin:$PATH"`
	switch shell[strings.LastIndex(shell, "/")+1:] {
	case "zsh":
		return Profile{File: filepath.Join(home, ".zshrc"), Line: export}
	case "bash":
		if goos != "darwin" {
			return Profile{File: filepath.Join(home, ".bashrc"), Line: export}
		}
		// macOS opens each terminal as a login shell, which reads only the first of
		// these that exists. Making an earlier one would hide the user's own.
		for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
			file := filepath.Join(home, name)
			if _, err := os.Stat(file); err == nil {
				return Profile{File: file, Line: export}
			}
		}
		return Profile{File: filepath.Join(home, ".bash_profile"), Line: export}
	case "fish":
		return Profile{File: filepath.Join(home, ".config", "fish", "config.fish"), Line: "set -gx PATH $HOME/.local/bin $PATH"}
	}
	return Profile{}
}
