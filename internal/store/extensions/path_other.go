//go:build !windows

package extensions

// On macOS and Linux the PATH is set in the file of the user's shell: see
// Profile.

func addToPath(string) (changed bool, err error) { return false, nil }

func removeFromPath(string) error { return nil }
