// Package secrets encrypts the values that a file must not hold as plain text,
// with a key kept in a file of its own. So a file of values that is shared or
// copied alone gives nothing away. It does not guard against whoever can read
// the key's file too, such as a program that the user runs.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"wayfare/internal/store/diskfile"
)

// keySize is the length of the key in bytes, which makes the cipher AES-256.
const keySize = 32

// Key is the key in a file.
type Key struct {
	File string
}

// Encrypt returns a value in its encrypted form, as text. The key is made the
// first time that one is needed.
func (k Key) Encrypt(value string) (string, error) {
	key, err := k.read()
	if errors.Is(err, fs.ErrNotExist) {
		key, err = k.create()
	}
	if err != nil {
		return "", err
	}
	box, err := boxOf(key)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(box.Seal(nil, nil, []byte(value), nil)), nil
}

// Decrypt returns the value that Encrypt was given. It fails if the text was
// changed, or was encrypted with another key.
func (k Key) Decrypt(text string) (string, error) {
	key, err := k.read()
	if err != nil {
		return "", err
	}
	box, err := boxOf(key)
	if err != nil {
		return "", err
	}
	sealed, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return "", fmt.Errorf("read the encrypted value: %w", err)
	}
	value, err := box.Open(nil, nil, sealed, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt the value: %w", err)
	}
	return string(value), nil
}

// boxOf gives the cipher of a key. It puts a random nonce, a number used once,
// before each text it makes, so two equal values do not look the same.
func boxOf(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func (k Key) read() ([]byte, error) {
	text, err := os.ReadFile(k.File)
	if err != nil {
		return nil, fmt.Errorf("read the key of the secrets: %w", err)
	}
	key, err := base64.StdEncoding.DecodeString(string(text))
	if err != nil || len(key) != keySize {
		// It is never replaced, as the user may still have a good copy of it.
		return nil, fmt.Errorf("the key in %s is damaged: put back a copy of the file, or delete it and type the Secret values again", k.File)
	}
	return key, nil
}

// create makes a new key and its file. A file that is there is left alone, as
// all that was encrypted with its key would be lost.
func (k Key) create() ([]byte, error) {
	root, err := diskfile.OpenFolder(filepath.Dir(k.File))
	if err != nil {
		return nil, fmt.Errorf("open the folder of the key: %w", err)
	}
	defer root.Close()
	name := filepath.Base(k.File)
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return k.read() // Another copy of the app has just made it.
	}
	if err != nil {
		return nil, fmt.Errorf("make the key of the secrets: %w", err)
	}
	key := make([]byte, keySize)
	_, _ = rand.Read(key) // It never fails: it ends the program instead.
	_, err = file.WriteString(base64.StdEncoding.EncodeToString(key))
	// On the disk before anything is encrypted with it.
	if err = errors.Join(err, file.Sync(), file.Close()); err != nil {
		return nil, errors.Join(fmt.Errorf("write the key of the secrets: %w", err), root.Remove(name))
	}
	return key, nil
}
