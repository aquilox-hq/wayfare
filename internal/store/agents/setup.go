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

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/secrets"
)

const (
	// version is written in every file, so that a later format can be told apart.
	version = 1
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
	// Key is what an agent must send. The file holds it encrypted.
	Key string `json:"key"`
	// Listed says that Servers was filled, which happens once, when the feature is
	// first enabled.
	Listed bool `json:"listed"`
	// Servers are those that agents may send to: LocalServer, or a scheme and a
	// host, such as https://api.example.com.
	Servers []string `json:"servers"`
	// Asked are the servers that an agent was refused, for the user to allow.
	Asked []string `json:"asked"`
}

type setupFile struct {
	Version int `json:"version"`
	Setup
}

// SetupStore keeps the setup in a file.
type SetupStore struct {
	File string
	Lock secrets.Key // It encrypts the key that agents send.
}

// NewKey returns a random key of 256 bits or more, as text.
func NewKey() string {
	return "wf_" + rand.Text() + rand.Text()
}

// Load returns the setup, or that of a server that was never turned on. If the
// key cannot be decrypted, as with a file from another computer, Key is empty.
func (s SetupStore) Load() (Setup, error) {
	f := setupFile{Setup: Setup{Port: DefaultPort}}
	data, err := os.ReadFile(s.File)
	if errors.Is(err, fs.ErrNotExist) {
		return tidy(f.Setup), nil
	}
	if err == nil {
		err = json.Unmarshal(data, &f)
	}
	if err == nil && f.Version != version {
		err = fmt.Errorf("it is in version %d, which this app cannot read", f.Version)
	}
	if err != nil {
		return tidy(Setup{Port: DefaultPort}), fmt.Errorf("read the setup of the MCP server in %s: %w", s.File, err)
	}
	if f.Key != "" {
		if f.Key, err = s.Lock.Decrypt(f.Key); err != nil {
			f.Key = ""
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

// Save writes the setup, with its key encrypted.
func (s SetupStore) Save(setup Setup) error {
	if setup.Key != "" {
		text, err := s.Lock.Encrypt(setup.Key)
		if err != nil {
			return fmt.Errorf("encrypt the key of the MCP server: %w", err)
		}
		setup.Key = text
	}
	data, err := json.MarshalIndent(setupFile{version, setup}, "", "  ")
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
