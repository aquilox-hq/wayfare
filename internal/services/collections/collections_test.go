package collections

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wayfare/internal/core/cookies"
	"wayfare/internal/services/history"
	"wayfare/internal/services/runs"
	historylog "wayfare/internal/store/history"
	"wayfare/internal/store/modified"
	runlog "wayfare/internal/store/runs"
	"wayfare/internal/store/secrets"
	"wayfare/internal/store/storage"
	"wayfare/internal/store/typedsecrets"
)

// kept is a collection service with history and runs, and a collection named
// First that has one entry of history.
func kept(t *testing.T, runsDir string) *CollectionService {
	t.Helper()
	dir := t.TempDir()
	s := New(
		filepath.Join(dir, "collections"),
		typedsecrets.Store{File: filepath.Join(dir, "request-secrets.json"), Key: secrets.Key{File: filepath.Join(dir, "secrets.key")}},
		modified.Store{File: filepath.Join(dir, "modified.json"), Collections: filepath.Join(dir, "collections")},
		&cookies.Jars{},
		history.New(filepath.Join(dir, "history")),
		runs.New(nil, runsDir),
		nil,
	)
	if _, err := s.CreateCollection("First"); err != nil {
		t.Fatal(err)
	}
	if err := s.history.Add("First", historylog.Entry{Request: storage.Request{Method: "GET", URL: "http://a.test"}}); err != nil {
		t.Fatal(err)
	}
	return s
}

// noMarks is a store of who modified the requests, for a test that is not about it.
func noMarks(t *testing.T) modified.Store {
	return modified.Store{File: filepath.Join(t.TempDir(), "modified.json"), Collections: t.TempDir()}
}

func entries(t *testing.T, s *CollectionService, collection string) int {
	t.Helper()
	got, err := s.history.List(collection)
	if err != nil {
		t.Fatal(err)
	}
	return len(got)
}

func TestHistoryFollowsARenamedCollection(t *testing.T) {
	s := kept(t, filepath.Join(t.TempDir(), "runs"))
	next, err := s.RenameCollection("First", "Second")
	if err != nil {
		t.Fatal(err)
	}
	if entries(t, s, next) != 1 || entries(t, s, "First") != 0 {
		t.Error("the history did not move with the collection")
	}
	if err := s.DeleteCollection(next); err != nil {
		t.Fatal(err)
	}
	if entries(t, s, next) != 0 {
		t.Error("the history outlived its collection")
	}
}

func TestNothingChangesASignInDuringAnUndo(t *testing.T) {
	s := kept(t, filepath.Join(t.TempDir(), "runs"))
	set := make(chan error, 1)
	if err := s.Alone(func() error {
		go func() { set <- s.SetSignIn("First", storage.SignIn{Auth: storage.AuthNone}) }()
		select {
		case err := <-set:
			t.Errorf("it did not wait: %v", err)
			set <- err
		case <-time.After(50 * time.Millisecond):
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := <-set; err != nil {
		t.Error(err)
	}
}

func TestARenameIsUndoneIfTheRunsCannotFollow(t *testing.T) {
	// a file where the runs' folder should be, so the runs cannot be moved
	runsDir := filepath.Join(t.TempDir(), "runs")
	if err := os.WriteFile(runsDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := kept(t, runsDir)

	if _, err := s.RenameCollection("First", "Second"); err == nil {
		t.Fatal("the rename went through")
	}
	library, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Collections) != 1 || library.Collections[0].Name != "First" {
		t.Errorf("collections = %+v", library.Collections)
	}
	// the history went back with it, so nothing waits under the new name
	if entries(t, s, "First") != 1 || entries(t, s, "Second") != 0 {
		t.Error("the history did not stay with the collection")
	}
}

func TestACollectionThatCannotBeDeletedKeepsItsHistoryAndRuns(t *testing.T) {
	runsDir := filepath.Join(t.TempDir(), "runs")
	s := kept(t, runsDir)
	if _, err := (runlog.Store{Dir: runsDir}).Add("First", runlog.Run{}); err != nil {
		t.Fatal(err)
	}
	// a collection that is not there cannot be deleted, on any system
	if err := os.RemoveAll(filepath.Join(s.store.Dir, "First")); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCollection("First"); err == nil {
		t.Error("the delete went through")
	}
	ran, err := s.runs.Runs("First")
	if err != nil {
		t.Fatal(err)
	}
	if entries(t, s, "First") != 1 || len(ran) != 1 {
		t.Errorf("%d entries and %d runs are left", entries(t, s, "First"), len(ran))
	}
}

func TestADeleteSaysThatTheRunsCouldNotBeCleared(t *testing.T) {
	runsDir := filepath.Join(t.TempDir(), "runs")
	if err := os.WriteFile(runsDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := kept(t, runsDir)
	if err := s.DeleteCollection("First"); err == nil {
		t.Error("nothing was said")
	}
	if entries(t, s, "First") != 0 {
		t.Error("the history was not cleared")
	}
}

// tokenAt is the token of the request listed at a path, or "" if there is none.
func tokenAt(t *testing.T, s *CollectionService, path string) string {
	t.Helper()
	library, err := s.List()
	if err != nil || len(library.Problems) > 0 {
		t.Fatal(library.Problems, err)
	}
	for _, saved := range library.Requests {
		if saved.Path == path {
			return saved.Request.Bearer.Token
		}
	}
	return ""
}

func TestATypedSecretFollowsItsRequest(t *testing.T) {
	s := kept(t, filepath.Join(t.TempDir(), "runs"))
	typed := storage.Request{Name: "Me", Method: "GET", URL: "https://a.test/me", Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "hidden"}}
	saved, err := s.Create("First", "", typed)
	if err != nil || saved.Request.Bearer.Token != "hidden" {
		t.Fatalf("created %+v, %v", saved, err)
	}
	file, err := os.ReadFile(filepath.Join(s.store.Dir, saved.Path))
	if err != nil || strings.Contains(string(file), "hidden") {
		t.Errorf("the request's file holds %s, %v", file, err)
	}

	if saved, err = s.Rename(saved.Path, "Profile"); err != nil || saved.Request.Bearer.Token != "hidden" {
		t.Fatalf("renamed %+v, %v", saved, err)
	}
	if err := s.CreateFolder("First", "Users"); err != nil {
		t.Fatal(err)
	}
	if saved, err = s.Move(saved.Path, "Users"); err != nil || saved.Request.Bearer.Token != "hidden" {
		t.Fatalf("moved %+v, %v", saved, err)
	}
	if _, err := s.RenameFolder("First/Users", "People"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenameCollection("First", "Second"); err != nil {
		t.Fatal(err)
	}
	const path = "Second/People/profile.yaml"
	if got := tokenAt(t, s, path); got != "hidden" {
		t.Errorf("after the renames, the token is %q", got)
	}

	typed.Bearer.Token = "newer"
	if _, err := s.Update(path, typed); err != nil || tokenAt(t, s, path) != "newer" {
		t.Errorf("updated to %q, %v", tokenAt(t, s, path), err)
	}
	if err := s.Delete(path); err != nil {
		t.Fatal(err)
	}
	// A request made later at the same path does not get it.
	typed.Name, typed.Bearer.Token = "Profile", ""
	if saved, err := s.Create("Second", "People", typed); err != nil || saved.Path != path || saved.Request.Bearer.Token != "" {
		t.Errorf("created %+v, %v", saved, err)
	}
}

func TestASaveIsRefusedWholeIfItsSecretCannotBeKept(t *testing.T) {
	s := kept(t, filepath.Join(t.TempDir(), "runs"))
	r := storage.Request{Name: "Me", Method: "GET", URL: "https://a.test/me", Auth: storage.AuthBearer}
	saved, err := s.Create("First", "", r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.typed.Key.File, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.URL, r.Bearer.Token = "https://b.test", "hidden"
	if _, err := s.Update(saved.Path, r); err == nil {
		t.Error("the update went through")
	}
	if _, err := s.Create("First", "", r); err == nil {
		t.Error("the request was made")
	}
	library, err := s.List()
	if err != nil || len(library.Requests) != 1 || library.Requests[0].Request.URL != "https://a.test/me" {
		t.Errorf("listed %+v, %v", library.Requests, err)
	}
}
