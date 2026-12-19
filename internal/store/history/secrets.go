package history

import (
	"net/url"
	"slices"
	"strings"
	"unicode"

	"wayfare/internal/store/storage"
)

// secretWords are the words that, found in the name of a header, a query
// parameter or a form field, say that its value is a secret.
var secretWords = []string{
	"apikey", "auth", "authorization", "cookie", "credential", "credentials",
	"key", "passwd", "password", "secret", "session", "signature", "token",
}

// isSecretName says whether a name is made with a secret word. The name is
// split into words first, so that "X-Api-Key", "api_key", "apiKey" and
// "X-Access-Token" are secrets, but "keyword" and "author" are not.
func isSecretName(name string) bool {
	for _, word := range wordsOf(name) {
		if slices.Contains(secretWords, word) {
			return true
		}
	}
	return false
}

// wordsOf splits a name into lower-case words, at anything that is not a
// letter or a digit, and where a lower-case letter is followed by a capital.
func wordsOf(name string) []string {
	var words []string
	var word strings.Builder
	end := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	previous := ' '
	for _, r := range name {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			end()
		case unicode.IsUpper(r) && unicode.IsLower(previous):
			end()
			word.WriteRune(unicode.ToLower(r))
		default:
			word.WriteRune(unicode.ToLower(r))
		}
		previous = r
	}
	end()
	return words
}

// keepsValue says whether a value may be written beside a secret name. Such a
// value is empty, or only names variables.
func keepsValue(value string) bool {
	return value == "" || onlyVariables.MatchString(value)
}

// withoutSecretQuery empties the values of the secret parameters in a URL's
// query. The URL is not parsed whole, as it may hold {{variables}} anywhere;
// only the text between "?" and "#" is changed.
func withoutSecretQuery(address string) string {
	// A "?" after the "#" is part of the fragment, not the query.
	end := len(address)
	if hash := strings.Index(address, "#"); hash >= 0 {
		end = hash
	}
	start := strings.Index(address[:end], "?")
	if start < 0 {
		return address
	}
	pairs := strings.Split(address[start+1:end], "&")
	for i, pair := range pairs {
		name, value, found := strings.Cut(pair, "=")
		if !found {
			continue
		}
		// A name that the URL escapes, such as api%5Fkey, is read as it is meant.
		if unescaped, err := url.QueryUnescape(name); err == nil {
			name = unescaped
		}
		if isSecretName(name) && !keepsValue(value) {
			pairs[i] = pair[:len(pair)-len(value)]
		}
	}
	return address[:start+1] + strings.Join(pairs, "&") + address[end:]
}

// withoutSecretRows empties the values of the secret rows of a table, and
// switches them off, so that they are not sent empty. A file to upload is
// not a secret. rows is not changed: a copy is returned.
func withoutSecretRows(rows []storage.Row) []storage.Row {
	rows = slices.Clone(rows)
	for i, row := range rows {
		if !row.File && isSecretName(row.Key) && !keepsValue(row.Value) {
			rows[i].Value = ""
			rows[i].Off = true
		}
	}
	return rows
}
