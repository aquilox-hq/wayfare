//go:build !windows

package extensions

import "errors"

// On macOS and Linux the PATH is set in the file of the user's shell: see
// Profile.

func pathHolds(string) (bool, error) { return false, nil }

func addToPath(string) (changed bool, err error) {
	return false, errors.New("your shell is not one that Wayfare can set up")
}

func removeFromPath(string) error { return nil }
