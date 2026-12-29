// Package curl reads and writes requests as curl commands, in the syntax of a
// POSIX shell. It knows nothing about the app.
package curl

import (
	"errors"
	"fmt"
	"mime"
	"net/url"
	"slices"
	"strings"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/storage"
)

// Command is what a curl command asks for. The request has no name. It holds
// the command's secrets, which saving it leaves out (storage.WithoutSecrets).
type Command struct {
	Request storage.Request `json:"request"`
	// Notes say what could not be imported.
	Notes []string `json:"notes"`
}

const formType = "application/x-www-form-urlencoded"

// methods are the methods the app offers.
var methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", engine.MethodQuery}

// long gives the long name of each short option.
var long = map[byte]string{
	'X': "--request", 'H': "--header", 'd': "--data", 'F': "--form", 'u': "--user",
	'A': "--user-agent", 'e': "--referer", 'b': "--cookie", 'G': "--get", 'I': "--head",
	'k': "--insecure", 'L': "--location", 's': "--silent", 'S': "--show-error",
	'v': "--verbose", 'i': "--include", 'f': "--fail", 'g': "--globoff",
	'o': "--output", 'T': "--upload-file", 'm': "--max-time", 'x': "--proxy",
	'E': "--cert", 'w': "--write-out", 'c': "--cookie-jar",
}

// ignored are the options that change nothing about the request, or that the
// app applies anyway.
var ignored = []string{
	"--location", "--silent", "--show-error", "--verbose", "--include", "--fail",
	"--globoff", "--compressed", "--no-progress-meter",
}

// leftOut are the options that are left out. Each takes a value, which is
// skipped with it.
var leftOut = []string{
	"--output", "--max-time", "--connect-timeout", "--proxy",
	"--cert", "--key", "--cacert", "--write-out", "--cookie-jar", "--retry", "--resolve",
}

// valued are the options that are read and that take a value.
var valued = []string{
	"--request", "--header", "--data", "--data-raw", "--data-binary", "--data-ascii",
	"--data-urlencode", "--json", "--form", "--form-string", "--user", "--user-agent",
	"--referer", "--cookie", "--url", "--upload-file",
}

type parser struct {
	command Command
	method  string
	address string
	headers []storage.Row
	data    []string
	form    []storage.Row
	get     bool
	json    bool
	upload  bool
	user    *engine.BasicAuth // user is what --user gave.
}

func (p *parser) note(format string, args ...any) {
	note := fmt.Sprintf(format, args...)
	if !slices.Contains(p.command.Notes, note) {
		p.command.Notes = append(p.command.Notes, note)
	}
}

// Parse reads a curl command. The files it names are never taken from it.
func Parse(text string) (Command, error) {
	// cmd.exe escapes with ^, which is read in a very different way, so such a
	// command is refused.
	if strings.Contains(text, `^"`) {
		return Command{}, errors.New(`this is a command for Windows cmd; copy it as "cURL (bash)" instead`)
	}
	words, err := split(strings.TrimPrefix(strings.TrimSpace(text), "$ "))
	if err != nil {
		return Command{}, err
	}
	if len(words) == 0 || words[0].text != "curl" && words[0].text != "curl.exe" {
		return Command{}, errors.New("this is not a curl command")
	}

	p := &parser{command: Command{Notes: []string{}}}
	if err := p.read(words[1:]); err != nil {
		return Command{}, err
	}
	return p.finish()
}

func (p *parser) read(words []word) error {
	for i := 0; i < len(words); i++ {
		w := words[i]
		if !w.quoted && slices.Contains([]string{"|", "||", "&&", "&", ";", ">", ">>", "<", "2>&1", "2>"}, w.text) {
			p.note("Everything from %q on was left out.", w.text)
			return nil
		}
		next := func(option string) (string, error) {
			if i++; i >= len(words) {
				return "", fmt.Errorf("%s has no value", option)
			}
			return words[i].text, nil
		}
		switch {
		case strings.HasPrefix(w.text, "--"):
			value := ""
			if slices.Contains(valued, w.text) || slices.Contains(leftOut, w.text) {
				v, err := next(w.text)
				if err != nil {
					return err
				}
				value = v
			}
			p.option(w.text, value)
		case len(w.text) > 1 && w.text[0] == '-':
			// -sSL is three options, and -XPOST is one option with its value.
			for at := 1; at < len(w.text); at++ {
				name, ok := long[w.text[at]]
				if !ok {
					p.note("-%c was left out.", w.text[at])
					continue
				}
				if !slices.Contains(valued, name) && !slices.Contains(leftOut, name) {
					p.option(name, "")
					continue
				}
				value := w.text[at+1:]
				if value == "" {
					v, err := next("-" + w.text[at:at+1])
					if err != nil {
						return err
					}
					value = v
				}
				p.option(name, value)
				break
			}
		default:
			p.setURL(w.text)
		}
	}
	return nil
}

func (p *parser) setURL(address string) {
	if p.address != "" {
		p.note("Only the first URL was used.")
		return
	}
	p.address = address
}

func (p *parser) option(name, value string) {
	switch name {
	case "--request":
		p.method = strings.ToUpper(value)
	case "--url":
		p.setURL(value)
	case "--header":
		p.header(value)
	case "--data", "--data-ascii", "--data-binary", "--data-raw":
		if name != "--data-raw" && strings.HasPrefix(value, "@") {
			p.note("The body is read from a file, which was not taken. Choose it in the Body tab.")
			return
		}
		p.data = append(p.data, value)
	case "--data-urlencode":
		p.urlencode(value)
	case "--json":
		if strings.HasPrefix(value, "@") {
			p.note("The body is read from a file, which was not taken. Choose it in the Body tab.")
			return
		}
		p.json = true
		p.data = append(p.data, value)
	case "--form", "--form-string":
		p.field(value, name == "--form-string")
	case "--user":
		name, password, _ := strings.Cut(value, ":")
		p.user = &engine.BasicAuth{Username: name, Password: password}
		if !strings.Contains(value, ":") {
			p.note("The command gives a user name and no password.")
		}
	case "--user-agent":
		p.add("User-Agent", value)
	case "--referer":
		p.add("Referer", value)
	case "--cookie":
		if !strings.Contains(value, "=") {
			p.note("Cookies are read from a file, which was not taken.")
			return
		}
		p.add("Cookie", value)
	case "--upload-file":
		p.upload = true
		p.note("The file to upload was not taken. Choose it in the Body tab.")
	case "--get":
		p.get = true
	case "--head":
		p.method = "HEAD"
	case "--insecure":
		p.note("--insecure was left out: certificate checks are turned off in Settings.")
	default:
		if !slices.Contains(ignored, name) {
			p.note("%s was left out.", name)
		}
	}
}

func (p *parser) add(key, value string) {
	p.headers = append(p.headers, storage.Row{Key: key, Value: value})
}

func (p *parser) header(line string) {
	if strings.HasPrefix(line, "@") {
		p.note("Headers are read from a file, which was not taken.")
		return
	}
	key, value, found := strings.Cut(line, ":")
	if !found {
		// "Name;" sends a header with no value.
		if key, ok := strings.CutSuffix(line, ";"); ok {
			p.add(key, "")
		}
		return
	}
	key, value = strings.TrimSpace(key), strings.TrimSpace(value)
	switch {
	case key == "", value == "": // "Name:" only stops curl from sending its own header.
	// If it is asked for by hand, a compressed body arrives still compressed. The
	// length is worked out from what is sent.
	case strings.EqualFold(key, "Accept-Encoding"), strings.EqualFold(key, "Content-Length"):
	default:
		p.add(key, value)
	}
}

func (p *parser) urlencode(value string) {
	at := strings.IndexAny(value, "=@")
	switch {
	case at >= 0 && value[at] == '@':
		p.note("The body is read from a file, which was not taken. Choose it in the Body tab.")
	case at < 0:
		p.data = append(p.data, url.QueryEscape(value))
	case at == 0:
		p.data = append(p.data, url.QueryEscape(value[1:]))
	default:
		p.data = append(p.data, value[:at]+"="+url.QueryEscape(value[at+1:]))
	}
}

func (p *parser) field(value string, literal bool) {
	key, content, found := strings.Cut(value, "=")
	if !found {
		p.note("A form field with no value was left out.")
		return
	}
	row := storage.Row{Key: key, Value: content}
	if !literal && (strings.HasPrefix(content, "@") || strings.HasPrefix(content, "<")) {
		// The field is switched off until the user chooses the file.
		row = storage.Row{Key: key, Off: true}
		p.note("Choose the file for the form field %q: it was not taken from the command.", key)
	}
	p.form = append(p.form, row)
}

func (p *parser) valueOf(header string) string {
	for _, h := range p.headers {
		if strings.EqualFold(h.Key, header) {
			return h.Value
		}
	}
	return ""
}

func (p *parser) finish() (Command, error) {
	if p.address == "" {
		return Command{}, errors.New("the command has no URL")
	}
	data := strings.Join(p.data, "&")
	hasData := len(p.data) > 0

	method := p.method
	switch {
	case method != "":
	case p.get:
		method = "GET"
	case p.upload:
		method = "PUT"
	case hasData || len(p.form) > 0:
		method = "POST"
	default:
		method = "GET"
	}
	if !slices.Contains(methods, method) {
		return Command{}, fmt.Errorf("%s requests cannot be sent yet", method)
	}

	if p.get && hasData {
		separator := "?"
		if strings.Contains(p.address, "?") {
			separator = "&"
		}
		p.address += separator + data
		hasData = false
	}

	body := storage.Body{Type: storage.BodyNone, Format: storage.RawText}
	switch {
	case len(p.form) > 0:
		body.Type = storage.BodyMultipart
		body.Multipart = p.form
		// The Content-Type that is sent is made with the body.
		p.headers = slices.DeleteFunc(p.headers, func(h storage.Row) bool { return strings.EqualFold(h.Key, "Content-Type") })
		if hasData {
			p.note("The command has both a form and other data; only the form was kept.")
		}
	case hasData:
		p.body(&body, data)
	case p.upload:
		body.Type = storage.BodyBinary // It has no file until the user chooses one.
	}

	request := storage.Request{Method: method, URL: p.address, Body: body, Auth: storage.AuthNone}
	secret := false
	request.Headers = slices.DeleteFunc(p.headers, func(h storage.Row) bool {
		if strings.EqualFold(h.Key, "Authorization") {
			if scheme, token, _ := strings.Cut(h.Value, " "); strings.EqualFold(scheme, "Bearer") {
				request.Auth, request.Bearer.Token = storage.AuthBearer, strings.TrimSpace(token)
				return true
			}
			secret = true
		}
		secret = secret || strings.EqualFold(h.Key, "Cookie")
		return false
	})
	// As in curl, an Authorization header of its own wins over --user.
	if p.user != nil && request.Auth == storage.AuthNone && p.valueOf("Authorization") == "" {
		request.Auth, request.Basic = storage.AuthBasic, *p.user
	}
	if secret {
		p.note("The Authorization or Cookie header is written to the file if you save this request.")
	}

	p.command.Request = request
	return p.command, nil
}

// body picks the kind of body that sends the data as curl would.
func (p *parser) body(body *storage.Body, data string) {
	given := p.valueOf("Content-Type")
	if p.json {
		if given == "" {
			given = "application/json"
			p.add("Content-Type", given)
		}
		if p.valueOf("Accept") == "" {
			p.add("Accept", "application/json")
		}
	}
	// This is the type curl sends when the command gives none.
	if given == "" {
		given = formType
		if rows, ok := formRows(data); ok {
			body.Type, body.Form = storage.BodyURLEncoded, rows
			return
		}
		p.add("Content-Type", given)
	}

	media, _, err := mime.ParseMediaType(given)
	if err != nil {
		media = given
	}
	body.Type, body.Text = storage.BodyRaw, data
	switch {
	case media == formType:
		if rows, ok := formRows(data); ok {
			body.Type, body.Form, body.Text = storage.BodyURLEncoded, rows, ""
		}
	case strings.HasSuffix(media, "json"):
		body.Type = storage.BodyJSON
	case strings.HasSuffix(media, "xml"):
		body.Format = storage.RawXML
	case media == "text/html":
		body.Format = storage.RawHTML
	case strings.HasSuffix(media, "javascript"):
		body.Format = storage.RawJavaScript
	}
}

// formRows reads name=value pairs, if the data is made of them.
func formRows(data string) ([]storage.Row, bool) {
	if strings.HasPrefix(data, "{") || strings.HasPrefix(data, "[") || strings.HasPrefix(data, "<") {
		return nil, false
	}
	var rows []storage.Row
	for pair := range strings.SplitSeq(data, "&") {
		key, value, found := strings.Cut(pair, "=")
		if !found || key == "" {
			return nil, false
		}
		k, err := url.QueryUnescape(key)
		if err != nil {
			return nil, false
		}
		v, err := url.QueryUnescape(value)
		if err != nil {
			return nil, false
		}
		rows = append(rows, storage.Row{Key: k, Value: v})
	}
	return rows, true
}
