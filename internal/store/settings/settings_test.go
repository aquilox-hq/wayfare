package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsDefaultsBeforeFirstSave(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "settings.json")}

	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != defaultSettings() {
		t.Fatalf("got %+v, want the defaults", got)
	}
}

func TestSettingsSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wayfare", "settings.json")
	want := Settings{Theme: ThemeLight, DarkPalette: PaletteSpotifyDark, LightPalette: PaletteAppleMusicLight, FollowRedirects: false, Retries: 3}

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

	for _, wrong := range []Settings{
		{Theme: ThemeDark, DarkPalette: PaletteLight, LightPalette: PaletteLight},
		{Theme: ThemeDark, DarkPalette: PaletteDark, LightPalette: PalettePyCharmDark},
		{Theme: ThemeDark, DarkPalette: "neon", LightPalette: PaletteLight},
		{Theme: ThemeDark, DarkPalette: PaletteAppleMusicLight, LightPalette: PaletteLight},
		{Theme: ThemeDark, DarkPalette: PaletteDark, LightPalette: PaletteSpotifyDark},
	} {
		if err := store.Save(wrong); err == nil {
			t.Errorf("saving %+v succeeded", wrong)
		}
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

func TestSettingsRejectTooManyRetries(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "settings.json")}
	settings := defaultSettings()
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
	if !got.VerifyTLS || got.Timeout != 30 || got.DarkPalette != PaletteDark || got.LightPalette != PaletteLight {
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
		if got != defaultSettings() {
			t.Errorf("%s: got %+v, want the defaults", content, got)
		}
	}
}
