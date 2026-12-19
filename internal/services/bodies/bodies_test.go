package bodies

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wayfare/internal/store/bodies"
)

func serviceIn(t *testing.T) *BodyService {
	t.Helper()
	s := &BodyService{store: bodies.New(t.TempDir())}
	t.Cleanup(func() { _ = s.ServiceShutdown() })
	return s
}

func get(s *BodyService, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	// the asset server takes Route off the path
	s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestServesAPictureOrAPDF(t *testing.T) {
	s := serviceIn(t)
	for _, contentType := range []string{"image/png", "application/pdf", "image/jpeg; charset=binary"} {
		id, err := s.Keep(strings.NewReader("data"), contentType)
		if err != nil {
			t.Fatal(err)
		}
		w := get(s, "/"+id)
		if w.Code != http.StatusOK || w.Body.String() != "data" || w.Header().Get("Content-Type") != contentType {
			t.Errorf("%s: %d %q %q", contentType, w.Code, w.Body, w.Header().Get("Content-Type"))
		}
		policy := w.Header().Get("Content-Security-Policy")
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(policy, "default-src 'none'") {
			t.Errorf("%s: headers %v", contentType, w.Header())
		}
		// WebKit draws no PDF in a sandboxed document
		if sandboxed := strings.Contains(policy, "sandbox"); sandboxed != (contentType != "application/pdf") {
			t.Errorf("%s: policy %q", contentType, policy)
		}
	}
}

func TestServesNothingElse(t *testing.T) {
	s := serviceIn(t)
	for _, contentType := range []string{"text/html", "image/svg+xml", "application/json", ""} {
		id, _ := s.Keep(strings.NewReader("<script>"), contentType)
		if w := get(s, "/"+id); w.Code != http.StatusNotFound {
			t.Errorf("%q served: %d", contentType, w.Code)
		}
	}
	id, _ := s.Keep(strings.NewReader("x"), "image/png")
	s.Release(id)
	for _, path := range []string{"/" + id, "/", "/../../etc/passwd", "/nothing"} {
		if w := get(s, path); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}
