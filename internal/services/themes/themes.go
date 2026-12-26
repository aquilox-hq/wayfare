// Package themes is the service that lists, installs and removes themes.
package themes

import (
	"sync"

	store "wayfare/internal/store/themes"
)

// ThemeService keeps the installed themes, in a folder of the user's.
type ThemeService struct {
	store store.Store
	mu    sync.Mutex // It guards the files, and is not held during a download.
}

// New makes the service. dir is the folder of the themes, and app the version of
// the app, or empty if it is not a release.
func New(dir, app string) *ThemeService {
	return &ThemeService{store: store.Store{Dir: dir, App: app}}
}

// List returns every installed theme. One that cannot be used says why.
func (s *ThemeService) List() ([]store.Installed, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.List()
}
