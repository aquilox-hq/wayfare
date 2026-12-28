package agentrules

import (
	"fmt"
	"sync"
	"time"
)

// MaxPerHour is how many requests agents may send in an hour, all together.
const MaxPerHour = 5000

// Limit counts what agents send, so that one caught in a loop is stopped. The
// zero value is ready to use.
type Limit struct {
	mu    sync.Mutex
	sends []batch // The oldest is first.
}

type batch struct {
	at    time.Time
	count int
}

// Take counts a number of sends, or refuses them all if they are more than what
// is left of the hour before now.
func (l *Limit) Take(now time.Time, count int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	sent := 0
	kept := l.sends[:0]
	for _, b := range l.sends {
		if now.Sub(b.at) < time.Hour {
			kept = append(kept, b)
			sent += b.count
		}
	}
	l.sends = kept
	if sent+count > MaxPerHour {
		return fmt.Errorf("agents may send %d requests in an hour, and %d are left; the user can allow more in Wayfare's MCP server dialog", MaxPerHour, MaxPerHour-sent)
	}
	l.sends = append(l.sends, batch{now, count})
	return nil
}

// Reset lets agents send as if they had sent nothing.
func (l *Limit) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sends = nil
}
