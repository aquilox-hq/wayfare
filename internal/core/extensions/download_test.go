package extensions

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fileOf(data string) File {
	sum := sha256.Sum256([]byte(data))
	return File{Name: "a", SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))}
}

func TestDownloadTakesOnlyTheExpectedFile(t *testing.T) {
	const good = "the program"
	for name, c := range map[string]struct {
		status int
		body   string
		says   string
	}{
		"the file":     {200, good, ""},
		"another file": {200, "the pr0gram", "not the file"},
		"shorter":      {200, "the", "not the file"},
		"longer":       {200, good + strings.Repeat("x", 1000), "not the file"},
		"missing":      {404, good, "404"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		data, err := Download(t.Context(), server.URL, fileOf(good))
		server.Close()
		switch {
		case c.says == "" && (err != nil || string(data) != good):
			t.Errorf("%s: got %q, %v", name, data, err)
		case c.says != "" && (err == nil || data != nil || !strings.Contains(err.Error(), c.says)):
			t.Errorf("%s: got %q, %v", name, data, err)
		}
	}
}

func TestDownloadSaysWhenTheServerIsDownAndStopsOnACancel(t *testing.T) {
	server := httptest.NewServer(nil)
	server.Close()
	if _, err := Download(t.Context(), server.URL, File{}); err == nil || !strings.Contains(err.Error(), "could not reach") {
		t.Errorf("got %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	hanging := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		cancel()
		<-r.Context().Done()
	}))
	defer hanging.Close()
	if _, err := Download(ctx, hanging.URL, File{}); err == nil {
		t.Error("a cancelled download gave no error")
	}
}

func packed(t *testing.T, zipped bool, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	if zipped {
		w := zip.NewWriter(&out)
		for name, text := range files {
			f, err := w.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = f.Write([]byte(text))
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	gz := gzip.NewWriter(&out)
	w := tar.NewWriter(gz)
	for name, text := range files {
		if err := w.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(text))}); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(text))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestUnpackGivesTheProgramAlone(t *testing.T) {
	for name, zipped := range map[string]bool{"a.zip": true, "a.tar.gz": false} {
		data := packed(t, zipped, map[string]string{"LICENSE": "no", "../cli": "outside", "cli": "yes"})
		if got, err := Unpack(name, data, "cli"); err != nil || string(got) != "yes" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
		if got, err := Unpack(name, packed(t, zipped, map[string]string{"../cli": "outside"}), "cli"); err == nil {
			t.Errorf("%s without the program: got %q", name, got)
		}
		if _, err := Unpack(name, []byte("not an archive"), "cli"); err == nil {
			t.Errorf("%s: no error for a file that is not an archive", name)
		}
	}
}
