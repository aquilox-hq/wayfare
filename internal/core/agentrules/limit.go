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
	sent := l.sent(now)
	if sent+count > MaxPerHour {
		return fmt.Errorf("agents may send %d requests in an hour, and %d are left; the user can allow more in Wayfare: MCP server, then Servers", MaxPerHour, MaxPerHour-sent)
	}
	l.sends = append(l.sends, batch{now, count})
	return nil
}

// GiveBack takes off what Take counted at a time but was not sent after all, as
// when a run was stopped.
func (l *Limit) GiveBack(at time.Time, count int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	// After a Reset, there is nothing to take it off.
	for i := range l.sends {
		if l.sends[i].at.Equal(at) {
			l.sends[i].count -= count
			return
		}
	}
}

// Sent is how many were counted in the hour before now.
func (l *Limit) Sent(now time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.sent(now)
}

// sent counts those of the last hour, and forgets the others.
func (l *Limit) sent(now time.Time) int {
	sent := 0
	kept := l.sends[:0]
	for _, b := range l.sends {
		if now.Sub(b.at) < time.Hour {
			kept = append(kept, b)
			sent += b.count
		}
	}
	l.sends = kept
	return sent
}

// Reset lets agents send as if they had sent nothing.
func (l *Limit) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sends = nil
}
