// Package diskfile keeps the app's files in folders that only the user can
// read, and writes each file whole, so that a crash never leaves half a file.
// It knows nothing about the app.
package diskfile

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
)

// OpenFolder opens dir, creating it if it is missing, so that only the user
// can read it. Everything is then reached through the root, so that no name
// or link can lead outside it.
func OpenFolder(dir string) (*os.Root, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}

// Write replaces the file at name in one step: it is first written to a
// temporary file beside it, and then renamed over the old one.
func Write(root *os.Root, name string, data []byte) error {
	temp := name + ".tmp"
	if err := root.WriteFile(temp, data, 0o600); err != nil {
		return err
	}
	if err := root.Rename(temp, name); err != nil {
		return errors.Join(err, root.Remove(temp))
	}
	return nil
}

// SetAside gives a file that cannot be read another name, so that it is neither in
// the way nor written over: "session.json" becomes "session-unreadable.json", or a
// free name like it. It returns that name.
func SetAside(root *os.Root, name string) (string, error) {
	extension := path.Ext(name)
	free, err := FreeName(root, ".", strings.TrimSuffix(name, extension)+"-unreadable", extension)
	if err != nil {
		return "", err
	}
	if err := root.Rename(name, free+extension); err != nil {
		return "", fmt.Errorf("set aside %s: %w", name, err)
	}
	return free + extension, nil
}

// Fingerprint tells one content of a file from another: its SHA-256.
func Fingerprint(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
