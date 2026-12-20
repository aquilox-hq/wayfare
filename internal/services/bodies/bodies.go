// Package bodies is the service that gives the screen the whole body of a
// response, kept in a file while its response is on screen.
package bodies

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"

	"wayfare/internal/core/bodytools"
	"wayfare/internal/services/files"
	"wayfare/internal/store/bodies"
)

// Route is where the asset server serves the bodies that are shown as they
// are, such as images: Route + id.
const Route = "/bodies/"

// PageBytes is how much of a body one page holds when the screen reads the
// rest of it: more than a response holds at first (engine.PreviewBytes), so
// that the 32 MB the editor is given takes only a few calls.
const PageBytes = 4 << 20

// Page is a part of a body, as text.
type Page struct {
	Text string `json:"text"`
	// Next is where the next page starts. It is Size after the last one.
	Next int64 `json:"next"`
	Size int64 `json:"size"` // the size of the whole body, in bytes
}

// Copy is a body made from another, such as its JSON indented.
type Copy struct {
	ID   string `json:"id"`
	Size int64  `json:"size"`
}

// BodyService holds the kept bodies.
type BodyService struct {
	store *bodies.Store
}

// New makes the service, keeping its bodies in the system's temporary folder.
func New() *BodyService {
	return &BodyService{store: bodies.New(os.TempDir())}
}

// Keep keeps a body as it is read. It is for the requests service, which
// gives it to the engine.
//
//wails:ignore
func (s *BodyService) Keep(r io.Reader, contentType string) (string, error) {
	return s.store.Keep(r, contentType)
}

// Read gives the whole of a body, if it is no longer than limit bytes. It is
// for the requests service, which gives it to a script.
//
//wails:ignore
func (s *BodyService) Read(id string, limit int64) ([]byte, error) {
	return s.store.Read(id, limit)
}

// Page gives the page of a body that starts at offset. A page ends with a
// whole character, so its Next may be a few bytes short of a full page.
func (s *BodyService) Page(id string, offset int64) (Page, error) {
	data, size, err := s.store.ReadAt(id, offset, PageBytes)
	if err != nil {
		return Page{}, err
	}
	text := bodytools.WholeRunes(data)
	next := offset + int64(len(text))
	if len(text) == 0 {
		next = size // past the end
	}
	return Page{Text: string(text), Next: next, Size: size}, nil
}

// Pretty keeps a copy of a JSON body, indented, to be read in pages as the
// body is. The copy is released as the body is. JSON that is not valid gives
// an error that says where.
func (s *BodyService) Pretty(id string) (Copy, error) {
	body, err := s.store.Get(id)
	if err != nil {
		return Copy{}, err
	}
	file, err := s.store.Open(id)
	if err != nil {
		return Copy{}, err
	}
	defer file.Close()
	// The copy is written as it is made: Keep reads what Pretty writes.
	read, write := io.Pipe()
	go func() { _ = write.CloseWithError(bodytools.Pretty(file, write)) }()
	copyID, err := s.store.Keep(read, body.ContentType)
	_ = read.Close() // stops Pretty if Keep stopped first
	if err != nil {
		return Copy{}, err
	}
	kept, err := s.store.Get(copyID)
	if err != nil {
		return Copy{}, err
	}
	info, err := os.Stat(kept.Path)
	if err != nil {
		s.store.Release(copyID)
		return Copy{}, err
	}
	return Copy{ID: copyID, Size: info.Size()}, nil
}

// HexBytes is how much of a body one page of its hex view shows: about 10 MB
// of text, so that the 8 MB the screen reads at most (MAX_HEX) takes four calls.
const HexBytes = 2 << 20

// Hex gives a page of a body as a hex dump (bodytools.Hex), from offset, which
// is in bytes of the body; its Next is too.
func (s *BodyService) Hex(id string, offset int64) (Page, error) {
	data, size, err := s.store.ReadAt(id, offset, HexBytes)
	if err != nil {
		return Page{}, err
	}
	return Page{Text: bodytools.Hex(data, offset), Next: offset + int64(len(data)), Size: size}, nil
}

// MaxMatches is how many places Search gives at most.
const MaxMatches = 1000

// MaxFiltered is how long a filter's result may be, indented: what the
// editor is given at most, as with Load all (MAX_SHOWN).
const MaxFiltered = 32 << 20

// Found is what Search found: its places, and whether there are more.
type Found struct {
	Matches []bodytools.Match `json:"matches"`
	More    bool              `json:"more"`
}

// Search finds a text in a kept body, ignoring the case of A to Z, and gives
// the first MaxMatches places. A new search cancels the one before through ctx.
func (s *BodyService) Search(ctx context.Context, id, query string) (Found, error) {
	file, err := s.store.Open(id)
	if err != nil {
		return Found{}, err
	}
	defer file.Close()
	matches, more, err := bodytools.Search(ctx, file, query, MaxMatches)
	if err != nil {
		return Found{}, err
	}
	return Found{Matches: matches, More: more}, nil
}

// Filter gives the values a JSONPath picks in a kept JSON body, as one JSON
// array, indented.
func (s *BodyService) Filter(ctx context.Context, id, path string) (string, error) {
	file, err := s.store.Open(id)
	if err != nil {
		return "", err
	}
	defer file.Close()
	picked, err := bodytools.Query(ctx, file, path, MaxFiltered)
	if errors.Is(err, bodytools.ErrTooLong) {
		return "", tooLong()
	}
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := bodytools.Pretty(bytes.NewReader(picked), &limited{w: &out, left: MaxFiltered}); err != nil {
		if errors.Is(err, bodytools.ErrTooLong) {
			return "", tooLong()
		}
		return "", err
	}
	return out.String(), nil
}

func tooLong() error {
	return fmt.Errorf("what the path picks is over %d MB; narrow it, or save the body", MaxFiltered>>20)
}

// limited writes to w until left bytes are written, then fails with ErrTooLong.
type limited struct {
	w    io.Writer
	left int
}

func (l *limited) Write(p []byte) (int, error) {
	if len(p) > l.left {
		return 0, bodytools.ErrTooLong
	}
	l.left -= len(p)
	return l.w.Write(p)
}

// Save asks where to save a whole body, suggesting name and an extension for
// its type, and writes it there. It returns the path, or "" if none was chosen.
func (s *BodyService) Save(id, name string) (string, error) {
	body, err := s.store.Get(id)
	if err != nil {
		return "", err
	}
	kind := files.Kind{Label: "Response body", Extension: extension(body.ContentType)}
	path, err := files.PickToSave(name+kind.Extension, kind)
	if err != nil || path == "" {
		return "", err
	}
	file, err := s.store.Open(id)
	if err != nil {
		return "", err
	}
	defer file.Close()
	// A response may hold what is the user's alone, so a new file is theirs alone.
	return path, files.CopyExport(path, file, 0o600)
}

// extension is the usual one of a type of body, such as ".json", or "" if it
// has none.
func extension(contentType string) string {
	media, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	switch {
	case media == "application/json" || strings.HasSuffix(media, "+json"):
		return ".json"
	case media == "text/plain":
		return ".txt"
	case media == "image/jpeg":
		return ".jpg" // the list below starts with .jfif
	}
	if all, err := mime.ExtensionsByType(media); err == nil && len(all) > 0 {
		return all[0]
	}
	return ""
}

// Release removes a body that is no longer shown.
func (s *BodyService) Release(id string) {
	s.store.Release(id)
}

// ServiceShutdown removes every body as the app quits.
func (s *BodyService) ServiceShutdown() error {
	return s.store.Close()
}

// Shown says whether a type of body is drawn as it is, from Route: a picture,
// or a PDF in the webview's own viewer. SVG is a picture that can hold a
// script, so it is left out, whatever the page that draws it does.
func Shown(contentType string) bool {
	media, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return media == "application/pdf" || (strings.HasPrefix(media, "image/") && media != "image/svg+xml")
}

// policy is the Content-Security-Policy a body is served with: it may load
// nothing. A picture is also sandboxed. A PDF is not, as WebKit does not draw
// a PDF in a sandboxed document (checked in a WKWebView, 20 December 2026); it
// is drawn by the webview's own viewer, which runs no script of the file's.
func policy(contentType string) string {
	const none = "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'"
	if media, _, _ := mime.ParseMediaType(contentType); media == "application/pdf" {
		return none
	}
	return none + "; sandbox"
}

// ServeHTTP serves a kept body by its id, at Route + id, if it is a type that
// is drawn as it is. The id is only looked up: no path is ever taken from the
// request.
func (s *BodyService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "only GET", http.StatusMethodNotAllowed)
		return
	}
	body, err := s.store.Get(strings.TrimPrefix(r.URL.Path, "/"))
	if errors.Is(err, bodies.ErrGone) || (err == nil && !Shown(body.ContentType)) {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(body.Path)
	if err != nil {
		http.Error(w, "could not read the body", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, "could not read the body", http.StatusInternalServerError)
		return
	}
	header := w.Header()
	header.Set("Content-Type", body.ContentType)
	// The type is the server's, which the webview must not guess past, so a
	// PDF or a picture is never read as a page.
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", policy(body.ContentType))
	header.Set("Cache-Control", "no-store")
	// ServeContent answers range requests, which a PDF viewer may make. What it
	// writes is gathered and handed over in one piece: on macOS, Wails gives
	// each Write to WebKit as its own didReceiveData, from a goroutine, and a
	// picture written in ServeContent's 32 KB pieces was at times drawn from
	// only its first few (a 2.7 MB PNG showed its size, but black).
	whole := &oneWrite{ResponseWriter: w}
	http.ServeContent(whole, r, "", info.ModTime(), file)
	if whole.body.Len() > 0 {
		_, _ = w.Write(whole.body.Bytes()) // the webview has gone if this fails: nobody to tell
	}
}

// oneWrite keeps what is written to a response, to be written at the end in
// one piece; the status and headers go through as they are set.
type oneWrite struct {
	http.ResponseWriter
	body bytes.Buffer
}

func (o *oneWrite) Write(p []byte) (int, error) {
	return o.body.Write(p)
}
