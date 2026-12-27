package extensions

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheProfileIsOfTheUsersShell(t *testing.T) {
	home := t.TempDir()
	for _, c := range []struct{ goos, shell, want string }{
		{"darwin", "/bin/zsh", ".zshrc"},
		{"darwin", "/bin/bash", ".bash_profile"},
		{"linux", "/usr/bin/bash", ".bashrc"},
		{"linux", "/usr/bin/fish", filepath.Join(".config", "fish", "config.fish")},
		{"linux", "/bin/other", ""},
		{"linux", "", ""},
		{"windows", "/bin/bash", ""},
	} {
		want := ""
		if c.want != "" {
			want = filepath.Join(home, c.want)
		}
		if got := profileOf(c.goos, c.shell, home); got.File != want || (got.Line == "") != (want == "") {
			t.Errorf("%+v: got %+v", c, got)
		}
	}
	// a new .bash_profile would hide this one
	if err := os.WriteFile(filepath.Join(home, ".profile"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := profileOf("darwin", "/bin/bash", home); got.File != filepath.Join(home, ".profile") {
		t.Errorf("got %+v", got)
	}
}

func TestFindsTheFolderOfFish(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if got := UserProfile("linux", "/usr/bin/fish", "/home/amy"); got.File != filepath.Join(dir, "fish", "config.fish") {
		t.Errorf("got %q", got.File)
	}
}
