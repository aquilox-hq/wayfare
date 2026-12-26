package collections

import (
	"os"
	"path/filepath"
	"testing"

	"wayfare/internal/core/cookies"
	"wayfare/internal/services/history"
	"wayfare/internal/services/runs"
	historylog "wayfare/internal/store/history"
	runlog "wayfare/internal/store/runs"
	"wayfare/internal/store/storage"
)

// kept is a collection service with history and runs, and a collection named
// First that has one entry of history.
func kept(t *testing.T, runsDir string) *CollectionService {
	t.Helper()
	dir := t.TempDir()
	s := New(
		filepath.Join(dir, "collections"),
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
