package extensions

import "strings"

// The PATH of Windows is a list of folders set apart by semicolons. These work
// on its text, so that they can be tested on every system.

// sameFolder compares two entries as Windows does: in any case, with or without
// quotes or a backslash at the end.
func sameFolder(a, b string) bool {
	plain := func(s string) string {
		return strings.TrimRight(strings.Trim(strings.TrimSpace(s), `"`), `\`)
	}
	return strings.EqualFold(plain(a), plain(b))
}

// withFolder adds a folder at the end, and says whether it was not there yet.
func withFolder(list, folder string) (string, bool) {
	for _, entry := range strings.Split(list, ";") {
		if sameFolder(entry, folder) {
			return list, false
		}
	}
	if list == "" || strings.HasSuffix(list, ";") {
		return list + folder, true
	}
	return list + ";" + folder, true
}

// withoutFolder takes a folder out, and leaves the other entries as they are.
func withoutFolder(list, folder string) string {
	var kept []string
	for _, entry := range strings.Split(list, ";") {
		if !sameFolder(entry, folder) {
			kept = append(kept, entry)
		}
	}
	return strings.Join(kept, ";")
}
