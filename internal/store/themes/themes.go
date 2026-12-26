// Package themes keeps the installed themes, each in a folder of its own named by
// its ID: its file as it was given, and its icon. The user may also put a folder
// there by hand. It knows nothing about the app.
package themes

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"

	"wayfare/internal/core/catalogue"
	"wayfare/internal/core/themes"
	"wayfare/internal/store/diskfile"
)

// file is the name of the theme's file in its folder.
const file = "theme.json"

// iconName is the name of an icon that came from an address, without its ending.
const iconName = "icon"

// Installed is a theme on this computer.
type Installed struct {
	// ID is the name of its folder.
	ID string `json:"id"`
	// Theme is empty when Problem says something.
	Theme themes.Theme `json:"theme"`
	// Icon is the picture itself, as a data: address, or empty.
	Icon string `json:"icon"`
	// Path is where its folder is.
	Path string `json:"path"`
	// Problem says why the theme cannot be used, or is empty.
	Problem string `json:"problem"`
}

// Store keeps the themes in the folder Dir.
type Store struct {
	Dir string
	// App is the version of the app, or empty if it is not a release.
	App string
}

// List returns every theme, by the name of its folder. One that cannot be used is
// in it too, with the reason. A folder with no theme file is not a theme.
func (s Store) List() ([]Installed, error) {
	list := []Installed{}
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return list, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the themes: %w", err)
	}
	root, err := os.OpenRoot(s.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the themes folder: %w", err)
	}
	defer root.Close()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		installed, err := s.read(root, entry.Name())
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			installed = Installed{ID: entry.Name(), Path: filepath.Join(s.Dir, entry.Name()), Problem: err.Error()}
		}
		list = append(list, installed)
	}
	return list, nil
}

// read reads the theme in a folder. The error is fs.ErrNotExist if it holds none.
func (s Store) read(root *os.Root, id string) (Installed, error) {
	data, err := readAtMost(root, path.Join(id, file), themes.MaxSize)
	if err != nil {
		return Installed{}, err
	}
	theme, err := s.Check(data)
	if err != nil {
		return Installed{}, err
	}
	if theme.ID != id {
		return Installed{}, fmt.Errorf("its folder must have the name of its id, %s", theme.ID)
	}
	return Installed{ID: id, Theme: theme, Icon: readIcon(root, theme), Path: filepath.Join(s.Dir, id)}, nil
}

// Check reads a theme and refuses one that this app cannot use.
func (s Store) Check(data []byte) (themes.Theme, error) {
	theme, err := themes.Read(data)
	if err != nil {
		return themes.Theme{}, err
	}
	if version := theme.NeedsNewer(s.App); version != "" {
		return themes.Theme{}, fmt.Errorf("it needs Wayfare %s or later", version)
	}
	return theme, nil
}

// Install checks a theme and writes it to its folder, over an earlier one. icon may
// be empty. The theme's file is written last, so that a theme that is there is
// whole.
func (s Store) Install(data, icon []byte) (Installed, error) {
	theme, err := s.Check(data)
	if err != nil {
		return Installed{}, err
	}
	if diskfile.Reserved(theme.ID) {
		return Installed{}, fmt.Errorf("its id, %s, is a name that Windows keeps for itself", theme.ID)
	}
	root, err := diskfile.OpenFolder(s.Dir)
	if err != nil {
		return Installed{}, fmt.Errorf("open the themes folder: %w", err)
	}
	defer root.Close()
	if err := root.MkdirAll(theme.ID, 0o700); err != nil {
		return Installed{}, fmt.Errorf("make the theme's folder: %w", err)
	}
	if err := writeIcon(root, theme, icon); err != nil {
		return Installed{}, fmt.Errorf("write the theme's icon: %w", err)
	}
	if err := diskfile.Write(root, path.Join(theme.ID, file), data); err != nil {
		return Installed{}, fmt.Errorf("write the theme: %w", err)
	}
	return s.read(root, theme.ID)
}

// Remove deletes a theme's folder with all that is in it. One that is already gone
// is not an error.
func (s Store) Remove(id string) error {
	root, err := os.OpenRoot(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open the themes folder: %w", err)
	}
	defer root.Close()
	// A folder made by hand may have any name, but only one in Dir itself is a theme.
	if id == "." || !filepath.IsLocal(id) || filepath.Base(id) != id {
		return fmt.Errorf("%q is not a theme", id)
	}
	if err := root.RemoveAll(id); err != nil {
		return fmt.Errorf("delete the theme: %w", err)
	}
	return nil
}

// iconPaths are where a theme's icon may be: where the theme says, or, for one
// that came from an address, under a name of ours.
func iconPaths(theme themes.Theme) []string {
	if theme.HasOwnIcon() {
		return []string{path.Join(theme.ID, theme.Icon)}
	}
	return []string{path.Join(theme.ID, iconName+".png"), path.Join(theme.ID, iconName+".webp")}
}

// writeIcon puts the icon in the theme's folder, in place of an earlier one.
func writeIcon(root *os.Root, theme themes.Theme, icon []byte) error {
	places := iconPaths(theme)
	for _, old := range places {
		if err := root.Remove(old); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	extension := catalogue.IconExtension(icon)
	if extension == "" || len(icon) > catalogue.MaxIcon {
		return nil // A theme works without its icon.
	}
	place := places[0]
	if !theme.HasOwnIcon() {
		place = path.Join(theme.ID, iconName+extension)
	}
	if err := root.MkdirAll(path.Dir(place), 0o700); err != nil {
		return err
	}
	return diskfile.Write(root, place, icon)
}

// readIcon returns the theme's icon as a data: address, or nothing if there is
// none that can be shown.
func readIcon(root *os.Root, theme themes.Theme) string {
	if theme.Icon == "" {
		return ""
	}
	for _, place := range iconPaths(theme) {
		data, err := readAtMost(root, place, catalogue.MaxIcon)
		if err == nil && catalogue.IconExtension(data) != "" {
			return "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
		}
	}
	return ""
}

// readAtMost reads a file, and refuses one that is larger than most bytes.
func readAtMost(root *os.Root, name string, most int64) ([]byte, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, most+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > most {
		return nil, fmt.Errorf("the file is larger than %d KB", most>>10)
	}
	return data, nil
}
