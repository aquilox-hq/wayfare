package engine

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Encoding says what a request's body is made from.
type Encoding string

// The encodings of a body.
const (
	EncodingRaw       Encoding = "raw"        // Body is sent as it is written.
	EncodingURL       Encoding = "urlencoded" // Fields are sent as a URL-encoded form.
	EncodingMultipart Encoding = "multipart"  // Fields are sent as multipart/form-data.
	EncodingFile      Encoding = "file"       // The contents of File are sent.
)

// Field is one field of a form.
type Field struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	// IsFile says that Value is the path of a file to attach.
	IsFile bool `json:"isFile"`
}

const (
	formType    = "application/x-www-form-urlencoded"
	unknownType = "application/octet-stream"
)

// MaxUpload is the largest file that is sent, as a body or a form field. Files
// are read whole into memory, so that a redirect can send them again; a larger
// one could take more memory than the app has.
const MaxUpload = 100 << 20

// readUpload reads a file to send, refusing one larger than MaxUpload before
// reading any of it.
func readUpload(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > MaxUpload {
		return nil, fmt.Errorf("the file %s is larger than 100 MB, the most that can be sent", filepath.Base(path))
	}
	return os.ReadFile(path)
}

// encodeBody returns the body to send, nil for none, and the Content-Type that
// goes with it, empty if the request's headers decide. Files are read whole, so
// that a redirect can send them again.
func encodeBody(r Request) (io.Reader, string, error) {
	switch r.Encoding {
	case EncodingURL:
		if len(r.Fields) == 0 {
			return nil, "", nil
		}
		return strings.NewReader(FormBody(r.Fields)), formType, nil
	case EncodingMultipart:
		return encodeMultipart(r.Fields)
	case EncodingFile:
		if r.File == "" {
			return nil, "", fmt.Errorf("choose a file to send")
		}
		data, err := readUpload(r.File)
		if err != nil {
			return nil, "", fmt.Errorf("read body: %w", err)
		}
		return bytes.NewReader(data), TypeOf(r.File), nil
	default:
		if r.Body == "" {
			return nil, "", nil
		}
		return strings.NewReader(r.Body), "", nil
	}
}

// FormBody is a URL-encoded form of the fields, in their order. They are joined
// by hand, not with url.Values, which would sort them.
func FormBody(fields []Field) string {
	pairs := make([]string, len(fields))
	for i, f := range fields {
		pairs[i] = url.QueryEscape(f.Key) + "=" + url.QueryEscape(f.Value)
	}
	return strings.Join(pairs, "&")
}

func encodeMultipart(fields []Field) (io.Reader, string, error) {
	if len(fields) == 0 {
		return nil, "", nil
	}
	var buffer bytes.Buffer
	w := multipart.NewWriter(&buffer)
	for _, f := range fields {
		if !f.IsFile {
			if err := w.WriteField(f.Key, f.Value); err != nil {
				return nil, "", fmt.Errorf("field %q: %w", f.Key, err)
			}
			continue
		}
		data, err := readUpload(f.Value)
		if err != nil {
			return nil, "", fmt.Errorf("field %q: %w", f.Key, err)
		}
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", multipart.FileContentDisposition(f.Key, filepath.Base(f.Value)))
		header.Set("Content-Type", TypeOf(f.Value))
		part, err := w.CreatePart(header)
		if err != nil {
			return nil, "", fmt.Errorf("field %q: %w", f.Key, err)
		}
		if _, err := part.Write(data); err != nil {
			return nil, "", fmt.Errorf("field %q: %w", f.Key, err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("form: %w", err)
	}
	return &buffer, w.FormDataContentType(), nil
}

// TypeOf guesses a file's media type from its name.
func TypeOf(path string) string {
	if t := mime.TypeByExtension(filepath.Ext(path)); t != "" {
		return t
	}
	return unknownType
}
