// This file keeps what agents changed, with the files as they were, so that the
// user can have them back.

package agents

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"wayfare/internal/store/appfolders"
	"wayfare/internal/store/diskfile"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/typedsecrets"
)

const (
	// changeVersion is written in each file of a change.
	changeVersion = 1
	// MaxChanges is how many changes are kept, the newest.
	MaxChanges = 200
	// maxCopy is how much one change may copy, in bytes.
	maxCopy = 64 << 20
)

// Area is a folder of the app that agents change.
type Area string

// The areas. The path of a kept file starts with its area.
const (
	Collections  Area = "collections"
	Environments Area = "environments"
	History      Area = "history"
	Runs         Area = "runs"
)

// Changes keeps the changes in Dir, a file each. Areas are the folders that the
// changed files are in, and Typed holds the secrets of the requests in them. Its
// key is also the one of the environments' Secret values.
type Changes struct {
	Dir   string
	Areas map[Area]string
	Typed typedsecrets.Store
}

// ChangesIn keeps the changes in the app's folders.
func ChangesIn(folders appfolders.Folders) Changes {
	return Changes{
		Dir:   folders.AgentChanges,
		Areas: map[Area]string{Collections: folders.Collections, Environments: folders.Environments, History: folders.History, Runs: folders.Runs},
		Typed: typedsecrets.Store{File: folders.TypedSecrets, Key: secrets.Key{File: folders.SecretsKey}},
	}
}

// Rename is a folder or a collection that got a new name. It is undone by the
// opposite rename, as its files, and those that only the user knows of, go with it.
type Rename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Change is something an agent changed.
type Change struct {
	Version int    `json:"version"`
	ID      int    `json:"id"`
	At      int64  `json:"at"` // At is in milliseconds since 1970.
	Agent   string `json:"agent"`
	What    string `json:"what"` // What is the tool's title, such as "Delete a request".
	On      string `json:"on"`
	Undone  bool   `json:"undone"`
	// Renamed is set for a rename, which holds no files.
	Renamed *Rename `json:"renamed,omitempty"`
	// Scope is where the change may be: areas, or paths in them.
	Scope []string `json:"scope,omitempty"`
	// Pending says that the change was not finished when this was written, so
	// Files holds all of Scope as it was.
	Pending bool     `json:"pending,omitempty"`
	Files   []file   `json:"files,omitempty"`
	Secrets []secret `json:"secrets,omitempty"`
}

// file is a file or a folder before and after a change.
type file struct {
	Path   string `json:"path"`
	Dir    bool   `json:"dir,omitempty"`
	Before []byte `json:"before,omitempty"`
	// Was and Is say whether it was there before the change, and after it.
	Was bool `json:"was"`
	Is  bool `json:"is"`
	// After is the SHA-256 of what the change left, to tell a later edit.
	After string `json:"after,omitempty"`
	// Left is what the change left of an environment. With it, a variable can be
	// put back though another one was changed since.
	Left []byte `json:"left,omitempty"`
}

// secret is the typed secret of a request, encrypted, before and after a change;
// "" is none.
type secret struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

// state is what a scope holds: a folder has no data.
type state struct {
	files   map[string][]byte
	dirs    map[string]bool
	secrets map[string]string
}

// Do makes a change with do, after the files of its scope are copied. If they
// cannot be, nothing is changed. A change that did nothing is not kept. It returns
// what was changed.
func (c Changes) Do(change Change, do func() error) (Change, error) {
	return c.make(change, func() (*Rename, error) { return nil, do() })
}

// DoRename makes a change that is a rename, which do makes and describes.
func (c Changes) DoRename(change Change, do func() (Rename, error)) error {
	_, err := c.make(change, func() (*Rename, error) {
		renamed, err := do()
		if err != nil {
			return nil, err
		}
		return &renamed, nil
	})
	return err
}

// make is Do, for a change that may be a rename, which do then returns.
func (c Changes) make(change Change, do func() (*Rename, error)) (Change, error) {
	if err := c.finish(); err != nil {
		return Change{}, err
	}
	before, err := c.read(change.Scope)
	if err != nil {
		return Change{}, fmt.Errorf("nothing was changed, as a copy could not be made: %w", err)
	}
	ids, err := c.ids()
	if err != nil {
		return Change{}, err
	}
	change.Version, change.ID, change.At, change.Pending = changeVersion, 1, time.Now().UnixMilli(), true
	if len(ids) > 0 {
		change.ID = ids[len(ids)-1] + 1
	}
	change.Files, change.Secrets = differences(before, state{})
	if err := c.write(change); err != nil {
		return Change{}, fmt.Errorf("nothing was changed, as a copy could not be made: %w", err)
	}
	// A change that failed may have done a part, which is then kept.
	renamed, failed := do()
	change.Renamed = renamed
	change, err = c.end(change, before)
	if err := errors.Join(failed, err); err != nil {
		return change, err
	}
	return change, c.trim()
}

// end writes what a change did, now that it is made.
func (c Changes) end(change Change, before state) (Change, error) {
	after, err := c.read(change.Scope)
	if err != nil {
		return Change{}, err
	}
	change.Pending = false
	change.Files, change.Secrets = differences(before, after)
	if len(change.Files) == 0 && len(change.Secrets) == 0 && change.Renamed == nil {
		return change, c.remove(change.ID)
	}
	return change, c.write(change)
}

// finish ends a change that was not, as when the app was closed in the middle of
// it. Only the newest can be one, as this comes before each.
func (c Changes) finish() error {
	ids, err := c.ids()
	if err != nil || len(ids) == 0 {
		return err
	}
	change, err := c.load(ids[len(ids)-1])
	if err != nil || !change.Pending {
		return err
	}
	before := state{map[string][]byte{}, map[string]bool{}, map[string]string{}}
	for _, f := range change.Files {
		if f.Dir {
			before.dirs[f.Path] = true
		} else {
			before.files[f.Path] = f.Before
		}
	}
	for _, s := range change.Secrets {
		before.secrets[s.Path] = s.Before
	}
	_, err = c.end(change, before)
	return err
}

// differences lists what is not the same before and after.
func differences(before, after state) ([]file, []secret) {
	var files []file
	for _, at := range keysOf(before.dirs, after.dirs) {
		if before.dirs[at] != after.dirs[at] {
			files = append(files, file{Path: at, Dir: true, Was: before.dirs[at], Is: after.dirs[at]})
		}
	}
	for _, at := range keysOf(before.files, after.files) {
		was, had := before.files[at]
		is, has := after.files[at]
		if had == has && string(was) == string(is) {
			continue
		}
		f := file{Path: at, Before: was, Was: had, Is: has}
		if has {
			f.After = diskfile.Fingerprint(is)
		}
		if had && has && strings.HasPrefix(at, string(Environments)+"/") {
			f.Left = is
		}
		files = append(files, f)
	}
	var secrets []secret
	for _, at := range keysOf(before.secrets, after.secrets) {
		if before.secrets[at] != after.secrets[at] {
			secrets = append(secrets, secret{at, before.secrets[at], after.secrets[at]})
		}
	}
	return files, secrets
}

// keysOf are the keys of both maps, sorted, so that a folder is before what is in it.
func keysOf[V any](a, b map[string]V) []string {
	all := maps.Clone(a)
	if all == nil {
		all = map[string]V{}
	}
	maps.Copy(all, b)
	return slices.Sorted(maps.Keys(all))
}

// read reads all that is in a scope: the files that the app writes, and folders.
// Links and hidden folders, such as .git, are the user's own.
func (c Changes) read(scope []string) (state, error) {
	now := state{map[string][]byte{}, map[string]bool{}, map[string]string{}}
	size := 0
	for _, one := range scope {
		area, inside, _ := strings.Cut(one, "/")
		root, err := c.open(Area(area))
		if err != nil {
			return now, err
		}
		err = fs.WalkDir(root.FS(), path.Clean("./"+inside), func(at string, entry fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil // It is still to be made.
			}
			if err != nil {
				return err
			}
			name := path.Join(area, at)
			if entry.IsDir() {
				if at != "." && strings.HasPrefix(entry.Name(), ".") {
					return fs.SkipDir
				}
				if at != "." {
					now.dirs[name] = true
				}
				return nil
			}
			if !entry.Type().IsRegular() || path.Ext(at) != ".yaml" && path.Ext(at) != ".json" {
				return nil
			}
			data, err := root.ReadFile(at)
			if err != nil {
				return err
			}
			if size += len(data); size > maxCopy {
				return fmt.Errorf("it is over %d MB", maxCopy>>20)
			}
			now.files[name] = data
			return nil
		})
		if err := errors.Join(err, root.Close()); err != nil {
			return now, err
		}
		if Area(area) == Collections {
			typed, err := c.Typed.Under(inside)
			if err != nil {
				return now, err
			}
			maps.Copy(now.secrets, typed)
		}
	}
	return now, nil
}

func (c Changes) open(area Area) (*os.Root, error) {
	dir, known := c.Areas[area]
	if !known {
		return nil, fmt.Errorf("%q is not a folder that agents change", area)
	}
	return diskfile.OpenFolder(dir)
}

// Undo puts back what a change was made to, and returns the change as it was. It is refused
// if anything it touches was changed since, as that would be lost; in an environment,
// that is each variable by itself. A rename is
// undone by rename. alone does the rest while the app changes no file itself.
func (c Changes) Undo(id int, rename func(Rename) error, alone func(func() error) error) (Change, error) {
	if err := c.finish(); err != nil {
		return Change{}, err
	}
	change, err := c.load(id)
	if err != nil {
		return Change{}, err
	}
	if change.Undone {
		return change, errors.New("this change is already undone")
	}
	if change.Renamed != nil {
		err = rename(Rename{change.Renamed.To, change.Renamed.From})
	} else {
		err = alone(func() error { return c.restore(change) })
	}
	if err != nil {
		return change, err
	}
	// What it held is needed no more, and may be a secret's.
	kept := change
	kept.Undone, kept.Files, kept.Secrets, kept.Scope = true, nil, nil, nil
	return change, c.write(kept)
}

// Requests are the requests that a change wrote, as the fingerprint of each file
// by its path in the collections; one that it deleted has none. With undone, they
// are those that undoing it wrote.
func (c Change) Requests(undone bool) map[string]string {
	all := map[string]string{}
	for _, f := range c.Files {
		at, inside := strings.CutPrefix(f.Path, string(Collections)+"/")
		if !inside || f.Dir || strings.HasPrefix(path.Base(at), ".") {
			continue
		}
		switch {
		case !undone:
			all[at] = f.After
		case f.Was:
			all[at] = diskfile.Fingerprint(f.Before)
		default:
			all[at] = ""
		}
	}
	return all
}

func (c Changes) restore(change Change) error {
	now, err := c.read(change.Scope)
	if err != nil {
		return err
	}
	files := slices.Clone(change.Files)
	for i, f := range files {
		data, there := now.files[f.Path]
		switch {
		case f.Dir || there == f.Is && (!there || diskfile.Fingerprint(data) == f.After):
		case there && f.Left != nil:
			if files[i].Before, err = environment.UndoIn(data, f.Before, f.Left, c.Typed.Key); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s was changed since, so undoing this would lose that", f.Path)
		}
	}
	for _, s := range change.Secrets {
		if now.secrets[s.Path] != s.After {
			return fmt.Errorf("the secret typed in %s was changed since, so undoing this would lose that", s.Path)
		}
	}

	// Folders are first in the list, so each is there for its files.
	for _, f := range files {
		if err := c.putBack(f); err != nil {
			return fmt.Errorf("put back %s: %w", f.Path, err)
		}
	}
	// The folders that the change made go last, once they are empty, and the inner
	// ones first. One that the user has put something in stays.
	for _, f := range slices.Backward(change.Files) {
		if f.Dir && !f.Was {
			if err := c.in(f.Path, func(root *os.Root, at string) error { _ = root.Remove(at); return nil }); err != nil {
				return err
			}
		}
	}
	before := map[string]string{}
	for _, s := range change.Secrets {
		before[s.Path] = s.Before
	}
	return c.Typed.Put(before)
}

// in works on a path in the folder of its area.
func (c Changes) in(name string, do func(root *os.Root, at string) error) error {
	area, at, _ := strings.Cut(name, "/")
	root, err := c.open(Area(area))
	if err != nil {
		return err
	}
	defer root.Close()
	return do(root, at)
}

func (c Changes) putBack(f file) error {
	return c.in(f.Path, func(root *os.Root, at string) error {
		switch {
		case f.Dir && f.Was:
			return root.MkdirAll(at, 0o700)
		case f.Dir:
			return nil
		case f.Was:
			return diskfile.Write(root, at, f.Before)
		}
		return root.Remove(at)
	})
}

// List returns the changes kept, the newest first. Those that cannot be read are
// left out, and the error names them.
func (c Changes) List() ([]Change, error) {
	ids, err := c.ids()
	if err != nil {
		return nil, err
	}
	all := make([]Change, 0, len(ids))
	var problems error
	for _, id := range slices.Backward(ids) {
		change, err := c.load(id)
		if err != nil {
			problems = errors.Join(problems, err)
			continue
		}
		all = append(all, change)
	}
	return all, problems
}

// ids are those of the changes kept, the oldest first.
func (c Changes) ids() ([]int, error) {
	entries, err := os.ReadDir(c.Dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("list what agents changed: %w", err)
	}
	var ids []int
	for _, entry := range entries {
		if id, err := strconv.Atoi(strings.TrimSuffix(entry.Name(), ".json")); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids, nil
}

func fileOf(id int) string { return strconv.Itoa(id) + ".json" }

// load reads a change. A file that is damaged is set aside, which the error says,
// so that it does not stop later changes, and the others can still be undone.
func (c Changes) load(id int) (Change, error) {
	root, err := diskfile.OpenFolder(c.Dir)
	if err != nil {
		return Change{}, err
	}
	defer root.Close()
	data, err := root.ReadFile(fileOf(id))
	if errors.Is(err, fs.ErrNotExist) {
		return Change{}, fmt.Errorf("there is no change %d; only the newest %d are kept", id, MaxChanges)
	}
	if err != nil {
		return Change{}, fmt.Errorf("read change %d of an agent: %w", id, err)
	}
	var change Change
	err = json.Unmarshal(data, &change)
	if err == nil && change.Version != changeVersion {
		err = fmt.Errorf("it is in version %d, which this app cannot read", change.Version)
	}
	if err == nil {
		return change, nil
	}
	aside, failed := diskfile.SetAside(root, fileOf(id))
	if failed != nil {
		return Change{}, errors.Join(fmt.Errorf("read change %d of an agent: %w", id, err), failed)
	}
	return Change{}, fmt.Errorf("change %d of an agent cannot be read, so it cannot be undone and was kept as %s; try again to go on without it: %w", id, aside, err)
}

func (c Changes) write(change Change) error {
	data, err := json.Marshal(change)
	if err != nil {
		return fmt.Errorf("encode a change of an agent: %w", err)
	}
	root, err := diskfile.OpenFolder(c.Dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return diskfile.Write(root, fileOf(change.ID), data)
}

func (c Changes) remove(id int) error {
	if err := os.Remove(filepath.Join(c.Dir, fileOf(id))); err != nil {
		return fmt.Errorf("remove a change of an agent: %w", err)
	}
	return nil
}

// trim removes the oldest changes past MaxChanges.
func (c Changes) trim() error {
	ids, err := c.ids()
	if err != nil {
		return err
	}
	for _, id := range ids[:max(len(ids)-MaxChanges, 0)] {
		if err := c.remove(id); err != nil {
			return err
		}
	}
	return nil
}
