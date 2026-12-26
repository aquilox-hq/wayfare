package catalogue

import (
	"slices"
	"strconv"
	"strings"
)

// NeedsNewer returns the version of Wayfare that the extension needs, when app is
// older than that, and otherwise nothing. app is a release's tag, or empty in a
// build that is not a release, which takes every extension.
func (m Manifest) NeedsNewer(app string) string {
	if app != "" && Newer(m.MinAppVersion, app) {
		return m.MinAppVersion
	}
	return ""
}

// Newer says whether version a is newer than b. Only the three numbers count, so
// 1.3.0-beta.1 is as new as 1.3.0: an extension can be tried in a beta. What is
// not a version is never newer, and nothing is newer than it.
func Newer(a, b string) bool {
	first, ok := parseVersion(a)
	if !ok {
		return false
	}
	b, _, _ = strings.Cut(strings.TrimPrefix(b, "v"), "-")
	second, ok := parseVersion(b)
	return ok && slices.Compare(first, second) > 0
}

// parseVersion reads three numbers with dots between them.
func parseVersion(version string) ([]int, bool) {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return nil, false
	}
	numbers := make([]int, len(parts))
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		// It is written back to refuse what Atoi also takes, such as "+1" and "01".
		if err != nil || n < 0 || strconv.Itoa(n) != part {
			return nil, false
		}
		numbers[i] = n
	}
	return numbers, true
}
