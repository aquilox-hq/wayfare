package themes

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

const dracula = `{
  "type": "theme", "version": 1, "id": "dracula", "name": "Dracula", "minAppVersion": "1.2.0",
  "meta": {"publisher": "Jane Doe", "version": "1.2.0"},
  "mode": "dark",
  "colors": {
    "ground": "#282a36", "surface": "#21222c", "raised": "#343746", "selected": "#44475a",
    "border": "#3a3c4e", "text": "#f8f8f2", "text-muted": "#b6b9cc", "accent": "#bd93f9",
    "accent-ink": "#1e1f29", "success": "#50fa7b", "warning": "#ffb86c", "danger": "#ff6e6e", "info": "#8be9fd"
  }
}`

func TestReadsATheme(t *testing.T) {
	theme, err := Read([]byte(dracula))
	if err != nil {
		t.Fatal(err)
	}
	if theme.ID != "dracula" || theme.Mode != Dark || theme.Meta.Publisher != "Jane Doe" || theme.Colors["accent"] != "#bd93f9" || len(theme.Unused) != 0 {
		t.Errorf("got %+v", theme)
	}
}

func TestRefusesAThemeThatBreaksARule(t *testing.T) {
	for name, change := range map[string][2]string{
		"not JSON":               {`{`, ``},
		"a tool":                 {`"type": "theme"`, `"type": "tool"`},
		"a newer format":         {`"version": 1,`, `"version": 2,`},
		"a built-in id":          {`"id": "dracula"`, `"id": "light"`},
		"no publisher":           {`"publisher": "Jane Doe", `, ``},
		"no mode":                {`"mode": "dark",`, ``},
		"another mode":           {`"mode": "dark"`, `"mode": "dim"`},
		"a colour missing":       {`"info": "#8be9fd"`, `"pane": "#8be9fd"`},
		"a colour by name":       {`"#8be9fd"`, `"red"`},
		"a url as a colour":      {`"#8be9fd"`, `"url(https://example.com)"`},
		"css after a colour":     {`"#8be9fd"`, `"#8be9fd; background: red"`},
		"a see-through colour":   {`"#282a36"`, `"#282a3600"`},
		"text that is not seen":  {`"text": "#f8f8f2"`, `"text": "#30323e"`},
		"a number as a colour":   {`"#8be9fd"`, `5`},
		"a file that is too big": {`"Jane Doe"`, `"` + strings.Repeat("a", MaxSize) + `"`},
	} {
		text := strings.Replace(dracula, change[0], change[1], 1)
		if text == dracula {
			t.Fatalf("%s: nothing was changed", name)
		}
		if _, err := Read([]byte(text)); err == nil {
			t.Errorf("%s: it was taken", name)
		}
	}
}

func TestLeavesOutTheColoursItDoesNotKnow(t *testing.T) {
	text := strings.Replace(dracula, `"colors": {`, `"unused": ["made-up"], "colors": {"zebra": "#ffffff", "acent": "url(x)", "scrim": "#00000080",`, 1)
	theme, err := Read([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(theme.Unused, []string{"acent", "zebra"}) {
		t.Errorf("got %v", theme.Unused)
	}
	if _, kept := theme.Colors["acent"]; kept || theme.Colors["scrim"] != "#00000080" {
		t.Errorf("got %v", theme.Colors)
	}
}

// kept are the tokens that no theme sets: those worked out from others, and the
// brand's colour, which is the same in every theme.
var kept = []string{"brand", "text-soft", "success-wash", "warning-wash", "danger-wash", "danger-tint", "row-hover"}

func TestKnowsTheColoursOfTheDesignSystem(t *testing.T) {
	data, err := os.ReadFile("../../../frontend/src/design-system/tokens/tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	var tokens struct {
		Color struct {
			Themes []struct{ ID string }
			Tokens []struct{ Name string }
		}
	}
	if err := json.Unmarshal(data, &tokens); err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, token := range tokens.Color.Tokens {
		want = append(want, token.Name)
	}
	got := slices.Concat(needed, optional, kept)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	for _, theme := range tokens.Color.Themes {
		if _, ok := palettes[Palette(theme.ID)]; !ok {
			t.Errorf("the palette %s is not known", theme.ID)
		}
	}
	if len(tokens.Color.Themes) != len(palettes) {
		t.Errorf("got %d palettes, want %d", len(palettes), len(tokens.Color.Themes))
	}
}

func TestPalettesFitTheirMode(t *testing.T) {
	for _, c := range []struct {
		palette Palette
		mode    Mode
		want    bool
	}{
		{PaletteDark, Dark, true},
		{PaletteDark, Light, false},
		{PaletteLight, Dark, false},
		{"dracula", Dark, true}, // Installed, or it was.
		{"", Dark, false},
		{"../x", Dark, false},
	} {
		if got := c.palette.Fits(c.mode); got != c.want {
			t.Errorf("%q for %s: got %v", c.palette, c.mode, got)
		}
	}
}
