// Package extensions holds the parts of Wayfare that come inside the app and are
// installed apart from it. The command line tool is the only one.
package extensions

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Both files are empty in the repository. As a release is built,
// .github/scripts/cli.sh fills them for the system that the app is built for.
var (
	//go:embed version.txt
	version string
	//go:embed wayfare-cli.gz
	packed []byte
)

// Program is one that comes inside the app, packed.
type Program struct {
	// Version is the release's tag, such as v1.2.0, or empty in an app that was
	// not built for a release, which has no program.
	Version string
	Packed  []byte // Packed is the program, compressed with gzip.
}

// CommandLineTool is the wayfare-cli of this app's own version.
func CommandLineTool() Program {
	return Program{Version: strings.TrimSpace(version), Packed: packed}
}

// Unpack returns the program itself.
func (p Program) Unpack() ([]byte, error) {
	if p.Version == "" {
		return nil, errors.New("this build of Wayfare has no command line tool in it")
	}
	unzipped, err := gzip.NewReader(bytes.NewReader(p.Packed))
	if err != nil {
		return nil, fmt.Errorf("unpack the command line tool: %w", err)
	}
	program, err := io.ReadAll(unzipped)
	if err != nil {
		return nil, fmt.Errorf("unpack the command line tool: %w", err)
	}
	return program, nil
}
