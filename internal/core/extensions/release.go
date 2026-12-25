// Package extensions knows the parts of Wayfare that are installed apart from the
// app: which file each system downloads, and how to tell that it is the right
// one.
package extensions

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// releaseJSON is empty in the repository. As a release is built, the workflow
// puts in what .github/scripts/cli.sh wrote, so that each app knows the files of
// its own release. They are not read from the release page: whoever could change
// a file there could change its fingerprint too.
//
//go:embed release.json
var releaseJSON []byte

// File is a download of a release.
type File struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"` // SHA256 is the fingerprint of its content, in hex.
	Size   int64  `json:"size"`   // Size is in bytes.
}

// Release is what a release has to download.
type Release struct {
	// Tag is its version, such as v1.2.0, or empty in an app that was not built
	// for a release, which has nothing to download.
	Tag string `json:"tag"`
	// Files holds the command line tool for each system, by its GOOS/GOARCH.
	Files map[string]File `json:"files"`
}

// Current is the release that this app was built for.
func Current() (Release, error) {
	return decode(releaseJSON)
}

func decode(data []byte) (Release, error) {
	var r Release
	if err := json.Unmarshal(data, &r); err != nil {
		return Release{}, fmt.Errorf("read the release's files: %w", err)
	}
	return r, nil
}

// For returns the file of a system, and false if the release has none for it.
func (r Release) For(goos, goarch string) (File, bool) {
	file, ok := r.Files[goos+"/"+goarch]
	return file, ok
}
