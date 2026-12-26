// Package session is the service that keeps the open tabs from one start of the
// app to the next, and holds the app open while quitting would lose something.
package session

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	sessionfile "wayfare/internal/store/session"
)

// ClosingEvent tells the screen that the user wants to quit while it holds the app
// open. It saves the tabs, asks if something would still be lost, and calls Quit.
const ClosingEvent = "session:closing"

// patience is how long the screen may take to say that it heard ClosingEvent. It
// says so at once, before any work, so one that takes longer is stuck.
const patience = 5 * time.Second

func init() {
	application.RegisterEvent[application.Void](ClosingEvent)
}

// SessionService keeps the open tabs in a file.
type SessionService struct {
	store sessionfile.Store
	// ask tells the screen that the user wants to quit.
	ask  func()
	mu   sync.Mutex
	held bool
	// askedAt is when the screen was first asked and has not answered since; zero if
	// it owes no answer.
	askedAt time.Time
	now     func() time.Time
	// unread says that the last load failed, so the file may still list tabs
	// that are not open.
	unread bool
}

// New makes the service, keeping the open tabs in a file.
func New(path string) *SessionService {
	return &SessionService{
		store: sessionfile.Store{Path: path},
		ask:   func() { application.Get().Event.Emit(ClosingEvent) },
		now:   time.Now,
	}
}

// Load returns the tabs as they were left.
func (s *SessionService) Load() (sessionfile.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, err := s.store.Load()
	s.unread = err != nil
	return session, err
}

// Save keeps the open tabs. A file that could not be loaded is set aside first,
// and if that fails nothing is written, as its tabs would be lost.
func (s *SessionService) Save(session sessionfile.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.unread {
		if err := s.store.SetAside(); err != nil {
			return err
		}
		s.unread = false
	}
	return s.store.Save(session)
}

// Hold says whether quitting now would lose something. Only then is the screen
// asked, so that nothing else stops the app from closing, or the computer from
// shutting down.
func (s *SessionService) Hold(held bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held = held
	s.askedAt = time.Time{} // a screen that calls is not stuck
}

// Quit closes the app without asking again.
func (s *SessionService) Quit() {
	s.Hold(false)
	application.Get().Quit()
}

// Heard says that the screen got ClosingEvent, so it is not stuck and the user will
// be asked.
func (s *SessionService) Heard() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.askedAt = time.Time{}
}

// MayQuit says whether the app may close now. If not, the screen is told that the
// user wants to. A screen that has not answered for a while is stuck and never will,
// so the next try to quit is let through.
//
//wails:ignore
func (s *SessionService) MayQuit() bool {
	if !s.mustAsk() {
		return true
	}
	s.ask()
	return false
}

// mustAsk says whether the screen is to be asked before the app closes, and notes
// when it was first asked.
func (s *SessionService) mustAsk() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.held {
		return false
	}
	if s.askedAt.IsZero() {
		s.askedAt = s.now()
		return true
	}
	return s.now().Sub(s.askedAt) < patience
}
