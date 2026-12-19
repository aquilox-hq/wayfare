package diskfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"unicode"
)

// MaxSlug is how many runes of a name go into a file name made from it.
const MaxSlug = 60

// Reserved says that Windows keeps the name for a device ("con", "com1"), so
// that no file or folder there can have it, whatever follows its first dot.
func Reserved(name string) bool {
	base, _, _ := strings.Cut(strings.ToLower(name), ".")
	switch base {
	case "con", "prn", "aux", "nul":
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) && unicode.IsDigit(rune(base[3]))
}

// Slug turns a name into a file name that every system can use: "List users!"
// becomes "list-users". A name with nothing usable in it gives fallback, and a
// name that Windows keeps has "-" and fallback added: "con" becomes
// "con-request".
func Slug(name, fallback string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsDigit(c) && !unicode.IsMark(c)
	})
	runes := []rune(strings.Join(words, "-"))
	s := strings.Trim(string(runes[:min(len(runes), MaxSlug)]), "-")
	switch {
	case s == "":
		return fallback
	case Reserved(s):
		return s + "-" + fallback
	}
	return s
}

// FreeName finds a name for a new file in dir that no file there has yet:
// base, then base-2, base-3, and so on. It returns the name without dir or
// extension. base should be made with Slug.
func FreeName(root *os.Root, dir, base, extension string) (string, error) {
	name := base
	for n := 2; ; n++ {
		at := path.Join(dir, name+extension)
		// Lstat is used so that a link counts as taken and is never written
		// through.
		_, err := root.Lstat(at)
		if errors.Is(err, fs.ErrNotExist) {
			return name, nil
		}
		if err != nil {
			return "", fmt.Errorf("check %s: %w", at, err)
		}
		name = base + "-" + strconv.Itoa(n)
	}
}
