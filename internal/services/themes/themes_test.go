package themes

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/core/catalogue"
	store "wayfare/internal/store/themes"
)

// repository is the catalogue of the repository, which the tests install from.
const repository = "../../../extensions"

func service(t *testing.T) *ThemeService {
	t.Helper()
	server := httptest.NewServer(http.FileServer(http.Dir(repository)))
	t.Cleanup(server.Close)
	return &ThemeService{catalogue: catalogue.Client{Address: server.URL}, store: store.Store{Dir: filepath.Join(t.TempDir(), "themes"), App: "v1.2.0"}}
}

func TestInstallsAThemeOfTheCatalogue(t *testing.T) {
	s := service(t)
	opened, err := s.Open(t.Context(), "pycharm-dark")
	if err != nil || opened.Theme.Name != "PyCharm Dark" {
		t.Fatalf("got %+v, %v", opened, err)
	}
	if list, _ := s.List(); len(list) != 0 {
		t.Error("opening a theme installed it")
	}
	installed, err := s.Install(t.Context(), "pycharm-dark")
	if err != nil || installed.ID != "pycharm-dark" || !strings.HasPrefix(installed.Icon, "data:image/webp") {
		t.Fatalf("got %+v, %v", installed, err)
	}
	if err := s.Remove("pycharm-dark"); err != nil {
		t.Fatal(err)
	}
	if list, err := s.List(); err != nil || len(list) != 0 {
		t.Errorf("got %v, %v", list, err)
	}
}

func TestRefusesAThemeThatIsNotInTheCatalogue(t *testing.T) {
	s := service(t)
	for _, id := range []string{"gone", "../tool/wayfare-cli", ""} {
		if _, err := s.Install(t.Context(), id); err == nil {
			t.Errorf("%q was installed", id)
		}
	}
}

func theme(version, app, icon string) string {
	return `{"type": "theme", "version": 1, "id": "mine", "name": "Mine", "minAppVersion": "` + app + `", "icon": "` + icon + `",
		"meta": {"publisher": "Me", "version": "` + version + `"}, "mode": "dark",
		"colors": {"ground": "#101010", "surface": "#181818", "raised": "#202020", "selected": "#303030", "border": "#333333",
			"text": "#eeeeee", "text-muted": "#aaaaaa", "accent": "#88aaff", "accent-ink": "#000000",
			"success": "#66cc66", "warning": "#ffaa44", "danger": "#ff6666", "info": "#66aaff"}}`
}

func TestCheckSaysWhatAFileWouldReplace(t *testing.T) {
	s := service(t)
	if got, err := s.Check(theme("1.0.0", "1.0.0", "")); err != nil || got.Taken {
		t.Errorf("got %+v, %v", got, err)
	}
	// Its icon is a path, which a file alone cannot give, so there is none.
	if got, err := s.InstallFile(t.Context(), theme("1.0.0", "1.0.0", "icon.png")); err != nil || got.Icon != "" {
		t.Errorf("got %+v, %v", got, err)
	}
	if got, err := s.Check(theme("2.0.0", "1.0.0", "")); err != nil || !got.Taken || got.Replaces != "1.0.0" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestAnIconThatCannotBeHadDoesNotStopAnInstall(t *testing.T) {
	down := httptest.NewTLSServer(nil)
	down.Close()
	got, err := service(t).InstallFile(t.Context(), theme("1.0.0", "1.0.0", down.URL+"/icon.png"))
	if err != nil || got.ID != "mine" || got.Icon != "" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestRefusesAFileForANewerWayfare(t *testing.T) {
	s := service(t)
	text := theme("1.0.0", "1.3.0", "")
	if _, err := s.Check(text); err == nil || !strings.Contains(err.Error(), "needs Wayfare 1.3.0") {
		t.Errorf("got %v", err)
	}
	if _, err := s.InstallFile(t.Context(), text); err == nil {
		t.Error("it was installed")
	}
}
