package themes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const dracula = `{
  "type": "theme", "version": 1, "id": "dracula", "name": "Dracula", "minAppVersion": "1.2.0", "icon": "art/icon.png",
  "meta": {"publisher": "Jane Doe", "version": "1.2.0"},
  "mode": "dark",
  "colors": {
    "ground": "#282a36", "surface": "#21222c", "raised": "#343746", "selected": "#44475a",
    "border": "#3a3c4e", "text": "#f8f8f2", "text-muted": "#b6b9cc", "accent": "#bd93f9",
    "accent-ink": "#1e1f29", "success": "#50fa7b", "warning": "#ffb86c", "danger": "#ff6e6e", "info": "#8be9fd"
  }
}`

const (
	png  = "\x89PNG\x0D\x0A\x1A\x0A"
	webp = "RIFF\x00\x00\x00\x00WEBPVP"
)

func newStore(t *testing.T) Store {
	return Store{Dir: filepath.Join(t.TempDir(), "themes"), App: "v1.2.0"}
}

func only(t *testing.T, s Store) Installed {
	t.Helper()
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("got %d themes, want 1", len(list))
	}
	return list[0]
}

func TestInstallsListsAndRemovesATheme(t *testing.T) {
	s := newStore(t)
	if list, err := s.List(); err != nil || len(list) != 0 {
		t.Fatalf("before any: got %v, %v", list, err)
	}
	if _, err := s.Install([]byte(dracula), []byte(png)); err != nil {
		t.Fatal(err)
	}
	got := only(t, s)
	if got.ID != "dracula" || got.Theme.Name != "Dracula" || got.Problem != "" || !strings.HasPrefix(got.Icon, "data:image/png;base64,") {
		t.Errorf("got %+v", got)
	}
	data, err := os.ReadFile(filepath.Join(got.Path, "theme.json"))
	if err != nil || string(data) != dracula {
		t.Errorf("the file was not kept as it was given: %v", err)
	}
	for range 2 { // Removing one that is gone is not an error.
		if err := s.Remove("dracula"); err != nil {
			t.Fatal(err)
		}
	}
	if list, _ := s.List(); len(list) != 0 {
		t.Errorf("got %v", list)
	}
}

func TestReplacingAThemeReplacesItsIcon(t *testing.T) {
	s := newStore(t)
	remote := strings.Replace(dracula, "art/icon.png", "https://example.com/icon", 1)
	for _, c := range []struct{ icon, want string }{{png, "data:image/png"}, {webp, "data:image/webp"}, {"<svg/>", ""}} {
		got, err := s.Install([]byte(remote), []byte(c.icon))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(got.Icon, c.want) || (c.want == "") != (got.Icon == "") {
			t.Errorf("got %q, want %q", got.Icon, c.want)
		}
	}
}

func TestListsAThemeItCannotUseWithTheReason(t *testing.T) {
	for reason, c := range map[string]struct{ folder, text string }{
		"it needs Wayfare 1.3.0 or later":                  {"dracula", strings.Replace(dracula, `"minAppVersion": "1.2.0"`, `"minAppVersion": "1.3.0"`, 1)},
		"its folder must have the name of its id, dracula": {"other", dracula},
		"it is not a theme file":                           {"dracula", "{"},
	} {
		s := newStore(t)
		folder := filepath.Join(s.Dir, c.folder)
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "theme.json"), []byte(c.text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := only(t, s); !strings.Contains(got.Problem, reason) || got.ID != c.folder {
			t.Errorf("got %+v, want %q", got, reason)
		}
	}
}

func TestDoesNotListWhatIsNotATheme(t *testing.T) {
	s := newStore(t)
	if err := os.MkdirAll(filepath.Join(s.Dir, "empty"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, ".DS_Store"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if list, err := s.List(); err != nil || len(list) != 0 {
		t.Errorf("got %v, %v", list, err)
	}
}

func TestARefusedThemeWritesNothing(t *testing.T) {
	s := newStore(t)
	for _, text := range []string{"{", strings.Replace(dracula, `"dracula"`, `"con"`, 1), strings.Replace(dracula, `"minAppVersion": "1.2.0"`, `"minAppVersion": "2.0.0"`, 1)} {
		if _, err := s.Install([]byte(text), nil); err == nil {
			t.Errorf("it was installed: %.40s", text)
		}
	}
	if _, err := os.Stat(s.Dir); !os.IsNotExist(err) {
		t.Errorf("the folder was made: %v", err)
	}
}

func TestRemoveStaysInTheFolder(t *testing.T) {
	s := newStore(t)
	if _, err := s.Install([]byte(dracula), nil); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", ".", "..", "../themes", "dracula/theme.json"} {
		if err := s.Remove(id); err == nil {
			t.Errorf("%q was removed", id)
		}
	}
	only(t, s)
}
