package extensions

import (
	"regexp"
	"strings"
	"testing"
)

// In the repository the file is empty; as a release is built, this checks what
// was put in.
func TestTheReleaseIsEmptyOrWhole(t *testing.T) {
	r, err := Current()
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag == "" {
		if len(r.Files) != 0 {
			t.Errorf("files without a tag: %v", r.Files)
		}
		return
	}
	fingerprint := regexp.MustCompile(`^[0-9a-f]{64}$`)
	for _, system := range []string{"linux/amd64", "linux/arm64", "darwin/arm64", "windows/amd64"} {
		goos, goarch, _ := strings.Cut(system, "/")
		file, ok := r.For(goos, goarch)
		if !ok || !strings.HasPrefix(file.Name, "wayfare-cli-"+r.Tag+"-") || !fingerprint.MatchString(file.SHA256) || file.Size <= 0 {
			t.Errorf("%s: %+v", system, file)
		}
	}
}

func TestFindsTheFileOfASystem(t *testing.T) {
	r, err := decode([]byte(`{"tag": "v1.0.0", "files": {"linux/amd64": {"name": "a.tar.gz", "sha256": "ab", "size": 3}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if file, ok := r.For("linux", "amd64"); !ok || file != (File{Name: "a.tar.gz", SHA256: "ab", Size: 3}) {
		t.Errorf("got %+v, %v", file, ok)
	}
	if file, ok := r.For("plan9", "amd64"); ok {
		t.Errorf("got %+v for a system with no file", file)
	}
}
