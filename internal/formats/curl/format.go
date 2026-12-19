package curl

import (
	"errors"
	"net/url"
	"strings"

	"wayfare/internal/core/engine"
)

// Format writes a request as a curl command that sends what the app would. The
// token is in it, so that it runs as it is. The cookies the app has stored are
// not in it.
func Format(r engine.Request) (string, error) {
	address := strings.TrimSpace(r.URL)
	if address == "" {
		return "", errors.New("enter a URL")
	}
	base, query, found := strings.Cut(address, "?")
	if found {
		address = base + "?" + engine.EscapeQuery(query)
	}

	var body []string
	contentType := ""
	switch r.Encoding {
	case engine.EncodingURL:
		pairs := make([]string, len(r.Fields))
		for i, f := range r.Fields {
			pairs[i] = url.QueryEscape(f.Key) + "=" + url.QueryEscape(f.Value)
		}
		if len(pairs) > 0 {
			body = append(body, "--data-raw "+quote(strings.Join(pairs, "&")))
			contentType = formType
		}
	case engine.EncodingMultipart:
		for _, f := range r.Fields {
			if f.IsFile {
				path := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(f.Value)
				body = append(body, "--form "+quote(f.Key+`=@"`+path+`"`))
			} else {
				body = append(body, "--form-string "+quote(f.Key+"="+f.Value))
			}
		}
	case engine.EncodingFile:
		if r.File == "" {
			return "", errors.New("choose a file to send")
		}
		body = append(body, "--data-binary "+quote("@"+r.File))
		contentType = engine.TypeOf(r.File)
	default:
		if r.Body != "" {
			body = append(body, "--data-raw "+quote(r.Body))
		}
	}

	lines := []string{"curl " + quote(address)}
	if strings.ContainsAny(address, "[]{}") {
		lines = append(lines, "--globoff") // Otherwise curl reads them as ranges.
	}
	// curl sends a GET by itself, or a POST if there is a body.
	usual := "GET"
	if len(body) > 0 {
		usual = "POST"
	}
	if r.Method != usual {
		lines = append(lines, "--request "+quote(r.Method))
	}
	if !r.NoRedirects {
		lines = append(lines, "--location")
	}
	if r.SkipVerify {
		lines = append(lines, "--insecure")
	}

	typed := false
	for _, h := range r.Headers {
		isType := strings.EqualFold(h.Key, "Content-Type")
		switch {
		case h.Key == "":
		case r.Token != "" && strings.EqualFold(h.Key, "Authorization"):
		case isType && r.Encoding == engine.EncodingMultipart: // curl makes its own Content-Type.
		case h.Value == "":
			lines = append(lines, "--header "+quote(h.Key+";"))
		default:
			lines = append(lines, "--header "+quote(h.Key+": "+h.Value))
		}
		typed = typed || isType
	}
	if r.Token != "" {
		lines = append(lines, "--header "+quote("Authorization: Bearer "+r.Token))
	}
	switch {
	case typed || len(body) == 0 || r.Encoding == engine.EncodingMultipart:
	case contentType == "":
		lines = append(lines, "--header 'Content-Type:'") // Otherwise curl calls it a form.
	case contentType != formType: // curl names the form type by itself.
		lines = append(lines, "--header "+quote("Content-Type: "+contentType))
	}
	return strings.Join(append(lines, body...), " \\\n  "), nil
}

// quote makes text a single argument, exactly as it is.
func quote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
