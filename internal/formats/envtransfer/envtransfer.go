// Package envtransfer writes and reads an environment in the formats of other
// tools: Wayfare's own, Postman's (which Bruno and others also read) and Bruno's
// .bru file. It knows nothing about the app.
//
// What is read is untrusted. The value of a secret is never written: the
// formats that have a place for secrets receive the name alone.
package envtransfer

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"wayfare/internal/formats/postman"
	"wayfare/internal/store/environment"
)

// Format is a way of writing an environment.
type Format string

// The formats, named after the tools that write them.
const (
	Wayfare Format = "wayfare"
	Postman Format = "postman"
	Bruno   Format = "bruno"
)

// Formats are the formats that can be read and written, in the order in which
// they are shown.
var Formats = []Format{Wayfare, Postman, Bruno}

// Label is the name of the format, for the user.
func (f Format) Label() string {
	switch f {
	case Postman:
		return "Postman"
	case Bruno:
		return "Bruno"
	default:
		return "Wayfare"
	}
}

// Extension is what a file of the format ends in, with its dot.
func (f Format) Extension() string {
	if f == Bruno {
		return ".bru"
	}
	return ".json"
}

// Valid says that f is one of Formats.
func (f Format) Valid() bool {
	for _, known := range Formats {
		if f == known {
			return true
		}
	}
	return false
}

// MaxVariables is the most variables that are read from one environment.
const MaxVariables = 5000

// wayfareMark says that a JSON file is a Wayfare environment, and
// wayfareVersion says which form of it. A change to the form raises the
// version.
const (
	wayfareMark    = "wayfare-environment"
	wayfareVersion = 1
)

type wayfareFile struct {
	Format    string            `json:"format"`
	Version   int               `json:"version"`
	Name      string            `json:"name"`
	Variables []wayfareVariable `json:"variables"`
}

type wayfareVariable struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled,omitempty"`
	Secret   bool   `json:"secret,omitempty"`
}

// Encode writes an environment in a format.
func Encode(e environment.Environment, f Format) ([]byte, error) {
	switch f {
	case Wayfare:
		file := wayfareFile{Format: wayfareMark, Version: wayfareVersion, Name: e.Name, Variables: []wayfareVariable{}}
		for _, v := range e.Variables {
			out := wayfareVariable{Key: v.Key, Value: v.Value, Disabled: v.Off, Secret: v.Secret}
			if v.Secret {
				out.Value = ""
			}
			file.Variables = append(file.Variables, out)
		}
		return json.MarshalIndent(file, "", "\t")
	case Postman:
		return postman.EncodeEnvironment(e)
	case Bruno:
		return []byte(encodeBruno(e)), nil
	}
	return nil, fmt.Errorf("unknown format %q", f)
}

// Decode reads an environment written in a format. Bruno's format, whose files
// carry no name, takes name, and so does any file whose name is empty. What is
// returned has no ID, as it is not saved yet.
func Decode(data []byte, f Format, name string) (environment.Environment, error) {
	var (
		e   environment.Environment
		err error
	)
	if f == Wayfare || f == Postman {
		if err := checkJSON(data); err != nil {
			return environment.Environment{}, err
		}
	}
	switch f {
	case Wayfare:
		e, err = decodeWayfare(data)
	case Postman:
		e, err = postman.DecodeEnvironment(data)
	case Bruno:
		e, err = decodeBruno(string(data))
	default:
		return environment.Environment{}, fmt.Errorf("unknown format %q", f)
	}
	if err != nil {
		return environment.Environment{}, err
	}
	if len(e.Variables) > MaxVariables {
		return environment.Environment{}, fmt.Errorf("it has more than %d variables", MaxVariables)
	}
	if strings.TrimSpace(e.Name) == "" {
		e.Name = strings.TrimSpace(name)
	}
	return e, nil
}

// checkJSON says where the text stops being JSON, so that a stray or missing
// comma is reported as such, and not mistaken for a file of another kind.
func checkJSON(data []byte) error {
	var syntax *json.SyntaxError
	var anything any
	err := json.Unmarshal(data, &anything)
	if !errors.As(err, &syntax) {
		return nil // The text is valid JSON; the format decides whether it is the right kind.
	}
	// Offset counts the bytes read, with the bad one last, so the problem is at
	// Offset-1.
	at := min(max(int(syntax.Offset)-1, 0), len(data))
	line := 1 + strings.Count(string(data[:at]), "\n")
	start := strings.LastIndexByte(string(data[:at]), '\n') + 1
	end := len(data)
	if i := strings.IndexByte(string(data[at:]), '\n'); i >= 0 {
		end = at + i
	}
	shown := strings.TrimSpace(string(data[start:end]))
	if len(shown) > 80 {
		shown = shown[:80] + "…"
	}
	hint := ""
	if strings.ContainsAny(shown, "“”‘’") {
		hint = ". The line has a curly quote, which is not a JSON quote: use a straight \""
	}
	return fmt.Errorf("it is not valid JSON, at line %d (%s): %s%s", line, shown, syntax.Error(), hint)
}

func decodeWayfare(data []byte) (environment.Environment, error) {
	var file wayfareFile
	if err := json.Unmarshal(data, &file); err != nil || file.Format != wayfareMark {
		return environment.Environment{}, errors.New("not a Wayfare environment")
	}
	if file.Version > wayfareVersion {
		return environment.Environment{}, fmt.Errorf("it was written by a newer Wayfare (version %d)", file.Version)
	}
	e := environment.Environment{Name: strings.TrimSpace(file.Name), Variables: []environment.Variable{}}
	for _, v := range file.Variables {
		e.Variables = append(e.Variables, environment.Variable{Key: v.Key, Value: v.Value, Off: v.Disabled, Secret: v.Secret})
	}
	return e, nil
}
