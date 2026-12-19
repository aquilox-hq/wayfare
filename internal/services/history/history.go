// Package history is the service that keeps what has been sent, for each
// collection.
package history

import (
	"sync"

	historylog "wayfare/internal/store/history"
)

// HistoryService keeps what has been sent, for each collection.
type HistoryService struct {
	store historylog.Store
	mu    sync.Mutex // Calls arrive at the same time, and each rewrites a file.
}

// List returns a collection's entries, the newest first.
func (s *HistoryService) List(collection string) ([]historylog.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.List(collection)
}

// Add records a send. Its secrets are left out.
func (s *HistoryService) Add(collection string, entry historylog.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Add(collection, entry)
}

// Delete removes one entry.
func (s *HistoryService) Delete(collection string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Delete(collection, id)
}

// Clear removes a collection's history.
func (s *HistoryService) Clear(collection string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Clear(collection)
}

// New makes the service, keeping history in a folder.
func New(dir string) *HistoryService {
	return &HistoryService{store: historylog.Store{Dir: dir}}
}

// Rename moves a renamed collection's history with it. It is for the collection
// service, not the frontend.
//
//wails:ignore
func (s *HistoryService) Rename(from, to string) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.Rename(from, to)
}

// Drop forgets a deleted collection's history, so that a later one of the same
// name does not get it. It is for the collection service, not the frontend.
//
//wails:ignore
func (s *HistoryService) Drop(collection string) error {
	if s == nil {
		return nil
	}
	return s.Clear(collection)
}
