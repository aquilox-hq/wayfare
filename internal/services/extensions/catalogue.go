package extensions

import (
	"context"

	"wayfare/internal/core/catalogue"
)

// Listed is an extension of the catalogue, as the list of them shows it.
type Listed struct {
	catalogue.Entry
	// IconAddress is where its icon is, or empty.
	IconAddress string `json:"iconAddress"`
	// Needs is the version of Wayfare that it needs, if this one is too old for it,
	// and otherwise empty.
	Needs string `json:"needs"`
}

// Catalogue downloads the list of extensions that can be installed. A tool that
// this app does not know is not in it, as the app could not install it. If the call
// is cancelled it returns nothing, and no error, as Install does.
func (s *ExtensionService) Catalogue(ctx context.Context) ([]Listed, error) {
	entries, err := s.catalogue.Entries(ctx)
	if ctx.Err() != nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	list := []Listed{}
	for _, entry := range entries {
		if entry.Type == catalogue.TypeTool && entry.ID != program {
			continue
		}
		listed := Listed{Entry: entry, Needs: catalogue.Manifest{MinAppVersion: entry.MinAppVersion}.NeedsNewer(s.release.Tag)}
		if entry.Icon != "" {
			listed.IconAddress = s.catalogue.FileAddress(entry.Type, entry.ID, entry.Icon)
		}
		list = append(list, listed)
	}
	return list, nil
}
