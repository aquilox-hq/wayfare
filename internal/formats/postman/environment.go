package postman

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"wayfare/internal/store/environment"
)

// environmentFile is an exported environment, which Postman keeps apart from
// collections.
type environmentFile struct {
	Name   string             `json:"name"`
	Values []environmentValue `json:"values"`
	Scope  string             `json:"_postman_variable_scope"`
}

// environmentValue is one variable of an exported environment.
type environmentValue struct {
	Key     string `json:"key"`
	Value   any    `json:"value"`
	Type    string `json:"type"`
	Enabled *bool  `json:"enabled"` // A variable is on when this is not given.
}

// EncodeEnvironment writes an environment as Postman exports one. Every value
// is written, keys and passwords included, except those marked secret: they
// are written as type "secret", with no value.
func EncodeEnvironment(e environment.Environment) ([]byte, error) {
	f := environmentFile{Name: e.Name, Values: []environmentValue{}, Scope: "environment"}
	for _, v := range e.Variables {
		on := !v.Off
		value := environmentValue{Key: v.Key, Value: v.Value, Type: "default", Enabled: &on}
		if v.Secret {
			value.Value, value.Type = "", "secret"
		}
		f.Values = append(f.Values, value)
	}
	return json.MarshalIndent(f, "", "\t")
}

// DecodeEnvironment reads a Postman environment. The file is untrusted. What it
// returns has no ID, as it is not saved yet.
func DecodeEnvironment(data []byte) (environment.Environment, error) {
	var f environmentFile
	if err := json.Unmarshal(data, &f); err != nil || f.Values == nil {
		return environment.Environment{}, errors.New("not a Postman environment")
	}
	e := environment.Environment{Name: strings.TrimSpace(f.Name), Variables: []environment.Variable{}}
	for _, v := range f.Values {
		var value string
		switch given := v.Value.(type) {
		case nil:
		case string:
			value = given
		default:
			// The value is a number, or similar, written without quotes.
			text, err := json.Marshal(given)
			if err != nil {
				return environment.Environment{}, fmt.Errorf("read the value of %q: %w", v.Key, err)
			}
			value = string(text)
		}
		e.Variables = append(e.Variables, environment.Variable{Key: v.Key, Value: value, Off: v.Enabled != nil && !*v.Enabled, Secret: v.Type == "secret"})
	}
	return e, nil
}
