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
