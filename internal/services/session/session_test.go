package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	sessionfile "wayfare/internal/store/session"
)

func TestAsksTheScreenOnlyWhileItHoldsTheApp(t *testing.T) {
	asked := 0
	s := New("")
	s.ask = func() { asked++ }
	if !s.MayQuit() || asked != 0 {
		t.Error("held with nothing to lose")
	}
	s.Hold(true)
	if s.MayQuit() || asked != 1 {
		t.Errorf("let go, or asked %d times", asked)
	}
	s.Hold(false)
	if !s.MayQuit() || asked != 1 {
		t.Error("still held")
	}
}

func TestSavingDoesNotWriteOverAFileThatCouldNotBeLoaded(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	// a folder in the file's place cannot be read as a file, on any system
	work := filepath.Join(path, "work")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatal(err)
	}
	s := New(path)
	if _, err := s.Load(); err == nil {
		t.Fatal("it was loaded")
	}
	if err := s.Save(sessionfile.Session{Tabs: []sessionfile.Tab{{Path: "Shop/list.yaml"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "session-unreadable.json", "work")); err != nil {
		t.Errorf("what could not be loaded was not set aside: %v", err)
	}
	if got, err := s.Load(); err != nil || len(got.Tabs) != 1 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestNothingIsSavedWhileAnUnreadFileCannotBeSetAside(t *testing.T) {
	// a file where the folder should be: nothing in it can be read or renamed
	folder := filepath.Join(t.TempDir(), "wayfare")
	if err := os.WriteFile(folder, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(filepath.Join(folder, "session.json"))
	if _, err := s.Load(); err == nil {
		t.Fatal("it was loaded")
	}
	if err := s.Save(sessionfile.Session{}); err == nil {
		t.Error("it was saved")
	}
	if !s.unread {
		t.Error("the next save would write over the file")
	}
}

func TestAScreenThatDoesNotAnswerCannotKeepTheAppOpen(t *testing.T) {
	now := time.Now()
	s := New("")
	s.ask = func() {}
	s.now = func() time.Time { return now }
	s.Hold(true)

	if s.MayQuit() {
		t.Error("let go before the screen was asked")
	}
	now = now.Add(patience - time.Millisecond)
	if s.MayQuit() {
		t.Error("let go while the screen may still answer")
	}
	now = now.Add(time.Millisecond)
	// both ask: closing the window, and then the quit that follows
	for _, asker := range []string{"window", "app"} {
		if !s.MayQuit() {
			t.Errorf("%s: held by a screen that does not answer", asker)
		}
	}
}

func TestAScreenThatAnswersKeepsTheAppOpen(t *testing.T) {
	for name, answer := range map[string]func(*SessionService){
		"heard": (*SessionService).Heard,
		"holds": func(s *SessionService) { s.Hold(true) },
	} {
		now := time.Now()
		s := New("")
		s.ask = func() {}
		s.now = func() time.Time { return now }
		s.Hold(true)
		s.MayQuit()
		answer(s)
		// the user leaves the question open for long, and then tries again
		now = now.Add(time.Hour)
		if s.MayQuit() {
			t.Errorf("%s: let go though the screen answered", name)
		}
	}
}
