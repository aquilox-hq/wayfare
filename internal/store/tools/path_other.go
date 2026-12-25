//go:build !windows

package tools

// On macOS and Linux the PATH is set in the files of the user's shell, which
// the app does not edit: the screen shows the line to add.

func addToPath(string) (changed bool, err error) { return false, nil }

func removeFromPath(string) error { return nil }
