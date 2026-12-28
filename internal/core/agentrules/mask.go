package agentrules

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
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
		forms = append(forms, secret, url.QueryEscape(secret), url.PathEscape(secret), strings.Trim(string(quoted), `"`),
			strings.TrimRight(base64.StdEncoding.EncodeToString([]byte(secret)), "="),
			strings.TrimRight(base64.URLEncoding.EncodeToString([]byte(secret)), "="))
	}
	// The longest first, so that no part of a secret is left when another secret
	// is the start of it.
	slices.SortFunc(forms, func(a, b string) int { return len(b) - len(a) })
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
