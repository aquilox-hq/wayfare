package bodies

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"
)

func TestKeepsABodyUntilItIsReleased(t *testing.T) {
	s := New(t.TempDir())
	id, err := s.Keep(strings.NewReader("hello"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	body, err := s.Get(id)
	if err != nil || body.ContentType != "text/plain" {
		t.Fatalf("got %+v, %v", body, err)
	}
	if got, _ := os.ReadFile(body.Path); string(got) != "hello" {
		t.Errorf("the file holds %q", got)
	}
	s.Release(id)
	if _, err := s.Get(id); !errors.Is(err, ErrGone) {
		t.Errorf("after release: %v", err)
	}
	if _, err := os.Stat(body.Path); !os.IsNotExist(err) {
		t.Errorf("the file is still there: %v", err)
	}
	s.Release(id) // twice is no harm
}

func TestOnlyTheUserCanReadTheBodies(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix modes; its temporary folder is the user's own")
	}
	s := New(t.TempDir())
	id, err := s.Keep(strings.NewReader("secret"), "")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := s.Get(id)
	if info, _ := os.Stat(body.Path); info.Mode().Perm() != 0o600 {
		t.Errorf("file mode %v", info.Mode().Perm())
	}
	if info, _ := os.Stat(filepath.Dir(body.Path)); info.Mode().Perm() != 0o700 {
		t.Errorf("folder mode %v", info.Mode().Perm())
	}
}

func TestRemovesWhatAFailedReadLeft(t *testing.T) {
	temp := t.TempDir()
	s := New(temp)
	if _, err := s.Keep(iotest.ErrReader(errors.New("cut")), ""); err == nil {
		t.Fatal("no error")
	}
	files, _ := filepath.Glob(filepath.Join(temp, prefix+"*", "*"))
	if len(files) != 0 {
		t.Errorf("left %v", files)
	}
}

func TestCloseRemovesTheFolder(t *testing.T) {
	temp := t.TempDir()
	s := New(temp)
	id, _ := s.Keep(strings.NewReader("x"), "")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if folders, _ := filepath.Glob(filepath.Join(temp, prefix+"*")); len(folders) != 0 {
		t.Errorf("left %v", folders)
	}
	if _, err := s.Get(id); !errors.Is(err, ErrGone) {
		t.Errorf("after close: %v", err)
	}
}

func TestRemovesTheFoldersOfOldRuns(t *testing.T) {
	temp := t.TempDir()
	old := filepath.Join(temp, prefix+"old")
	recent := filepath.Join(temp, prefix+"recent")
	other := filepath.Join(temp, "someone-else")
	for _, dir := range []string{old, recent, other} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	long := time.Now().Add(-2 * staleAfter)
	for _, dir := range []string{old, other} {
		if err := os.Chtimes(dir, long, long); err != nil {
			t.Fatal(err)
		}
	}
	New(temp)
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("an old folder stays")
	}
	// a newer one may belong to another window of the app that is still open
	for _, dir := range []string{recent, other} {
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("%s was removed", filepath.Base(dir))
		}
	}
}

func TestReadsAWholeBodyUpToALimit(t *testing.T) {
	s := New(t.TempDir())
	id, _ := s.Keep(strings.NewReader("12345"), "")
	if got, err := s.Whole(id, 5); string(got) != "12345" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := s.Whole(id, 4); err == nil {
		t.Error("read past the limit")
	}
	if _, err := s.Whole("nothing", 5); !errors.Is(err, ErrGone) {
		t.Errorf("an unknown id: %v", err)
	}
}

func TestReadsAPage(t *testing.T) {
	s := New(t.TempDir())
	id, _ := s.Keep(strings.NewReader("0123456789"), "")
	for _, c := range []struct {
		offset, length int64
		want           string
	}{{0, 4, "0123"}, {8, 4, "89"}, {10, 4, ""}, {-1, 4, ""}} {
		page, size, err := s.ReadAt(id, c.offset, c.length)
		if string(page) != c.want || size != 10 || err != nil {
			t.Errorf("at %d: %q of %d, %v", c.offset, page, size, err)
		}
	}
}

// shout is a copy that can be told from its body.
func shout(r io.Reader, w io.Writer) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	_, err = w.Write(bytes.ToUpper(data))
	return err
}

func TestMakesOneCopyAndReleasesItWithItsBody(t *testing.T) {
	temp := t.TempDir()
	s := New(temp)
	id, _ := s.Keep(strings.NewReader("hello"), "")
	var made atomic.Int32
	write := func(r io.Reader, w io.Writer) error {
		made.Add(1)
		return shout(r, w)
	}
	var readers sync.WaitGroup
	for range 8 {
		readers.Go(func() {
			page, size, err := s.ReadCopyAt(id, write, 1, 10)
			if string(page) != "ELLO" || size != 5 || err != nil {
				t.Errorf("got %q of %d, %v", page, size, err)
			}
		})
	}
	readers.Wait()
	if made.Load() != 1 {
		t.Errorf("made %d copies", made.Load())
	}
	s.Release(id)
	if files, _ := filepath.Glob(filepath.Join(temp, prefix+"*", "*")); len(files) != 0 {
		t.Errorf("left %v", files)
	}
}

func TestLeavesNoCopyOfABodyReleasedWhileItIsMade(t *testing.T) {
	temp := t.TempDir()
	s := New(temp)
	id, _ := s.Keep(strings.NewReader("hello"), "")
	_, _, err := s.ReadCopyAt(id, func(r io.Reader, w io.Writer) error {
		err := shout(r, w)
		s.Release(id)
		return err
	}, 0, 10)
	if !errors.Is(err, ErrGone) {
		t.Errorf("got %v", err)
	}
	if files, _ := filepath.Glob(filepath.Join(temp, prefix+"*", "copy-*")); len(files) != 0 {
		t.Errorf("left %v", files)
	}
}

func TestKeepsNoCopyThatFailed(t *testing.T) {
	temp := t.TempDir()
	s := New(temp)
	id, _ := s.Keep(strings.NewReader("hello"), "")
	failing := func(io.Reader, io.Writer) error { return errors.New("not valid") }
	if _, _, err := s.ReadCopyAt(id, failing, 0, 10); err == nil {
		t.Fatal("no error")
	}
	if files, _ := filepath.Glob(filepath.Join(temp, prefix+"*", "copy-*")); len(files) != 0 {
		t.Errorf("left %v", files)
	}
	if page, _, err := s.ReadCopyAt(id, shout, 0, 10); string(page) != "HELLO" || err != nil {
		t.Errorf("a later try: %q, %v", page, err)
	}
}
