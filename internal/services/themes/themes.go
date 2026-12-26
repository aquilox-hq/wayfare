// Package themes is the service that lists, installs and removes themes, from the
// catalogue or from a file of the user's.
package themes

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"wayfare/internal/core/catalogue"
	"wayfare/internal/core/fetch"
	"wayfare/internal/core/themes"
	"wayfare/internal/services/files"
	store "wayfare/internal/store/themes"
)

// ThemeService keeps the installed themes, in a folder of the user's.
type ThemeService struct {
	catalogue catalogue.Client
	store     store.Store
	mu        sync.Mutex // It guards the files, and is not held during a download.
}

// New makes the service. dir is the folder of the themes, and app the version of
// the app, or empty if it is not a release.
func New(dir, app string) *ThemeService {
	return &ThemeService{catalogue: catalogue.Client{Address: catalogue.Address()}, store: store.Store{Dir: dir, App: app}}
}

// Opened is a theme of the catalogue, as its page shows it.
type Opened struct {
	Theme themes.Theme `json:"theme"`
	// Images are the addresses of its pictures.
	Images []string `json:"images"`
}

// Checked is a theme in a file that is not installed yet.
type Checked struct {
	Theme themes.Theme `json:"theme"`
	// Taken says that there is a theme with its ID, which it would replace.
	Taken bool `json:"taken"`
	// Replaces is the version of that theme, or empty if it cannot be read.
	Replaces string `json:"replaces"`
}

// List returns every installed theme. One that cannot be used says why.
func (s *ThemeService) List() ([]store.Installed, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.List()
}

// Open downloads a theme of the catalogue to show it, and installs nothing. If the
// call is cancelled it returns nothing, and no error, as the frontend has stopped
// listening.
func (s *ThemeService) Open(ctx context.Context, id string) (Opened, error) {
	data, err := s.download(ctx, id)
	if ctx.Err() != nil {
		return Opened{}, nil
	}
	if err != nil {
		return Opened{}, err
	}
	theme, err := themes.Read(data)
	if err != nil {
		return Opened{}, err
	}
	opened := Opened{Theme: theme, Images: []string{}}
	for _, image := range theme.Images {
		opened.Images = append(opened.Images, s.catalogue.FileAddress(catalogue.TypeTheme, id, image))
	}
	return opened, nil
}

// Install downloads a theme of the catalogue and puts it in the user's folder, over
// an earlier version.
func (s *ThemeService) Install(ctx context.Context, id string) (store.Installed, error) {
	data, err := s.download(ctx, id)
	if err != nil {
		return store.Installed{}, err
	}
	theme, err := s.store.Check(data)
	if err != nil {
		return store.Installed{}, err
	}
	if theme.ID != id {
		return store.Installed{}, fmt.Errorf("the catalogue has another theme there, %s", theme.ID)
	}
	var icon []byte
	if theme.HasOwnIcon() {
		// A theme works without its icon, so a failure does not stop it.
		icon, _ = s.catalogue.File(ctx, catalogue.TypeTheme, id, theme.Icon, catalogue.MaxIcon)
	}
	return s.write(ctx, data, icon)
}

// Choose asks the user for a theme file and returns its text, or nothing if none
// was chosen.
func (s *ThemeService) Choose() (string, error) {
	path, err := files.PickToOpen("Install a theme", files.ThemeFile)
	if err != nil || path == "" {
		return "", err
	}
	data, err := files.ReadImport(path)
	return string(data), err
}

// Check reads a theme from the text of a file, and says what installing it would
// replace. It writes nothing.
func (s *ThemeService) Check(text string) (Checked, error) {
	theme, err := s.store.Check([]byte(text))
	if err != nil {
		return Checked{}, err
	}
	installed, err := s.List()
	if err != nil {
		return Checked{}, err
	}
	checked := Checked{Theme: theme}
	for _, other := range installed {
		if other.ID == theme.ID {
			checked.Taken, checked.Replaces = true, other.Theme.Meta.Version
		}
	}
	return checked, nil
}

// InstallFile installs a theme from the text of a file, over one with its ID. An
// icon at an address is downloaded now, once, so that the screen never has to ask
// that server for it.
func (s *ThemeService) InstallFile(ctx context.Context, text string) (store.Installed, error) {
	theme, err := s.store.Check([]byte(text))
	if err != nil {
		return store.Installed{}, err
	}
	var icon []byte
	if strings.HasPrefix(theme.Icon, "https:") {
		// A theme works without its icon, so a failure does not stop it.
		icon, _ = fetch.Get(ctx, theme.Icon, catalogue.MaxIcon)
	}
	return s.write(ctx, []byte(text), icon)
}

// Remove deletes an installed theme.
func (s *ThemeService) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Remove(id)
}

// download gets the file of a theme in the catalogue.
func (s *ThemeService) download(ctx context.Context, id string) ([]byte, error) {
	if !catalogue.ValidID(id) {
		return nil, fmt.Errorf("%q is not a theme", id)
	}
	return s.catalogue.File(ctx, catalogue.TypeTheme, id, "theme.json", themes.MaxSize)
}

// write puts a theme in the user's folder, unless the call was cancelled meanwhile.
func (s *ThemeService) write(ctx context.Context, data, icon []byte) (store.Installed, error) {
	if err := ctx.Err(); err != nil {
		return store.Installed{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Install(data, icon)
}
