// This file is what a call passes before it reaches a tool.

package agents

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Path is where the server answers.
const Path = "/mcp"

// maxCall is the longest call that is read: an imported file, and some room.
const maxCall = 52 << 20

func addressOf(port int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}

// handler answers the calls that have a key.
func (s *AgentService) handler() http.Handler {
	// Stateless, as the protocol is since 2026-07-28: each call stands alone. The
	// library refuses a Host that is not this computer's.
	calls := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s.tools }, &mcp.StreamableHTTPOptions{
		Stateless: true, PropagateRequestCancellation: true, MaxRequestBodyBytes: maxCall,
	})
	mux := http.NewServeMux()
	mux.Handle(Path, calls)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only a browser sends an Origin, and no web page may use the server, even
		// one that has a key or that comes from this computer.
		if r.Header.Get("Origin") != "" {
			http.Error(w, "Web pages cannot use Wayfare.", http.StatusForbidden)
			return
		}
		s.mu.Lock()
		key := s.keyOf(r.Header)
		s.mu.Unlock()
		if key == 0 {
			http.Error(w, "Wrong or missing key. Copy the setup again from Wayfare's MCP server dialog.", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// keyOf is the number of the key that a call has, or 0 if it has none that lets it
// in. s.mu must be held.
func (s *AgentService) keyOf(h http.Header) int {
	given, found := strings.CutPrefix(h.Get("Authorization"), "Bearer ")
	if !found {
		return 0
	}
	for _, key := range s.keys {
		if key.Text != "" && subtle.ConstantTimeCompare([]byte(given), []byte(key.Text)) == 1 {
			return key.ID
		}
	}
	return 0
}

// tool adds a tool whose calls are seen while they go on, end when the server is
// turned off, and give no secret away. do gets the call's context, which is
// cancelled in each of these cases, and the call.
func tool[In, Out any](s *AgentService, server *mcp.Server, t *mcp.Tool, do func(context.Context, *call, In) (Out, error)) {
	mcp.AddTool(server, t, func(ctx context.Context, r *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		ctx, c, end := s.begin(ctx, r, t.Annotations.Title)
		defer end()
		out, err := do(ctx, c, in)
		if ctx.Err() != nil {
			err = errors.New("the call was stopped, in Wayfare or by you")
		}
		if err != nil {
			err = s.withoutSecrets(err)
		}
		return nil, out, err
	})
}
