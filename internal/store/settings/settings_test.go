package settings

import (
	"os"
	"path/filepath"
	"testing"

	"wayfare/internal/core/themes"
	"wayfare/internal/core/updates"
)

func TestSettingsDefaultsBeforeFirstSave(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "settings.json")}

	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != Defaults() {
		t.Fatalf("got %+v, want the defaults", got)
	}
}

func TestSettingsSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wayfare", "settings.json")
	want := Settings{Theme: ThemeLight, DarkPalette: "nord", LightPalette: "paper", UpdateChannel: updates.Beta, FollowRedirects: false, Retries: 3}

	if err := (Store{Path: path}).Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := (Store{Path: path}).Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSettingsRejectAPaletteOfTheOtherLightness(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "settings.json")}

	for _, wrong := range []struct{ dark, light themes.Palette }{
		{themes.PaletteLight, themes.PaletteLight},
		{themes.PaletteDark, themes.PaletteDark},
		{"../neon", themes.PaletteLight},
	} {
		settings := Defaults()
		settings.DarkPalette, settings.LightPalette = wrong.dark, wrong.light
		if err := store.Save(settings); err == nil {
			t.Errorf("saving %+v succeeded", wrong)
		}
	}
}

// A theme deleted by hand must not reset the user's other settings.
func TestSettingsOutliveAnInstalledTheme(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "settings.json")}
	want := Defaults()
	want.DarkPalette, want.Retries = "dracula", 3
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Load(); err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestSettingsRejectUnknownTheme(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "settings.json")}

	if err := store.Save(Settings{Theme: "neon"}); err == nil {
		t.Fatal("saving an unknown theme succeeded")
	}
	if _, err := os.Stat(store.Path); err == nil {
		t.Fatal("a rejected save still wrote the file")
	}
}

func TestSettingsRejectAnUnknownUpdateChannel(t *testing.T) {
	settings := Defaults()
	settings.UpdateChannel = "alpha"

	if err := (Store{Path: filepath.Join(t.TempDir(), "settings.json")}).Save(settings); err == nil {
		t.Fatal("saving the alpha channel succeeded")
	}
}

func TestSettingsRejectTooManyRetries(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "settings.json")}
	settings := Defaults()
	settings.Retries = 100

	if err := store.Save(settings); err == nil {
		t.Fatal("saving 100 retries succeeded")
	}
}

func TestSettingsKeepTheDefaultsAnOldFileLacks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"theme":"light"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := (Store{Path: path}).Load()
	if err != nil {
		t.Fatal(err)
	}
	if !got.VerifyTLS || got.Timeout != 30 || got.DarkPalette != themes.PaletteDark || got.LightPalette != themes.PaletteLight || got.UpdateChannel != updates.Stable {
		t.Fatalf("got %+v", got)
	}
}

func TestSettingsShowTimingUnlessTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for content, want := range map[string]bool{
		`{"theme":"light"}`:                    true, // a file from before the setting existed
		`{"theme":"light","showTiming":false}`: false,
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := (Store{Path: path}).Load()
		if err != nil {
			t.Fatal(err)
		}
		if got.ShowTiming != want {
			t.Errorf("%s: ShowTiming is %v, want %v", content, got.ShowTiming, want)
		}
	}
}

func TestSettingsReportADamagedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, content := range []string{"{", `{"theme":"neon"}`} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := (Store{Path: path}).Load()
		if err == nil {
			t.Errorf("%s: no error", content)
		}
		if got != Defaults() {
			t.Errorf("%s: got %+v, want the defaults", content, got)
		}
	}
}
