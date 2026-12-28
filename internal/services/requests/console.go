package requests

import (
	"context"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"wayfare/internal/core/bodytools"
	"wayfare/internal/core/engine"
	"wayfare/internal/core/script"
	"wayfare/internal/core/sending"
)

// ConsoleEvent is pushed after each send, a single one or a run's, for the
// console. The console keeps what it is sent in memory only.
const ConsoleEvent = "console:entry"

// MaxConsoleBody is the most of a body, in bytes, that an entry holds. The
// console keeps hundreds of entries, so it holds only the start of each body.
const MaxConsoleBody = 32 << 10

func init() {
	application.RegisterEvent[ConsoleEntry](ConsoleEvent)
}

// ConsoleEntry is one send, as the console shows it. It holds what was really
// sent, secrets included, so it is never written to disk.
type ConsoleEntry struct {
	// At is when the send started, in milliseconds since 1970.
	At int64 `json:"at"`
	// Agent is the AI agent that sent it, or empty for the user.
	Agent string `json:"agent"`
	// Method and URL are the request's with its variables filled, the URL
	// without any user name or password.
	Method string `json:"method"`
	URL    string `json:"url"`
	// Body describes what the request sent, its variables filled: a body as it
	// is written, a form as it is encoded, a line for each field of a
	// multipart form, and the name of a file sent. It holds at most
	// MaxConsoleBody bytes, and BodySize says how long it is in whole.
	Body     string `json:"body"`
	BodySize int    `json:"bodySize"`
	// Response is what came back, with Hops, or why nothing did, in Failure.
	// Its Body holds at most MaxConsoleBody bytes of text, and is empty for any
	// other kind of body; Size is still the whole body's.
	Response engine.Response `json:"response"`
	// Pre and Tests are the console lines of each script. TestsError says why
	// the Tests script could not run to its end. A Before script that fails
	// stops the send, so its error is the response's Failure.
	Pre        []script.Log `json:"pre"`
	Tests      []script.Log `json:"tests"`
	TestsError string       `json:"testsError"`
	// Results are the tests both scripts ran, the Before script's first.
	Results []script.Test `json:"results"`
}

type agentKey struct{}

// ByAgent marks what is sent with a context as sent by an AI agent, for the console.
func ByAgent(ctx context.Context, agent string) context.Context {
	return context.WithValue(ctx, agentKey{}, agent)
}

// EmitConsole sends an entry to the frontend as a ConsoleEvent. internal/app
// gives it to New; tests give none.
func EmitConsole(entry ConsoleEntry) {
	application.Get().Event.Emit(ConsoleEvent, entry)
}

// consoleEntry makes the entry of a send that started at a time. request is
// what was sent, with its variables filled.
func consoleEntry(at time.Time, request engine.Request, sent sending.Sent) ConsoleEntry {
	body := sentBody(request)
	entry := ConsoleEntry{
		At:       at.UnixMilli(),
		Method:   request.Method,
		URL:      withoutPassword(request.URL),
		Body:     cut(body),
		BodySize: len(body),
		Response: sent.Response,
		Pre:      []script.Log{},
		Tests:    []script.Log{},
		Results:  []script.Test{},
	}

	// The whole body is released when its tab moves on, so the entry must not
	// name it; and a body that is not text means nothing as text.
	entry.Response.BodyID = ""
	if entry.Response.Kind == bodytools.KindText {
		entry.Response.Body = cut(entry.Response.Body)
	} else {
		entry.Response.Body = ""
	}
	entry.Response.Shown = int64(len(entry.Response.Body))

	if sent.Pre != nil {
		entry.Pre = sent.Pre.Logs
		entry.Results = append(entry.Results, sent.Pre.Tests...)
	}
	if sent.Tests != nil {
		entry.Tests, entry.TestsError = sent.Tests.Logs, sent.Tests.Error
		entry.Results = append(entry.Results, sent.Tests.Tests...)
	}
	return entry
}

// sentBody describes the body a request sends. A file is named, never read:
// its contents may be large, or not text at all.
func sentBody(r engine.Request) string {
	switch r.Encoding {
	case engine.EncodingURL:
		return engine.FormBody(r.Fields)
	case engine.EncodingMultipart:
		lines := make([]string, len(r.Fields))
		for i, f := range r.Fields {
			if f.IsFile {
				lines[i] = f.Key + ": file " + filepath.Base(f.Value)
			} else {
				lines[i] = f.Key + ": " + f.Value
			}
		}
		return strings.Join(lines, "\n")
	case engine.EncodingFile:
		if r.File == "" {
			return ""
		}
		return "File " + filepath.Base(r.File)
	default:
		return r.Body
	}
}

// cut keeps the start of a text, up to MaxConsoleBody bytes, without
// splitting a character.
func cut(text string) string {
	if len(text) <= MaxConsoleBody {
		return text
	}
	return string(bodytools.WholeRunes([]byte(text[:MaxConsoleBody])))
}

// withoutPassword shows an address as the response's URL and Hops do
// (engine.Address). One that cannot be read is kept as it is.
func withoutPassword(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	return engine.Address(u)
}
