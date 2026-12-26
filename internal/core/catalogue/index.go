package catalogue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"wayfare/internal/core/fetch"
)

// published is where the catalogue is: the folder extensions/ of Wayfare's
// repository, as GitHub serves it.
const published = "https://raw.githubusercontent.com/aquilox-hq/wayfare/main/extensions"

// indexName is the entry file, which lists every extension.
const indexName = "index.json"

// maxIndex is the largest index that is read, in bytes.
const maxIndex = 2 << 20

// Index is the entry file of the catalogue.
type Index struct {
	Version    int     `json:"version"`
	Extensions []Entry `json:"extensions"`
}

// Entry is what the index says of an extension: enough to list it. All of it is
// copied from the extension's manifest.
type Entry struct {
	ID          string   `json:"id"`
	Type        Type     `json:"type"`
	Tags        []string `json:"tags"`
	Name        string   `json:"name"`
	Publisher   string   `json:"publisher"`
	Description string   `json:"description"`
	// Version is the extension's own, or empty for a tool.
	Version       string `json:"version,omitempty"`
	MinAppVersion string `json:"minAppVersion"`
	// Mode is dark or light, for a theme.
	Mode string `json:"mode,omitempty"`
	// Icon is a path in the extension's folder, or empty.
	Icon string `json:"icon,omitempty"`
}

// EntryOf is the entry of an extension. mode is empty for one that is not a theme.
func EntryOf(m Manifest, mode string) Entry {
	return Entry{
		ID: m.ID, Type: m.Type, Tags: m.Tags, Name: m.Name, Publisher: m.Meta.Publisher, Description: m.Meta.Description,
		Version: m.Meta.Version, MinAppVersion: m.MinAppVersion, Mode: mode, Icon: m.Icon,
	}
}

// check holds an entry to the rules of the manifest that it was made of.
func (e Entry) check() error {
	m := Manifest{
		Type: e.Type, Version: Format, ID: e.ID, Name: e.Name, MinAppVersion: e.MinAppVersion, Tags: e.Tags, Icon: e.Icon,
		Meta: Meta{Publisher: e.Publisher, Version: e.Version, Description: e.Description},
	}
	if m.Type != TypeTheme && m.Type != TypeTool {
		return fmt.Errorf("unknown type %q", m.Type)
	}
	if m.Icon != "" && !m.HasOwnIcon() {
		return errors.New("its icon is not in its folder")
	}
	return m.Check()
}

// Client reads the catalogue at an address.
type Client struct {
	Address string
}

// Entries downloads the index. An entry of a type that this app does not know, or
// that breaks a rule, is left out, so that one made for a newer app does not hide
// the others.
func (c Client) Entries(ctx context.Context) ([]Entry, error) {
	data, err := fetch.Get(ctx, c.Address+"/"+indexName, maxIndex)
	if errors.Is(err, fetch.ErrNotThere) {
		return nil, errors.New("it is not available right now; try again later")
	}
	if err != nil {
		return nil, err
	}
	var index Index
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("the list of extensions cannot be read: %w", err)
	}
	if index.Version != Format {
		return nil, errors.New("the list of extensions was made for another version of Wayfare")
	}
	entries := []Entry{}
	for _, entry := range index.Extensions {
		if entry.check() == nil {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

// File downloads a file of an extension's folder.
func (c Client) File(ctx context.Context, kind Type, id, name string, most int64) ([]byte, error) {
	return fetch.Get(ctx, c.FileAddress(kind, id, name), most)
}

// FileAddress is the address of a file in an extension's folder. Its parts were
// checked, so none needs escaping.
func (c Client) FileAddress(kind Type, id, name string) string {
	return c.Address + "/" + string(kind) + "/" + id + "/" + name
}
