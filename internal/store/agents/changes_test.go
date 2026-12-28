package agents

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/storage"
	"wayfare/internal/store/typedsecrets"
)

// desk is a folder of saved work, and the changes to it.
type desk struct {
	Changes
	t   *testing.T
	dir string
}

func newDesk(t *testing.T) desk {
	t.Helper()
	dir := t.TempDir()
	d := desk{t: t, dir: dir, Changes: Changes{
		Dir:   filepath.Join(dir, "agent-changes"),
		Areas: map[Area]string{Collections: filepath.Join(dir, "collections"), Environments: filepath.Join(dir, "environments"), History: filepath.Join(dir, "history")},
		Typed: typedsecrets.Store{File: filepath.Join(dir, "typed.json"), Key: secrets.Key{File: filepath.Join(dir, "secrets.key")}},
	}}
	d.put("collections/Shop/a.yaml", "a")
	d.put("collections/Shop/Orders/b.yaml", "b")
	return d
}

func (d desk) must(err error) {
	d.t.Helper()
	if err != nil {
		d.t.Fatal(err)
	}
}

func (d desk) put(at, text string) {
	d.t.Helper()
	name := filepath.Join(d.dir, at)
	d.must(os.MkdirAll(filepath.Dir(name), 0o700))
	d.must(os.WriteFile(name, []byte(text), 0o600))
}

// all is every file and folder but those of the changes, and what is in them.
func (d desk) all() string {
	d.t.Helper()
	var out strings.Builder
	d.must(filepath.WalkDir(d.dir, func(at string, entry os.DirEntry, err error) error {
		name, _ := filepath.Rel(d.dir, at)
		if err != nil || strings.HasPrefix(name, "agent-changes") {
			return err
		}
		out.WriteString(name)
		if !entry.IsDir() {
			data, err := os.ReadFile(at)
			if err != nil {
				return err
			}
			out.WriteString("=" + string(data))
		}
		out.WriteString("\n")
		return nil
	}))
	return out.String()
}

func (d desk) undo(id int) error {
	_, err := d.Undo(id, func(Rename) error { return errors.New("not a rename") }, func(do func() error) error { return do() })
	return err
}

func (d desk) do(change Change, do func() error) error {
	_, err := d.Do(change, do)
	return err
}

func TestUndoPutsAllBack(t *testing.T) {
	d := newDesk(t)
	d.put("collections/Shop/.git/config.yaml", "the user's own")
	d.must(d.Typed.Keep("Shop/a.yaml", storage.Request{URL: "https://a.test", Auth: storage.AuthBasic, Basic: engine.BasicAuth{Password: "secret"}}))
	shop := filepath.Join(d.dir, "collections", "Shop")
	for name, do := range map[string]func() error{
		"a change":     func() error { return os.WriteFile(filepath.Join(shop, "a.yaml"), []byte("new"), 0o600) },
		"a new file":   func() error { return os.WriteFile(filepath.Join(shop, "c.yaml"), []byte("new"), 0o600) },
		"a new folder": func() error { return os.MkdirAll(filepath.Join(shop, "New", "Deeper"), 0o700) },
		"a deletion": func() error {
			return errors.Join(os.Remove(filepath.Join(shop, "a.yaml")), d.Typed.Drop("Shop/a.yaml"))
		},
		"a whole one":   func() error { return errors.Join(os.RemoveAll(filepath.Join(shop, "Orders")), d.Typed.Drop("Shop")) },
		"a moved file":  func() error { return os.Rename(filepath.Join(shop, "a.yaml"), filepath.Join(shop, "Orders", "a.yaml")) },
		"an empty file": func() error { return os.WriteFile(filepath.Join(shop, "a.yaml"), nil, 0o600) },
	} {
		before := d.all()
		d.must(d.do(Change{Agent: "Some Agent", What: name, Scope: []string{"collections/Shop"}}, do))
		list, err := d.List()
		d.must(err)
		if d.all() == before || list[0].What != name || list[0].Pending {
			t.Fatalf("%s: got %+v", name, list[0])
		}
		if err := d.undo(list[0].ID); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if after := d.all(); after != before {
			t.Errorf("%s: got\n%s\nwant\n%s", name, after, before)
		}
		if err := d.undo(list[0].ID); err == nil {
			t.Errorf("%s was undone twice", name)
		}
	}
}

func TestUndoKeepsWhatTheUserDidSince(t *testing.T) {
	d := newDesk(t)
	shop := filepath.Join(d.dir, "collections", "Shop")
	d.must(d.do(Change{Scope: []string{"collections/Shop"}}, func() error {
		return errors.Join(os.WriteFile(filepath.Join(shop, "a.yaml"), []byte("agent"), 0o600), os.RemoveAll(filepath.Join(shop, "Orders")), os.Mkdir(filepath.Join(shop, "New"), 0o700))
	}))
	d.put("collections/Shop/a.yaml", "user")
	before := d.all()
	if err := d.undo(1); err == nil || !strings.Contains(err.Error(), "changed since") {
		t.Errorf("got %v", err)
	}
	if d.all() != before {
		t.Error("a part was undone")
	}
	d.put("collections/Shop/a.yaml", "agent")
	d.put("collections/Shop/New/mine.yaml", "user")
	d.must(d.undo(1))
	if all := d.all(); !strings.Contains(all, "mine.yaml=user") || !strings.Contains(all, "b.yaml=b") {
		t.Errorf("got %s", all)
	}
}

func TestNothingChangesWithoutACopy(t *testing.T) {
	d := newDesk(t)
	d.put("agent-changes", "a file in the way")
	done := false
	if err := d.do(Change{Scope: []string{"collections/Shop"}}, func() error { done = true; return nil }); err == nil || done {
		t.Errorf("it was done: %v, %v", done, err)
	}
	d.must(os.Remove(d.Dir))
	d.put("collections/Shop/big.yaml", strings.Repeat("a", maxCopy))
	if err := d.do(Change{Scope: []string{"collections/Shop"}}, func() error { done = true; return nil }); err == nil || done {
		t.Errorf("it was done, too big to copy: %v, %v", done, err)
	}
	if err := d.do(Change{Scope: []string{"../x"}}, func() error { done = true; return nil }); err == nil || done {
		t.Errorf("it was done outside: %v, %v", done, err)
	}
}

func TestKeepsOnlyRealChangesAndTheNewest(t *testing.T) {
	d := newDesk(t)
	scope := []string{"collections/Shop"}
	d.must(d.do(Change{Scope: scope}, func() error { return nil }))
	failed := errors.New("failed")
	if err := d.do(Change{Scope: scope}, func() error { return failed }); !errors.Is(err, failed) {
		t.Errorf("got %v", err)
	}
	if list, err := d.List(); err != nil || len(list) != 0 {
		t.Errorf("kept %+v, %v", list, err)
	}
	for i := range MaxChanges + 3 {
		d.must(d.do(Change{Scope: scope}, func() error { d.put("collections/Shop/a.yaml", strings.Repeat("x", i+2)); return nil }))
	}
	if list, err := d.List(); err != nil || len(list) != MaxChanges || list[0].ID != MaxChanges+3 {
		t.Errorf("kept %d, the newest %d, %v", len(list), list[0].ID, err)
	}
}

func TestADamagedChangeIsSetAside(t *testing.T) {
	d := newDesk(t)
	scope := []string{"collections/Shop"}
	put := func(text string) error {
		return d.do(Change{Scope: scope}, func() error { d.put("collections/Shop/a.yaml", text); return nil })
	}
	d.must(put("one"))
	d.must(put("two"))
	d.put("agent-changes/2.json", "{")
	if err := put("three"); err == nil || !strings.Contains(err.Error(), "2-unreadable.json") {
		t.Errorf("it is not said: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(d.Dir, "2-unreadable.json")); err != nil || string(data) != "{" {
		t.Errorf("it was not kept: %s, %v", data, err)
	}
	d.must(put("three"))
	d.put("agent-changes/1.json", "{")
	if list, err := d.List(); err == nil || len(list) != 1 {
		t.Errorf("the others are not listed: %+v, %v", list, err)
	}
	if list, err := d.List(); err != nil || len(list) != 1 {
		t.Errorf("listed again: %+v, %v", list, err)
	}
	d.must(d.undo(2))
}

func TestAChangeCutShortCanBeUndone(t *testing.T) {
	d := newDesk(t)
	before := d.all()
	scope := []string{"collections/Shop"}
	func() {
		defer func() { _ = recover() }() // The app ends in the middle of the change.
		_ = d.do(Change{Scope: scope}, func() error { d.put("collections/Shop/a.yaml", "half"); panic("cut short") })
	}()
	d.must(d.undo(1))
	if d.all() != before {
		t.Errorf("got %s", d.all())
	}
}

func TestARenameIsUndoneByARename(t *testing.T) {
	d := newDesk(t)
	d.must(d.DoRename(Change{}, func() (Rename, error) { return Rename{"Shop", "Store"}, nil }))
	var got Rename
	if _, err := d.Undo(1, func(r Rename) error { got = r; return nil }, nil); err != nil || got != (Rename{"Store", "Shop"}) {
		t.Errorf("got %+v, %v", got, err)
	}
}
