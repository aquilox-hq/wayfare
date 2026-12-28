// Package agents is the service that lets AI agents use the app, through a
// server of MCP (the Model Context Protocol) on this computer.
package agents

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/application"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/services/bodies"
	"wayfare/internal/services/collections"
	"wayfare/internal/services/environments"
	"wayfare/internal/services/history"
	"wayfare/internal/services/requests"
	"wayfare/internal/services/runs"
	"wayfare/internal/services/settings"
	agentfile "wayfare/internal/store/agents"
)

// Services are those of the app that the tools of an agent call, so that an
// agent's work goes the same way as the user's.
type Services struct {
	Collections  *collections.CollectionService
	Environments *environments.EnvironmentService
	Requests     *requests.RequestService
	Runs         *runs.RunService
	History      *history.HistoryService
	Bodies       *bodies.BodyService
	Settings     *settings.SettingsService
}

// AgentService runs the MCP server.
type AgentService struct {
	app     Services
	store   agentfile.SetupStore
	changes agentfile.Changes
	version string
	emit    func(name string, data any)
	limit   agentrules.Limit
	tools   *mcp.Server

	// changeMu makes the changes of agents take turns.
	changeMu sync.Mutex

	setupMu sync.Mutex // Each change reads the setup, edits it and writes it.

	mu      sync.Mutex      // It guards what follows.
	keys    []agentfile.Key // A call must have one of them.
	server  *http.Server
	live    context.Context // It ends when the server is turned off, and every call with it.
	stop    context.CancelFunc
	problem string // Why the server could not start.
	active  map[int]*Activity
	stops   map[int]context.CancelFunc // They end the calls in active.
	nextID  int
	last    Seen
	recent  []sentBody
	carried []string // See remember.
}

// New makes the service, keeping its setup in store and what agents change in
// changes. It listens to nobody until Start or Turn.
func New(app Services, store agentfile.SetupStore, changes agentfile.Changes, version string) *AgentService {
	s := &AgentService{
		app: app, store: store, changes: changes, version: version,
		emit:   func(name string, data any) { application.Get().Event.Emit(name, data) },
		active: map[int]*Activity{}, stops: map[int]context.CancelFunc{},
	}
	s.tools = s.newTools()
	return s
}

// Start turns the server on if it was left on. It is for the app, as it starts.
//
//wails:ignore
func (s *AgentService) Start() {
	setup, err := s.store.Load()
	if err != nil {
		s.failed(err)
		return
	}
	if setup.On {
		s.listen(setup)
	}
}

// ServiceShutdown ends the calls going on, as the app quits.
//
//wails:ignore
func (s *AgentService) ServiceShutdown() error {
	return s.close()
}

func (s *AgentService) failed(err error) {
	s.mu.Lock()
	s.problem = err.Error()
	s.mu.Unlock()
}

// listen starts the server as it is set up. A failure is kept for Status, as the
// user must see it, and the app goes on without the server.
func (s *AgentService) listen(setup agentfile.Setup) {
	if len(setup.Keys) == 0 {
		s.failed(errors.New("the keys of the MCP server could not be decrypted; add a new one under Connect"))
		return
	}
	// This computer alone can reach the address.
	listener, err := net.Listen("tcp", addressOf(setup.Port))
	if err != nil {
		s.failed(fmt.Errorf("the port %d cannot be used, perhaps as another program has it: %w", setup.Port, err))
		return
	}
	live, stop := context.WithCancel(context.Background())
	server := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 10 * time.Second}
	s.mu.Lock()
	s.server, s.live, s.stop, s.keys, s.problem = server, live, stop, setup.Keys, ""
	s.mu.Unlock()
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			s.failed(err)
			s.changed()
		}
	}()
}

// close stops the server and every call going on.
func (s *AgentService) close() error {
	s.mu.Lock()
	server, stop := s.server, s.stop
	s.server, s.stop, s.keys, s.problem = nil, nil, nil, ""
	bodies := s.recent
	s.recent, s.carried = nil, nil
	s.mu.Unlock()
	s.release(bodies)
	if server == nil {
		return nil
	}
	stop()
	return server.Close()
}
