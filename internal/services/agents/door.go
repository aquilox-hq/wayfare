// This file is what a call passes before it reaches a tool.

package agents

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"net/url"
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

// handler answers the calls that have the key.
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
		// one that has the key.
		if origin := r.Header.Get("Origin"); origin != "" && !fromHere(origin) {
			http.Error(w, "Web pages cannot use Wayfare.", http.StatusForbidden)
			return
		}
		if !s.hasKey(r) {
			http.Error(w, "Wrong or missing key. Copy the setup again from Wayfare's MCP server dialog.", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// fromHere says whether an Origin is this computer.
func fromHere(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()
}

func (s *AgentService) hasKey(r *http.Request) bool {
	s.mu.Lock()
	key := s.key
	s.mu.Unlock()
	given, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return found && key != "" && subtle.ConstantTimeCompare([]byte(given), []byte(key)) == 1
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
