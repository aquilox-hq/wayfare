// Package agents keeps what lets AI agents use the app through MCP: the setup
// of the server, and the files as they were before an agent changed them. It
// knows nothing about the app.
package agents

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/secrets"
)

const (
	// setupVersion is written in the file, so that a later format can be told apart.
	// Version 1 held one key, in `key`.
	setupVersion = 2
	// MaxKeys is how many keys there can be, such as one for each agent.
	MaxKeys = 3
	// MaxKeyName is how long the name of a key can be, in characters.
	MaxKeyName = 30
	// FirstKeyName is the name of the key that is made without asking for one.
	FirstKeyName = "Key 1"
	// DefaultPort is where the server listens until the user picks another. It is
	// below the ports that systems hand out by themselves.
	DefaultPort = 27431
)

// Setup is how the server is set up. It is a file of its own, not part of the
// settings, as the screen writes those whole and could put an old list of
// servers back.
type Setup struct {
	// Enabled says that the user wants the feature at all. The server runs only if
	// On is set too, which Load never gives without Enabled.
	Enabled bool `json:"enabled"`
	On      bool `json:"on"`
	// Started says that the server was turned on at least once.
	Started bool `json:"started"`
	Port    int  `json:"port"`
	// Keys are what agents send, each one of them, in the order they were made.
	Keys []Key `json:"keys"`
	// Listed says that Servers was filled, which happens once, when the feature is
	// first enabled.
	Listed bool `json:"listed"`
	// Servers are those that agents may send to: LocalServer, or a scheme and a
	// host, such as https://api.example.com.
	Servers []string `json:"servers"`
	// Asked are the servers that an agent was refused, for the user to allow.
	Asked []string `json:"asked"`
}

// Key is one key that lets an agent in.
type Key struct {
	// ID is its number, from 1 to MaxKeys. It stays the same while the key is kept.
	ID int `json:"id"`
	// Name is the user's own, such as that of the agent it is for.
	Name string `json:"name"`
	// Text is what the agent sends. The file holds it encrypted.
	Text string `json:"key"`
}

type setupFile struct {
	Version int `json:"version"`
	Setup
	// OnlyKey is the key of a file of version 1.
	OnlyKey string `json:"key,omitempty"`
}

// AddKey makes one more key, with a name that no other has and the lowest number
// that is free.
func (s *Setup) AddKey(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("give the key a name")
	}
	if utf8.RuneCountInString(name) > MaxKeyName {
		return fmt.Errorf("the name of a key can have %d characters at most", MaxKeyName)
	}
	if slices.ContainsFunc(s.Keys, func(k Key) bool { return strings.EqualFold(k.Name, name) }) {
		return fmt.Errorf("there is already a key named %q", name)
	}
	if len(s.Keys) >= MaxKeys {
		return fmt.Errorf("there can be %d keys at most; delete one first", MaxKeys)
	}
	id := 1
	for slices.ContainsFunc(s.Keys, func(k Key) bool { return k.ID == id }) {
		id++
	}
	s.Keys = append(s.Keys, Key{ID: id, Name: name, Text: newKey()})
	return nil
}

// SetupStore keeps the setup in a file.
type SetupStore struct {
	File string
	Lock secrets.Key // It encrypts the keys that agents send.
}

// newKey returns a random key of 256 bits or more, as text.
func newKey() string {
	return "wf_" + rand.Text() + rand.Text()
}

// Load returns the setup, or that of a server that was never turned on. A key
// that cannot be decrypted, as in a file from another computer, is left out.
func (s SetupStore) Load() (Setup, error) {
	f := setupFile{Setup: Setup{Port: DefaultPort}}
	data, err := os.ReadFile(s.File)
	if errors.Is(err, fs.ErrNotExist) {
		return tidy(f.Setup), nil
	}
	if err == nil {
		err = json.Unmarshal(data, &f)
	}
	if err == nil && f.Version != 1 && f.Version != setupVersion {
		err = fmt.Errorf("it is in version %d, which this app cannot read", f.Version)
	}
	if err != nil {
		return tidy(Setup{Port: DefaultPort}), fmt.Errorf("read the setup of the MCP server in %s: %w", s.File, err)
	}
	if f.OnlyKey != "" {
		f.Keys = []Key{{ID: 1, Name: FirstKeyName, Text: f.OnlyKey}}
	}
	encrypted := f.Keys
	f.Keys = nil
	for _, k := range encrypted {
		if k.Name == "" { // taken out of the file by hand
			k.Name = fmt.Sprintf("Key %d", k.ID)
		}
		if text, err := s.Lock.Decrypt(k.Text); err == nil {
			f.Keys = append(f.Keys, Key{ID: k.ID, Name: k.Name, Text: text})
		}
	}
	return tidy(f.Setup), nil
}

// tidy gives lists that are never nil, as the screen reads them, and a server that
// is off if the feature is disabled, whatever the file says.
func tidy(s Setup) Setup {
	s.On = s.On && s.Enabled
	if s.Servers == nil {
		s.Servers = []string{}
	}
	if s.Asked == nil {
		s.Asked = []string{}
	}
	return s
}

// Save writes the setup, with its keys encrypted.
func (s SetupStore) Save(setup Setup) error {
	encrypted := make([]Key, 0, len(setup.Keys))
	for _, k := range setup.Keys {
		text, err := s.Lock.Encrypt(k.Text)
		if err != nil {
			return fmt.Errorf("encrypt a key of the MCP server: %w", err)
		}
		encrypted = append(encrypted, Key{ID: k.ID, Name: k.Name, Text: text})
	}
	setup.Keys = encrypted
	data, err := json.MarshalIndent(setupFile{Version: setupVersion, Setup: setup}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the setup of the MCP server: %w", err)
	}
	root, err := diskfile.OpenFolder(filepath.Dir(s.File))
	if err != nil {
		return fmt.Errorf("open the folder of the MCP server's setup: %w", err)
	}
	defer root.Close()
	if err := diskfile.Write(root, filepath.Base(s.File), data); err != nil {
		return fmt.Errorf("write the setup of the MCP server: %w", err)
	}
	return nil
}
