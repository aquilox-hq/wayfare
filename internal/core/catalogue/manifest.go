// Package catalogue knows how an extension of Wayfare describes itself: the
// manifest that each one has, and the checks that every kind shares. It knows
// nothing about the app.
package catalogue

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Format is the version of the manifests that this app reads.
const Format = 1

// Limits of what a manifest holds, in characters or in items.
const (
	maxName        = 60
	maxDescription = 300
	maxAddress     = 500
	maxTags        = 10
	maxTag         = 30
	maxImages      = 5
)

// MaxIcon is the largest icon that is taken, in bytes.
const MaxIcon = 256 << 10

// Type is a kind of extension.
type Type string

// The kinds of extension.
const (
	TypeTheme Type = "theme"
	TypeTool  Type = "tool"
)

// Manifest is what an extension of any type says about itself.
type Manifest struct {
	Type Type `json:"type"`
	// Version is that of the format, not of the extension.
	Version int `json:"version"`
	// ID is also the name of the extension's folder.
	ID   string `json:"id"`
	Name string `json:"name"`
	// MinAppVersion is the oldest Wayfare that the extension works with.
	MinAppVersion string   `json:"minAppVersion"`
	Tags          []string `json:"tags"`
	// Icon is a path in the extension's folder or an https address, or empty.
	Icon string `json:"icon"`
	// Images are paths in the extension's folder.
	Images []string `json:"images"`
	Meta   Meta     `json:"meta"`
}

// Meta is what is only shown to the user. It is the file's own claim.
type Meta struct {
	Publisher string `json:"publisher"`
	// Version is the extension's own, such as 1.2.0.
	Version     string `json:"version"`
	Description string `json:"description"`
	License     string `json:"license"`
	// Homepage is an https address, or empty.
	Homepage string `json:"homepage"`
	// Released and Updated are dates, such as 2026-12-26, or empty.
	Released string `json:"released"`
	Updated  string `json:"updated"`
}

var idShape = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidID says whether an ID has the right shape: it becomes the name of a
// folder and is written into a style rule, so nothing else may be in it.
func ValidID(id string) bool {
	return len(id) <= maxName && idShape.MatchString(id)
}

// CheckFormat refuses a manifest of another type or format. It is looked at
// before the rest, as a newer format may have other rules.
func (m Manifest) CheckFormat(want Type) error {
	if m.Type != want {
		return fmt.Errorf("it is not a %s: its type is %q", want, m.Type)
	}
	if m.Version > Format {
		return errors.New("it was made for a newer version of Wayfare; update Wayfare to use it")
	}
	if m.Version != Format {
		return fmt.Errorf("its version must be %d", Format)
	}
	return nil
}

// Check refuses a manifest that breaks a rule, and says which. It does not ask
// whether this app is new enough, which NeedsNewer does.
func (m Manifest) Check() error {
	if !ValidID(m.ID) {
		return fmt.Errorf("its id must be made of a-z, 0-9 and single hyphens, up to %d characters", maxName)
	}
	for _, text := range []struct {
		field, value string
		most         int
		needed       bool
	}{
		{"name", m.Name, maxName, true},
		{"publisher", m.Meta.Publisher, maxName, true},
		{"description", m.Meta.Description, maxDescription, false},
		{"license", m.Meta.License, maxName, false},
	} {
		if text.needed && strings.TrimSpace(text.value) == "" {
			return fmt.Errorf("it has no %s", text.field)
		}
		if !plain(text.value, text.most) {
			return fmt.Errorf("its %s must be one line of up to %d characters", text.field, text.most)
		}
	}
	if _, ok := parseVersion(m.MinAppVersion); !ok {
		return errors.New("its minAppVersion must be three numbers, such as 1.2.0")
	}
	// Only a tool may leave it out: it is always of the app's own version.
	if _, ok := parseVersion(m.Meta.Version); !ok && (m.Type != TypeTool || m.Meta.Version != "") {
		return errors.New("its meta.version must be three numbers, such as 1.2.0")
	}
	if err := m.checkTags(); err != nil {
		return err
	}
	if err := m.checkPictures(); err != nil {
		return err
	}
	if m.Meta.Homepage != "" && !isHTTPS(m.Meta.Homepage) {
		return errors.New("its homepage must be an https address")
	}
	for field, date := range map[string]string{"released": m.Meta.Released, "updated": m.Meta.Updated} {
		if _, err := time.Parse(time.DateOnly, date); date != "" && err != nil {
			return fmt.Errorf("its %s must be a date such as 2026-12-26", field)
		}
	}
	return nil
}

func (m Manifest) checkTags() error {
	if len(m.Tags) > maxTags {
		return fmt.Errorf("it has more than %d tags", maxTags)
	}
	for _, tag := range m.Tags {
		if strings.TrimSpace(tag) == "" || !plain(tag, maxTag) {
			return fmt.Errorf("each tag must be a word of up to %d characters", maxTag)
		}
	}
	return nil
}

func (m Manifest) checkPictures() error {
	if m.Icon != "" && !isPicturePath(m.Icon) && !isHTTPS(m.Icon) {
		return errors.New("its icon must be a .png or .webp in its folder, or an https address")
	}
	if len(m.Images) > maxImages {
		return fmt.Errorf("it has more than %d images", maxImages)
	}
	for _, image := range m.Images {
		if !isPicturePath(image) {
			return errors.New("each image must be a .png or .webp in its folder")
		}
	}
	return nil
}

// HasOwnIcon says that the icon is a file in the extension's folder, rather than
// an address or missing.
func (m Manifest) HasOwnIcon() bool {
	return isPicturePath(m.Icon)
}

// IconExtension is the ending for the name of an icon's file, by its content,
// or empty if it is not a picture that is taken.
func IconExtension(data []byte) string {
	switch http.DetectContentType(data) {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	}
	return ""
}

// plain says that a text is a single line, not too long.
func plain(text string, most int) bool {
	return utf8.RuneCountInString(text) <= most && !strings.ContainsFunc(text, unicode.IsControl)
}

func isHTTPS(address string) bool {
	u, err := url.Parse(address)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && plain(address, maxAddress)
}

// pathShape holds only what means the same in an address and in a file name on
// every system.
var pathShape = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

// isPicturePath says that a path leads to a picture and stays in its folder.
func isPicturePath(name string) bool {
	extension := path.Ext(name)
	return (extension == ".png" || extension == ".webp") && pathShape.MatchString(name) && fs.ValidPath(name) && len(name) <= maxAddress
}
