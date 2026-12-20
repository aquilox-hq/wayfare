package engine

import (
	"slices"
	"strings"
)

// Fill puts values in place of {{names}} everywhere a request has text, but not
// in the paths of files. A name with no value is left as written.
func Fill(r Request, values map[string]string) Request {
	r.URL = FillText(r.URL, values)
	r.Token = FillText(r.Token, values)
	r.Body = FillText(r.Body, values)
	// Basic and APIKey are copied, so that the request that was given keeps its names.
	if r.Basic != nil {
		basic := BasicAuth{FillText(r.Basic.Username, values), FillText(r.Basic.Password, values)}
		r.Basic = &basic
	}
	if r.APIKey != nil {
		key := APIKey{FillText(r.APIKey.Name, values), FillText(r.APIKey.Value, values), r.APIKey.In}
		r.APIKey = &key
	}
	if r.OAuth2 != nil {
		r.OAuth2 = &OAuth2{
			TokenURL:     FillText(r.OAuth2.TokenURL, values),
			ClientID:     FillText(r.OAuth2.ClientID, values),
			ClientSecret: FillText(r.OAuth2.ClientSecret, values),
			Scope:        FillText(r.OAuth2.Scope, values),
			In:           r.OAuth2.In,
		}
	}
	r.Headers = slices.Clone(r.Headers)
	for i, h := range r.Headers {
		r.Headers[i] = Header{FillText(h.Key, values), FillText(h.Value, values)}
	}
	r.Fields = slices.Clone(r.Fields)
	for i, f := range r.Fields {
		r.Fields[i].Key = FillText(f.Key, values)
		if !f.IsFile {
			r.Fields[i].Value = FillText(f.Value, values)
		}
	}
	return r
}

// FillText does the same for one string. A value put in is not searched for
// names again.
func FillText(text string, values map[string]string) string {
	return variable.ReplaceAllStringFunc(text, func(written string) string {
		if value, ok := values[strings.TrimSpace(written[2:len(written)-2])]; ok {
			return value
		}
		return written
	})
}
