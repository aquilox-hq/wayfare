package modified

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/storage"
)

type kept struct {
	Store
	t *testing.T
}

func newKept(t *testing.T) kept {
	t.Helper()
	dir := t.TempDir()
	return kept{Store{File: filepath.Join(dir, "modified.json"), Collections: filepath.Join(dir, "collections")}, t}
}

func (k kept) must(err error) {
	k.t.Helper()
	if err != nil {
		k.t.Fatal(err)
	}
}

func (k kept) put(path, text string) {
	k.t.Helper()
	name := filepath.Join(k.Collections, path)
	k.must(os.MkdirAll(filepath.Dir(name), 0o700))
	k.must(os.WriteFile(name, []byte(text), 0o600))
}

// by says who modified a request, or "" if that is not known.
func (k kept) by(path string) string {
	k.t.Helper()
	one := []storage.Saved{{Path: path}}
	k.must(k.Fill(one))
	if one[0].Modified == nil {
		return ""
	}
	if one[0].Modified.At == 0 {
		k.t.Errorf("%s has no time", path)
	}
	return strings.TrimSpace(string(one[0].Modified.By) + " " + one[0].Modified.Agent)
}

func (k kept) want(path, who string) {
	k.t.Helper()
	if got := k.by(path); got != who {
		k.t.Errorf("%s: got %q, want %q", path, got, who)
	}
}

func TestSaysWhoModifiedARequest(t *testing.T) {
	k := newKept(t)
	k.put("Shop/a.yaml", "one")
	k.want("Shop/a.yaml", "")
	k.must(k.Saved("Shop/a.yaml"))
	k.want("Shop/a.yaml", "user")

	k.put("Shop/a.yaml", "two")
	k.want("Shop/a.yaml", "outside")
	k.must(k.Wrote("Claude Code", map[string]string{"Shop/a.yaml": diskfile.Fingerprint([]byte("two"))}))
	k.want("Shop/a.yaml", "agent Claude Code")

	// As by a git pull that merges, and a git checkout that puts it back.
	k.put("Shop/a.yaml", "two, merged")
	k.want("Shop/a.yaml", "outside")
	k.put("Shop/a.yaml", "two")
	k.want("Shop/a.yaml", "agent Claude Code")
	k.want("Shop/gone.yaml", "")
}

func TestMarksFollowTheirRequests(t *testing.T) {
	k := newKept(t)
	k.put("Shop/Orders/a.yaml", "a")
	k.put("Shopping/b.yaml", "b")
	k.must(k.Saved("Shop/Orders/a.yaml", "Shopping/b.yaml"))
	k.must(os.Rename(filepath.Join(k.Collections, "Shop"), filepath.Join(k.Collections, "Store")))
	k.must(k.Move("Shop", "Store"))
	k.want("Store/Orders/a.yaml", "user")
	k.want("Shopping/b.yaml", "user")
	k.must(k.Drop("Store/Orders"))
	k.want("Store/Orders/a.yaml", "")
	k.want("Shopping/b.yaml", "user")
}

func TestADamagedFileStopsNoSave(t *testing.T) {
	k := newKept(t)
	k.put("Shop/a.yaml", "a")
	for _, damaged := range []string{"{", `{"version": 9}`} {
		k.must(os.WriteFile(k.File, []byte(damaged), 0o600))
		if err := k.Fill([]storage.Saved{{Path: "Shop/a.yaml"}}); err == nil {
			t.Error("nothing says that it is damaged")
		}
		k.must(k.Saved("Shop/a.yaml"))
		k.want("Shop/a.yaml", "user")
	}
}
