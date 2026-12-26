package catalogue

import (
	"strings"
	"testing"
)

func valid() Manifest {
	return Manifest{
		Type: TypeTheme, Version: Format, ID: "dracula", Name: "Dracula", MinAppVersion: "1.2.0",
		Meta: Meta{Publisher: "Jane Doe", Version: "1.0.0"},
	}
}

func TestTakesAManifest(t *testing.T) {
	full := valid()
	full.Tags = []string{"dark", "purple"}
	full.Icon = "icon.png"
	full.Images = []string{"images/editor.webp"}
	full.Meta.Homepage = "https://example.com/dracula"
	full.Meta.Released = "2026-01-10"
	tool := valid()
	tool.Type, tool.Meta.Version = TypeTool, ""
	remote := valid()
	remote.Icon = "https://example.com/icon"
	for name, m := range map[string]Manifest{"short": valid(), "full": full, "tool with no version": tool, "icon at an address": remote} {
		if err := m.Check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRefusesAManifestThatBreaksARule(t *testing.T) {
	for name, change := range map[string]func(*Manifest){
		"no id":                 func(m *Manifest) { m.ID = "" },
		"path as id":            func(m *Manifest) { m.ID = "../x" },
		"upper case id":         func(m *Manifest) { m.ID = "Dracula" },
		"id that closes a rule": func(m *Manifest) { m.ID = `x"]{}` },
		"long id":               func(m *Manifest) { m.ID = strings.Repeat("a", 61) },
		"no name":               func(m *Manifest) { m.Name = " " },
		"name of two lines":     func(m *Manifest) { m.Name = "a\nb" },
		"no publisher":          func(m *Manifest) { m.Meta.Publisher = "" },
		"no version":            func(m *Manifest) { m.Meta.Version = "" },
		"no minAppVersion":      func(m *Manifest) { m.MinAppVersion = "" },
		"short minAppVersion":   func(m *Manifest) { m.MinAppVersion = "1.2" },
		"beta minAppVersion":    func(m *Manifest) { m.MinAppVersion = "1.2.0-beta.1" },
		"icon outside":          func(m *Manifest) { m.Icon = "../icon.png" },
		"icon from the root":    func(m *Manifest) { m.Icon = "/icon.png" },
		"icon with backslash":   func(m *Manifest) { m.Icon = `..\icon.png` },
		"svg icon":              func(m *Manifest) { m.Icon = "icon.svg" },
		"http icon":             func(m *Manifest) { m.Icon = "http://example.com/icon.png" },
		"image at an address":   func(m *Manifest) { m.Images = []string{"https://example.com/a.png"} },
		"too many images":       func(m *Manifest) { m.Images = []string{"1.png", "2.png", "3.png", "4.png", "5.png", "6.png"} },
		"empty tag":             func(m *Manifest) { m.Tags = []string{""} },
		"script as homepage":    func(m *Manifest) { m.Meta.Homepage = "javascript:alert(1)" },
		"date in words":         func(m *Manifest) { m.Meta.Released = "10 January" },
	} {
		m := valid()
		change(&m)
		if err := m.Check(); err == nil {
			t.Errorf("%s: it was taken", name)
		}
	}
}

func TestRefusesAnotherFormat(t *testing.T) {
	newer := valid()
	newer.Version = Format + 1
	if err := newer.CheckFormat(TypeTheme); err == nil || !strings.Contains(err.Error(), "update Wayfare") {
		t.Errorf("newer: got %v", err)
	}
	if err := valid().CheckFormat(TypeTool); err == nil {
		t.Error("a theme was taken as a tool")
	}
	if err := (Manifest{Type: TypeTheme}).CheckFormat(TypeTheme); err == nil {
		t.Error("a manifest with no version was taken")
	}
}

func TestNeedsNewer(t *testing.T) {
	for _, c := range []struct{ min, app, want string }{
		{"1.2.0", "v1.1.9", "1.2.0"},
		{"1.2.0", "v1.2.0", ""},
		{"1.2.0", "v1.10.0", ""},
		{"1.2.0", "v1.2.0-beta.1", ""},
		{"1.2.0", "v1.1.0-beta.1", "1.2.0"},
		{"9.0.0", "", ""}, // A build that is not a release.
	} {
		if got := (Manifest{MinAppVersion: c.min}).NeedsNewer(c.app); got != c.want {
			t.Errorf("%s in %q: got %q, want %q", c.min, c.app, got, c.want)
		}
	}
}

func TestIconExtensionLooksAtTheContent(t *testing.T) {
	for want, data := range map[string]string{
		".png":  "\x89PNG\x0D\x0A\x1A\x0A",
		".webp": "RIFF\x00\x00\x00\x00WEBPVP",
		"":      "<svg xmlns='http://www.w3.org/2000/svg'/>",
	} {
		if got := IconExtension([]byte(data)); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
