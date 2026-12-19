package engine

// How fast a send is, and how much memory it takes, with the bodies of the
// performance plan: 50 MB of JSON, an array of 10,000 items, and a stream that
// arrives slowly. The benchmarks measure (go test -bench . ./internal/core/engine);
// TestSpeed fails when a send gets clearly slower or larger.

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"
)

const (
	largeSize   = 50 << 20
	manyItems   = 10_000
	streamParts = 20
	streamGap   = 10 * time.Millisecond
)

// largeJSON is about 50 MB of JSON: an array of small objects.
func largeJSON() []byte {
	var b bytes.Buffer
	b.WriteByte('[')
	for n := 0; b.Len() < largeSize; n++ {
		if n > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"name":"user %d","email":"user%d@example.com","active":true,"tags":["a","b","c"]}`, n, n, n)
	}
	b.WriteByte(']')
	return b.Bytes()
}

// manyJSON is an array of 10,000 items, about 1 MB.
func manyJSON() []byte {
	var b bytes.Buffer
	b.WriteByte('[')
	for n := range manyItems {
		if n > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"title":"item %d","done":false}`, n, n)
	}
	b.WriteByte(']')
	return b.Bytes()
}

// The bodies are made once, and only by what uses them: making 50 MB takes
// longer than sending it.
var (
	largeBody = sync.OnceValue(largeJSON)
	manyBody  = sync.OnceValue(manyJSON)
)

func serveBytes(tb testing.TB, body []byte) *httptest.Server {
	tb.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	tb.Cleanup(server.Close)
	return server
}

// serveStream sends a chunk every streamGap, so the body takes about 200 ms to arrive.
func serveStream(tb testing.TB) *httptest.Server {
	tb.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for n := range streamParts {
			fmt.Fprintf(w, `{"part":%d}`+"\n", n)
			w.(http.Flusher).Flush()
			time.Sleep(streamGap)
		}
	}))
	tb.Cleanup(server.Close)
	return server
}

func sendTo(tb testing.TB, url string) Response {
	tb.Helper()
	response, err := new(Sender).Send(context.Background(), Request{Method: http.MethodGet, URL: url})
	if err != nil {
		tb.Fatal(err)
	}
	return response
}

func BenchmarkSendLargeJSON(b *testing.B) {
	server := serveBytes(b, largeBody())
	b.SetBytes(int64(len(largeBody())))
	b.ReportAllocs()
	for b.Loop() {
		sendTo(b, server.URL)
	}
}

func BenchmarkSendManyItems(b *testing.B) {
	server := serveBytes(b, manyBody())
	b.SetBytes(int64(len(manyBody())))
	b.ReportAllocs()
	for b.Loop() {
		sendTo(b, server.URL)
	}
}

func BenchmarkSendSlowStream(b *testing.B) {
	server := serveStream(b)
	b.ReportAllocs()
	for b.Loop() {
		sendTo(b, server.URL)
	}
}

// fastest is the shortest of a few runs of do, as the others were slowed by
// something else on the machine.
func fastest(runs int, do func()) time.Duration {
	best := time.Duration(1<<63 - 1)
	for range runs {
		start := time.Now()
		do()
		best = min(best, time.Since(start))
	}
	return best
}

// allocated is how many bytes do asks for, freed or not.
func allocated(do func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	do()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// The ceilings leave room above what was measured on 20 December 2026, so
// that only a clear loss fails. Time is measured against plain Go reading the
// same body from the same server, so the test does not depend on how fast the
// machine is; memory does not depend on it either.
const (
	// A send of 50 MB took 0.6 to 1 times as long as reading it. The ceiling
	// also leaves room for writing the body to disk (performance plan, step 2).
	maxSlowdown = 3
	// A send of 50 MB allocated 16 MB while Body held 5 MiB, and 5.8 MB since
	// it holds 1.5 MB (performance plan, step 3).
	maxLargeAlloc = 12 << 20
	// A send of 10,000 items (about 1 MB) allocated 1.5 MB.
	maxManyAlloc = 4 << 20
	// A send of the stream took 22 ms longer than the stream.
	maxStreamDelay = 150 * time.Millisecond
)

func TestSpeed(t *testing.T) {
	// Shared CI machines vary, so this runs on one system only, and not with -short.
	if runtime.GOOS != "linux" || testing.Short() {
		t.Skip("measured on Linux only")
	}

	t.Run("50 MB of JSON", func(t *testing.T) {
		server := serveBytes(t, largeBody())
		read := fastest(3, func() {
			res, err := http.Get(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = io.Copy(io.Discard, res.Body)
			_ = res.Body.Close()
		})
		sent := fastest(3, func() { sendTo(t, server.URL) })
		if sent > maxSlowdown*read {
			t.Errorf("a send took %v, more than %d times the %v of reading the body", sent, maxSlowdown, read)
		}
		if used := allocated(func() { sendTo(t, server.URL) }); used > maxLargeAlloc {
			t.Errorf("a send allocated %d MB, more than %d MB", used>>20, maxLargeAlloc>>20)
		}
	})

	t.Run("10,000 items", func(t *testing.T) {
		server := serveBytes(t, manyBody())
		if used := allocated(func() { sendTo(t, server.URL) }); used > maxManyAlloc {
			t.Errorf("a send allocated %d MB, more than %d MB", used>>20, maxManyAlloc>>20)
		}
	})

	t.Run("a slow stream", func(t *testing.T) {
		server := serveStream(t)
		stream := streamParts * streamGap
		if sent := fastest(3, func() { sendTo(t, server.URL) }); sent > stream+maxStreamDelay {
			t.Errorf("a send took %v, more than %v after the %v the stream takes", sent, maxStreamDelay, stream)
		}
	})
}
