package bodies

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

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

// writes counts the pieces a response is written in.
type writes struct {
	*httptest.ResponseRecorder
	count int
}

func (w *writes) Write(p []byte) (int, error) {
	w.count++
	return w.ResponseRecorder.Write(p)
}

func TestServesABodyInOnePiece(t *testing.T) {
	s := serviceIn(t)
	picture := strings.Repeat("p", 3<<20)
	id, _ := s.Keep(strings.NewReader(picture), "image/png")
	w := &writes{ResponseRecorder: httptest.NewRecorder()}
	s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+id, nil))
	if w.Code != http.StatusOK || w.Body.Len() != len(picture) || w.count != 1 {
		t.Errorf("%d, %d bytes in %d writes", w.Code, w.Body.Len(), w.count)
	}
	// a range, as a PDF viewer may ask for, is still answered
	part := httptest.NewRequest(http.MethodGet, "/"+id, nil)
	part.Header.Set("Range", "bytes=0-9")
	w = &writes{ResponseRecorder: httptest.NewRecorder()}
	s.ServeHTTP(w, part)
	if w.Code != http.StatusPartialContent || w.Body.Len() != 10 {
		t.Errorf("range: %d, %d bytes", w.Code, w.Body.Len())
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

func TestReadsABodyInPagesOfWholeCharacters(t *testing.T) {
	s := serviceIn(t)
	// "é" is two bytes, so a page of PageBytes would end inside one
	text := "a" + strings.Repeat("é", PageBytes)
	id, _ := s.Keep(strings.NewReader(text), "text/plain")
	var read strings.Builder
	offset := int64(0)
	for pages := 0; offset < int64(len(text)); pages++ {
		page, err := s.Read(id, FormRaw, offset)
		if err != nil || page.Size != int64(len(text)) || pages > 3 {
			t.Fatalf("page %d: %+v, %v", pages, page.Next, err)
		}
		if !utf8.ValidString(page.Text) {
			t.Fatalf("page %d splits a character", pages)
		}
		read.WriteString(page.Text)
		offset = page.Next
	}
	if read.String() != text {
		t.Error("the pages do not add up to the body")
	}
	if page, err := s.Read(id, FormRaw, offset); err != nil || page.Text != "" || page.Next != page.Size {
		t.Errorf("past the end: %+v, %v", page, err)
	}
}

func TestReadsABodyIndented(t *testing.T) {
	s := serviceIn(t)
	id, _ := s.Keep(strings.NewReader(`{"a":[1]}`), "application/json")
	page, err := s.Read(id, FormPretty, 0)
	if err != nil {
		t.Fatal(err)
	}
	if page.Text != "{\n  \"a\": [\n    1\n  ]\n}" || page.Size != int64(len(page.Text)) {
		t.Errorf("got %q, size %d", page.Text, page.Size)
	}
	bad, _ := s.Keep(strings.NewReader(`{"a":`), "application/json")
	if _, err := s.Read(bad, FormPretty, 0); err == nil || !strings.Contains(err.Error(), "ends before") {
		t.Errorf("not valid: %v", err)
	}
}

func TestRefusesAFormItDoesNotHave(t *testing.T) {
	s := serviceIn(t)
	id, _ := s.Keep(strings.NewReader("x"), "")
	if _, err := s.Read(id, "xml", 0); err == nil {
		t.Error("no error")
	}
}

func TestShowsABodyInHex(t *testing.T) {
	s := serviceIn(t)
	id, _ := s.Keep(strings.NewReader(strings.Repeat("\x00", HexBytes+20)), "application/octet-stream")
	first, err := s.Read(id, FormHex, 0)
	if err != nil || first.Next != HexBytes || first.Size != HexBytes+20 || strings.Count(first.Text, "\n") != HexBytes/16 {
		t.Fatalf("first page: next %d, size %d, %v", first.Next, first.Size, err)
	}
	last, _ := s.Read(id, FormHex, first.Next)
	if last.Next != HexBytes+20 || !strings.HasPrefix(last.Text, fmt.Sprintf("%08x  ", HexBytes)) {
		t.Errorf("last page: next %d, %q", last.Next, last.Text[:20])
	}
}

func TestFiltersAKeptBody(t *testing.T) {
	s := serviceIn(t)
	id, _ := s.Keep(strings.NewReader(`{"items":[{"id":1},{"id":2}]}`), "application/json")
	got, err := s.Filter(context.Background(), id, "$.items[*].id")
	if err != nil || got != "[\n  1,\n  2\n]" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := s.Filter(context.Background(), id, "items"); err == nil {
		t.Error("a path without $ was read")
	}
	big, _ := s.Keep(strings.NewReader(`["`+strings.Repeat("x", MaxFiltered)+`"]`), "application/json")
	if _, err := s.Filter(context.Background(), big, "$"); err == nil || !strings.Contains(err.Error(), "narrow it") {
		t.Errorf("too long: %v", err)
	}
}

func TestSuggestsAnExtension(t *testing.T) {
	for contentType, want := range map[string]string{
		"application/json; charset=utf-8": ".json", "application/problem+json": ".json",
		"text/plain": ".txt", "image/png": ".png", "image/jpeg": ".jpg", "application/pdf": ".pdf", "": "", "x/unknown": "",
	} {
		if got := extension(contentType); got != want {
			t.Errorf("%q: %q, want %q", contentType, got, want)
		}
	}
}

func TestKeepsTheLastByteOfTheLastPage(t *testing.T) {
	s := serviceIn(t)
	id, _ := s.Keep(strings.NewReader("caf\xe9"), "text/plain; charset=latin1")
	page, err := s.Read(id, FormRaw, 0)
	if err != nil || page.Text != "caf\xe9" || page.Next != page.Size {
		t.Errorf("got %+v, %v", page, err)
	}
}
