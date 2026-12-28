package diskfile

import (
	"bytes"
	"fmt"
	"os"
	"slices"

	"go.yaml.in/yaml/v3"
)

// checkVersion refuses a file written in a version other than the one this
// app reads, as its format may differ. what names the file, such as "the
// history".
func checkVersion(what string, got, want int) error {
	if got != want {
		return fmt.Errorf("%s is in version %d, which this app cannot read", what, got)
	}
	return nil
}

// ReadYAML decodes a file that holds a "version" into v. older are the earlier
// versions that v can read too. A file of any other version is refused, as v may
// not read its format.
func ReadYAML(data []byte, version int, v any, older ...int) error {
	// The version is read on its own first, so that a file of another format
	// is refused because of its version, not because of a field that fails to
	// decode.
	var head struct {
		Version int `yaml:"version"`
	}
	if err := yaml.Unmarshal(data, &head); err != nil {
		return err
	}
	if !slices.Contains(older, head.Version) {
		if err := checkVersion("the file", head.Version, version); err != nil {
			return err
		}
	}
	return yaml.Unmarshal(data, v)
}

// EncodeYAML gives v as YAML, indented by two spaces. what names it in errors,
// such as "request".
func EncodeYAML(what string, v any) ([]byte, error) {
	var data bytes.Buffer
	encoder := yaml.NewEncoder(&data)
	encoder.SetIndent(2)
	if err := encoder.Encode(v); err != nil {
		return nil, fmt.Errorf("encode %s: %w", what, err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("encode %s: %w", what, err)
	}
	return data.Bytes(), nil
}

// WriteYAML encodes v as EncodeYAML does, and replaces the file at name with it
// whole.
func WriteYAML(root *os.Root, name, what string, v any) error {
	data, err := EncodeYAML(what, v)
	if err != nil {
		return err
	}
	if err := Write(root, name, data); err != nil {
		return fmt.Errorf("write %s: %w", what, err)
	}
	return nil
}
