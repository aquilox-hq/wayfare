package updates

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
)

// Channel is which versions of the app the user is offered.
type Channel string

// The channels.
const (
	// Stable offers full releases only.
	Stable Channel = "stable"
	// Beta offers betas too, and a full release when that is the newest.
	Beta Channel = "beta"
)

// Manifest is the file of a release that names its version and the signed files
// of it. The releases from before the app could update itself have none.
const Manifest = "update.json"

// offered is the tag of a version that a channel may offer: a full release, or a
// beta. Any other suffix, such as -alpha.1, is for nobody but those who made it.
var offered = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(?:-beta\.(\d+))?$`)

// release is what GitHub says of one, as far as it is needed.
type release struct {
	Tag    string `json:"tag_name"`
	Draft  bool   `json:"draft"`
	Assets []struct {
		Name    string `json:"name"`
		Address string `json:"browser_download_url"`
	} `json:"assets"`
}

// Newest reads GitHub's list of releases, and gives the address of the manifest
// of the newest one, betas included. It is empty if no release has a manifest.
//
// The versions are compared, as the list is not in their order: 1.0.1 may be
// released after 1.1.0-beta.1.
func Newest(list []byte) (string, error) {
	var releases []release
	if err := json.Unmarshal(list, &releases); err != nil {
		return "", fmt.Errorf("read the list of releases: %w", err)
	}
	var newest []int
	var address string
	for _, r := range releases {
		version := numbers(r.Tag)
		if r.Draft || version == nil || slices.Compare(version, newest) <= 0 {
			continue
		}
		for _, asset := range r.Assets {
			if asset.Name == Manifest {
				newest, address = version, asset.Address
			}
		}
	}
	return address, nil
}

// numbers are those of a tag, in the order that they count, or nil if no channel
// offers it. The last is the beta's; a full release is newer than all its betas.
func numbers(tag string) []int {
	parts := offered.FindStringSubmatch(tag)
	if parts == nil {
		return nil
	}
	if parts[4] == "" {
		parts[4] = strconv.Itoa(math.MaxInt)
	}
	version := make([]int, 0, 4)
	for _, part := range parts[1:] {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil // The number is too large to be a version.
		}
		version = append(version, n)
	}
	return version
}
