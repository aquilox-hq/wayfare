package engine

import (
	"crypto/tls"
	"net/http/httptrace"
	"slices"
	"sync"
	"time"
)

// Phase is a part of a send that is timed.
type Phase string

// The phases of a send, in the order in which they run.
const (
	PhaseDNS      Phase = "DNS"
	PhaseTCP      Phase = "TCP"
	PhaseTLS      Phase = "TLS"
	PhaseWaiting  Phase = "Waiting"
	PhaseDownload Phase = "Download"
)

// Timing says when a phase ran, in milliseconds from the start of the send.
type Timing struct {
	Phase Phase   `json:"phase"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// recorder notes when each phase starts and ends. After a redirect it keeps
// the last request's phases only.
type recorder struct {
	start time.Time

	// The transport may call the hooks from several goroutines.
	mu     sync.Mutex
	begun  map[Phase]time.Time
	timing []Timing
	reused bool
}

func newRecorder() *recorder {
	return &recorder{start: time.Now(), begun: map[Phase]time.Time{}}
}

func (r *recorder) since(t time.Time) float64 {
	return float64(t.Sub(r.start)) / float64(time.Millisecond)
}

// begin keeps the first start, as several addresses may be dialled at once.
func (r *recorder) begin(p Phase) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.begun[p]; !ok {
		r.begun[p] = time.Now()
	}
}

// restart moves the start of a phase that is still running to now.
func (r *recorder) restart(p Phase) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.begun[p]; ok {
		r.begun[p] = time.Now()
	}
}

func (r *recorder) end(p Phase) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.endLocked(p, time.Now())
}

func (r *recorder) endLocked(p Phase, at time.Time) {
	from, ok := r.begun[p]
	if !ok {
		return
	}
	delete(r.begun, p)
	for _, t := range r.timing {
		if t.Phase == p {
			return
		}
	}
	r.timing = append(r.timing, Timing{p, r.since(from), r.since(at)})
}

func (r *recorder) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	clear(r.begun)
	r.timing = nil
	r.reused = false
}

func (r *recorder) got(info httptrace.GotConnInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reused = info.Reused
}

func (r *recorder) hooks() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		GetConn:  func(string) { r.reset() },
		GotConn:  r.got,
		DNSStart: func(httptrace.DNSStartInfo) { r.begin(PhaseDNS) },
		DNSDone:  func(httptrace.DNSDoneInfo) { r.end(PhaseDNS) },
		ConnectStart: func(string, string) {
			r.begin(PhaseTCP)
		},
		ConnectDone: func(_, _ string, err error) {
			if err == nil {
				r.end(PhaseTCP)
			}
		},
		TLSHandshakeStart: func() { r.begin(PhaseTLS) },
		TLSHandshakeDone:  func(tls.ConnectionState, error) { r.end(PhaseTLS) },
		// A server may reply before the whole body is sent, so waiting starts
		// with the headers and moves up once the body has gone.
		WroteHeaders:         func() { r.begin(PhaseWaiting) },
		WroteRequest:         func(httptrace.WroteRequestInfo) { r.restart(PhaseWaiting) },
		GotFirstResponseByte: func() { r.end(PhaseWaiting); r.begin(PhaseDownload) },
	}
}

// finish ends the download and returns the phases, the total time and whether
// the connection was reused.
func (r *recorder) finish() ([]Timing, float64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	r.endLocked(PhaseDownload, now)
	timing := append([]Timing{}, r.timing...)
	// A new connection may have been started while an old one became free;
	// what it did was not part of this send.
	if r.reused {
		timing = slices.DeleteFunc(timing, func(t Timing) bool {
			return t.Phase == PhaseDNS || t.Phase == PhaseTCP || t.Phase == PhaseTLS
		})
	}
	return timing, r.since(now), r.reused
}
