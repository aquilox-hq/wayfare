package agentrules

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

const (
	// Hidden stands in place of a secret in what an agent is given.
	Hidden = "[secret]"
	// shortest is the length of the shortest secret that is looked for. A shorter
	// one is found by chance in most texts, which would then be unreadable.
	shortest = 4
)

// codes are the characters that an address escapes.
var codes = regexp.MustCompile(`%[0-9A-F]{2}`)

// Mask takes known secrets out of texts.
type Mask struct{ replacer *strings.Replacer }

// NewMask makes a mask for secrets, in each form they are commonly sent in: as
// they are, in an address, in JSON and in Base64.
func NewMask(secrets []string) Mask {
	var forms []string
	for _, secret := range secrets {
		if len(secret) < shortest {
			continue
		}
		quoted, _ := json.Marshal(secret) // A string always can be.
		inJSON := strings.TrimSuffix(strings.TrimPrefix(string(quoted), `"`), `"`)
		// Go writes & < > as codes, others do not, and some write / as \/.
		plain := strings.NewReplacer(`\u0026`, "&", `\u003c`, "<", `\u003e`, ">").Replace(inJSON)
		forms = append(forms, secret, inJSON, plain, strings.ReplaceAll(plain, "/", `\/`))
		// An address escapes a space as + or %20, and a / or not at all, and some
		// servers give the codes back in small letters.
		query := url.QueryEscape(secret)
		for _, form := range []string{query, strings.ReplaceAll(query, "+", "%20"), url.PathEscape(secret), (&url.URL{Path: secret}).EscapedPath()} {
			forms = append(forms, form, codes.ReplaceAllStringFunc(form, strings.ToLower))
		}
		forms = append(forms,
			strings.TrimRight(base64.StdEncoding.EncodeToString([]byte(secret)), "="),
			strings.TrimRight(base64.URLEncoding.EncodeToString([]byte(secret)), "="))
	}
	// The longest first, so that no part of a secret is left when another secret
	// is the start of it.
	slices.SortFunc(forms, func(a, b string) int { return cmp.Or(len(b)-len(a), strings.Compare(a, b)) })
	pairs := make([]string, 0, 2*len(forms))
	for _, form := range slices.Compact(forms) {
		pairs = append(pairs, form, Hidden)
	}
	return Mask{strings.NewReplacer(pairs...)}
}

// Text returns a text with the secrets in it replaced by Hidden.
func (m Mask) Text(text string) string {
	if m.replacer == nil {
		return text
	}
	return m.replacer.Replace(text)
}
