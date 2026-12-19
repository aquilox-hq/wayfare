// Package bodies is the service that gives the screen the whole body of a
// response, kept in a file while its response is on screen.
package bodies

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"

	"wayfare/internal/store/bodies"
)

// Route is where the asset server serves the bodies that are shown as they
// are, such as images: Route + id.
const Route = "/bodies/"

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
	// The type is the server's, which the webview must not guess past, and what
	// is drawn may run nothing and load nothing.
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; sandbox")
	header.Set("Cache-Control", "no-store")
	// ServeContent answers range requests, which a PDF viewer may make.
	http.ServeContent(w, r, "", info.ModTime(), file)
}
