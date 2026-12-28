// This file keeps which agents are at work, for the user to see and stop.

package agents

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	// StatusEvent tells the screen that Status has changed.
	StatusEvent = "mcp:status"
	// ChangedEvent tells the screen that an agent changed what it shows.
	ChangedEvent = "mcp:changed"
	// longestName is how much of an agent's name is shown.
	longestName = 40
	// noName is an agent that does not say what it is. The console knows it (`sentBy` in lib/console.ts).
	noName = "an agent"
)

func init() {
	application.RegisterEvent[application.Void](StatusEvent)
	application.RegisterEvent[Changed](ChangedEvent)
}

// Changed says what an agent changed, so that the screen reads it again.
type Changed struct {
	Collections  bool `json:"collections"`
	Environments bool `json:"environments"`
	History      bool `json:"history"`
	Runs         bool `json:"runs"`
}

// Activity is a call of an agent that is going on.
type Activity struct {
	ID    int    `json:"id"`
	Agent string `json:"agent"`
	// What is the tool's title, such as "Run a collection", and On what it works
	// on, such as the collection's name.
	What string `json:"what"`
	On   string `json:"on"`
	// Done and Total count the requests of a run. Total is 0 for any other call.
	Done  int `json:"done"`
	Total int `json:"total"`
	// Key is the number of the key it came with.
	Key int `json:"key"`
}

// Seen is the last that was heard from an agent.
type Seen struct {
	Agent string `json:"agent"` // Agent is empty if none has called yet.
	At    int64  `json:"at"`    // At is in milliseconds since 1970.
	Key   int    `json:"key"`   // Key is the number of the key it came with.
}

// call is one call of a tool, as the tool sees it.
type call struct {
	service *AgentService
	id      int
	agent   string
	title   string // The tool's, such as "Delete".
	subject string // What it works on.
	request *mcp.CallToolRequest
}

// begin notes a call, and returns the context it works in and what ends it.
func (s *AgentService) begin(ctx context.Context, r *mcp.CallToolRequest, what string) (context.Context, *call, func()) {
	ctx, cancel := context.WithCancel(ctx)
	c := &call{service: s, agent: nameOf(r), title: what, request: r}
	s.mu.Lock()
	s.nextID++
	c.id = s.nextID
	key := 0
	if r.Extra != nil {
		key = s.keyOf(r.Extra.Header)
	}
	s.active[c.id] = &Activity{ID: c.id, Agent: c.agent, What: what, Key: key}
	s.stops[c.id] = cancel
	live := s.live
	s.mu.Unlock()
	if key == 0 {
		cancel() // Its key was removed since the door let it in.
	}
	detach := func() bool { return true }
	if live != nil {
		detach = context.AfterFunc(live, cancel)
	}
	s.changed()
	return ctx, c, func() {
		detach()
		cancel()
		s.mu.Lock()
		delete(s.active, c.id)
		delete(s.stops, c.id)
		s.last = Seen{Agent: c.agent, At: time.Now().UnixMilli(), Key: key}
		s.mu.Unlock()
		s.changed()
	}
}

// on says what the call works on.
func (c *call) on(what string) {
	c.subject = what
	c.service.mu.Lock()
	if a := c.service.active[c.id]; a != nil {
		a.On = what
	}
	c.service.mu.Unlock()
	c.service.changed()
}

// progress says how far a run is, to the screen and to the agent. An agent ends
// a call that is silent for long.
func (c *call) progress(ctx context.Context, done, total int, message string) {
	c.service.mu.Lock()
	if a := c.service.active[c.id]; a != nil {
		a.Done, a.Total = done, total
	}
	c.service.mu.Unlock()
	c.service.changed()
	if token := c.request.Params.GetProgressToken(); token != nil {
		// An agent that cannot be told is gone, which ends the call by itself.
		_ = c.request.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
			ProgressToken: token, Progress: float64(done), Total: float64(total), Message: message,
		})
	}
}

// changed tells the screen that Status has changed.
func (s *AgentService) changed() {
	s.emit(StatusEvent, nil)
}

// nameOf is what the user sees an agent called: what it says of itself, or else
// the program in its User-Agent, as an older protocol gives the name only at the
// start. It proves nothing, so nothing is decided by it.
func nameOf(r *mcp.CallToolRequest) string {
	if info := r.ClientInfo(); info != nil {
		if name := shown(info.Title); name != "" {
			return name
		}
		if name := shown(words(info.Name)); name != "" {
			return name
		}
	}
	if r.Extra != nil {
		program, _, _ := strings.Cut(r.Extra.Header.Get("User-Agent"), "/")
		// The name of a library, such as Go-http-client, says nothing of the agent.
		if name := shown(words(program)); name != "" && !strings.Contains(strings.ToLower(name), "http") {
			return name
		}
	}
	return noName
}

// words writes a technical name, such as some-agent, as words.
func words(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || unicode.IsSpace(r) })
	for i, part := range parts {
		letters := []rune(part)
		letters[0] = unicode.ToUpper(letters[0])
		parts[i] = string(letters)
	}
	return strings.Join(parts, " ")
}

// shown is a name in one line, and not a long one.
func shown(name string) string {
	name = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, name)), " ")
	if letters := []rune(name); len(letters) > longestName {
		return string(letters[:longestName-1]) + "…"
	}
	return name
}
