// Package settings is the service that loads and saves the user's settings.
package settings

import (
	"sync"

	settingsfile "wayfare/internal/store/settings"
)

// SettingsService loads and saves the settings, kept in a JSON file on the
// user's machine.
type SettingsService struct {
	store settingsfile.Store
	mu    sync.Mutex // A save rewrites the file, so calls take turns.
}

// New makes the service, keeping the settings in a file.
func New(path string) *SettingsService {
	return &SettingsService{store: settingsfile.Store{Path: path}}
}

// Load returns the saved settings, or the defaults if none were saved yet.
func (s *SettingsService) Load() (settingsfile.Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Load()
}

// Save writes the settings, and replaces the file in one step so that a crash
// cannot leave half of it behind.
func (s *SettingsService) Save(settings settingsfile.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Save(settings)
}
