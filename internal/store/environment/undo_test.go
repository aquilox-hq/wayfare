package environment

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/secrets"
)

func TestUndoInTakesOutOneChangeOnly(t *testing.T) {
	key := secrets.Key{File: filepath.Join(t.TempDir(), "secrets.key")}
	plain := func(name, value string) Variable { return Variable{Key: name, Value: value} }
	secret := func(name, value string) Variable { return Variable{Key: name, Value: value, Secret: true} }
	of := func(name string, variables ...Variable) Environment {
		return Environment{Name: name, Variables: variables}
	}
	guarded := of("Local", plain("a", "2"), secret("token", "new"))
	guarded.Protected = true

	for name, one := range map[string]struct {
		before, after, now, want Environment
		refused                  string
	}{
		"another variable since": {
			before: of("Local", plain("a", "1"), secret("token", "old")),
			after:  of("Local", plain("a", "2"), secret("token", "old")),
			now:    of("Local", plain("a", "2"), secret("token", "new"), plain("c", "3")),
			want:   of("Local", plain("a", "1"), secret("token", "new"), plain("c", "3")),
		},
		"a variable that was added": {
			before: of("Local"), after: of("Local", plain("a", "2")),
			now: of("Local", plain("a", "2"), plain("c", "3")), want: of("Local", plain("c", "3")),
		},
		"a variable that was removed": {
			before: of("Local", secret("a", "1"), plain("b", "1")), after: of("Local", plain("b", "1")),
			now: of("Local", plain("b", "2")), want: of("Local", secret("a", "1"), plain("b", "2")),
		},
		"a mark as secret": {
			before: of("Local", plain("a", "1")), after: of("Local", secret("a", "1")),
			now: of("Local", secret("a", "1"), plain("c", "3")), want: of("Local", plain("a", "1"), plain("c", "3")),
		},
		"two of one name": {
			before: of("Local", plain("a", "1"), plain("a", "2")), after: of("Local", plain("c", "3")),
			now: of("Local"), refused: "the variable c was changed since",
		},
		"a rename": {
			before: of("Local"), after: of("Near"), now: of("Near", plain("a", "1")), want: of("Local", plain("a", "1")),
		},
		"another name since": {
			before: of("Local"), after: of("Near"), now: of("Far"), refused: "renamed since",
		},
		"the same variable since": {
			before: of("Local", secret("token", "1")), after: of("Local", secret("token", "2")),
			now: of("Local", secret("token", "3")), refused: "the variable token was changed since",
		},
		"protected since": {
			before: of("Local", plain("a", "1"), secret("token", "old")), after: of("Local", plain("a", "2"), secret("token", "old")),
			now: guarded, refused: "protected since",
		},
	} {
		t.Run(name, func(t *testing.T) {
			// Encrypted anew each time, as each save does.
			file := func(e Environment) []byte {
				var err error
				if e.Variables, err = encrypted(e.Variables, key); err != nil {
					t.Fatal(err)
				}
				data, err := diskfile.EncodeYAML("environment", file{version, e})
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
			data, err := UndoIn(file(one.now), file(one.before), file(one.after), key)
			if one.refused != "" {
				if err == nil || !strings.Contains(err.Error(), one.refused) {
					t.Fatalf("got %v, want an error with %q", err, one.refused)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "value: old") || strings.Contains(string(data), "value: new") {
				t.Errorf("a Secret value is in plain text:\n%s", data)
			}
			got, err := decode(data)
			if err != nil {
				t.Fatal(err)
			}
			got.decrypt(key)
			if got.Name != one.want.Name || !slices.Equal(got.Variables, one.want.Variables) {
				t.Errorf("got %+v, want %+v", got, one.want)
			}
		})
	}
}
