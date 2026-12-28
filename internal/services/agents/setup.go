// This file is what the screen asks of the service, and what the user can change.

package agents

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"time"

	"wayfare/internal/core/agentrules"
	agentfile "wayfare/internal/store/agents"
)

// Status is how the server is.
type Status struct {
	// Enabled says that the feature is available. The server is on only if On is set too.
	Enabled bool `json:"enabled"`
	On      bool `json:"on"` // On is what the user chose; Problem says if it did not work.
	// Problem says why the server is not answering, though it is on.
	Problem string `json:"problem"`
	Port    int    `json:"port"`
	Address string `json:"address"`
	Last    Seen   `json:"last"`
	// Active are the calls going on, the oldest first.
	Active []Activity `json:"active"`
	// Started says that the server was turned on at least once.
	Started bool     `json:"started"`
	Servers []string `json:"servers"`
	Asked   []string `json:"asked"`
	// Sent is how many requests agents sent in the last hour, of MaxSent.
	Sent    int `json:"sent"`
	MaxSent int `json:"maxSent"`
}

// Status returns how the server is now.
func (s *AgentService) Status() (Status, error) {
	setup, err := s.store.Load()
	s.mu.Lock()
	defer s.mu.Unlock()
	status := Status{
		Enabled: setup.Enabled, On: setup.On, Problem: s.problem, Port: setup.Port, Address: "http://" + addressOf(setup.Port) + Path, Last: s.last,
		Active: []Activity{}, Started: setup.Started, Servers: setup.Servers, Asked: setup.Asked,
		Sent: s.limit.Sent(time.Now()), MaxSent: agentrules.MaxPerHour,
	}
	for _, id := range slices.Sorted(maps.Keys(s.active)) {
		status.Active = append(status.Active, *s.active[id])
	}
	return status, err
}

// configure edits the setup as it is on disk now, and saves it.
func (s *AgentService) configure(edit func(*agentfile.Setup) error) (agentfile.Setup, error) {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	setup, err := s.store.Load()
	if err != nil {
		return setup, err
	}
	if err := edit(&setup); err != nil {
		return setup, err
	}
	return setup, s.store.Save(setup)
}

// restart puts a changed setup to use. Every call going on ends.
func (s *AgentService) restart(setup agentfile.Setup) error {
	err := s.close()
	if setup.On {
		s.listen(setup)
	}
	s.changed()
	return err
}

// suggested are the servers that the list starts with.
func (s *AgentService) suggested() ([]string, error) {
	library, err := s.app.Collections.List()
	if err != nil {
		return nil, err
	}
	list, err := s.app.Environments.List()
	if err != nil {
		return nil, err
	}
	return serversOf(library, list.Environments), nil
}

// Enable makes the feature available or takes it away. It never turns the server
// on, but disabling turns it off, which ends every call going on. The first time,
// the key is made and the list of servers is filled with those that the saved
// requests use, so that the user can set up an agent and change the list before
// turning the server on.
func (s *AgentService) Enable(enabled bool) error {
	var suggested []string
	if enabled {
		var err error
		if suggested, err = s.suggested(); err != nil {
			return err
		}
	}
	setup, err := s.configure(func(setup *agentfile.Setup) error {
		setup.Enabled = enabled
		if !enabled {
			setup.On = false
			return nil
		}
		if setup.Key == "" {
			setup.Key = agentfile.NewKey()
		}
		if !setup.Listed {
			setup.Listed, setup.Servers = true, suggested
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.restart(setup)
}

// Turn turns the server on or off, if the feature is enabled. Turning it off ends
// every call going on.
func (s *AgentService) Turn(on bool) error {
	setup, err := s.configure(func(setup *agentfile.Setup) error {
		if on && !setup.Enabled {
			return errors.New("the MCP server is disabled; enable it in Settings, under Extensions")
		}
		setup.On = on
		setup.Started = setup.Started || on
		// The key is empty if it could not be decrypted.
		if on && setup.Key == "" {
			setup.Key = agentfile.NewKey()
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.restart(setup)
}

// SetPort moves the server to another port. Agents must then be set up again.
func (s *AgentService) SetPort(port int) error {
	if port < 1024 || port > 65535 {
		return errors.New("the port must be from 1024 to 65535")
	}
	setup, err := s.configure(func(setup *agentfile.Setup) error { setup.Port = port; return nil })
	if err != nil {
		return err
	}
	return s.restart(setup)
}

// Key returns the key that agents send, for the setup that the user copies.
func (s *AgentService) Key() (string, error) {
	setup, err := s.store.Load()
	return setup.Key, err
}

// NewKey makes a new key, so that every agent set up before is cut off.
func (s *AgentService) NewKey() error {
	setup, err := s.configure(func(setup *agentfile.Setup) error { setup.Key = agentfile.NewKey(); return nil })
	if err != nil {
		return err
	}
	return s.restart(setup)
}

// Allow lets agents send to a server, given as agentrules.ServerOf names it or as
// an address.
func (s *AgentService) Allow(server string) error {
	if server != agentrules.LocalServer {
		u, err := url.Parse(server)
		if err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("%q is not the address of a server, such as https://api.example.com", server)
		}
		server = agentrules.ServerOf(u)
	}
	_, err := s.configure(func(setup *agentfile.Setup) error {
		setup.Asked = without(setup.Asked, server)
		setup.Servers = append(without(setup.Servers, server), server)
		slices.Sort(setup.Servers)
		return nil
	})
	s.changed()
	return err
}

// Disallow takes a server off the list, or off those that were asked for.
func (s *AgentService) Disallow(server string) error {
	_, err := s.configure(func(setup *agentfile.Setup) error {
		setup.Servers, setup.Asked = without(setup.Servers, server), without(setup.Asked, server)
		return nil
	})
	s.changed()
	return err
}

// AllowMore lets agents send again after they reached the limit of an hour.
func (s *AgentService) AllowMore() {
	s.limit.Reset()
	s.changed()
}

// Stop ends a call that is going on.
func (s *AgentService) Stop(id int) {
	s.mu.Lock()
	stop := s.stops[id]
	s.mu.Unlock()
	if stop != nil {
		stop()
	}
}

// maxAsked is how many refused servers are kept for the user to allow, so that an
// agent cannot fill the list.
const maxAsked = 20

// ask notes a server that an agent was refused.
func (s *AgentService) ask(server string) error {
	_, err := s.configure(func(setup *agentfile.Setup) error {
		if !slices.Contains(setup.Asked, server) {
			setup.Asked = append(setup.Asked, server)
			setup.Asked = setup.Asked[max(len(setup.Asked)-maxAsked, 0):]
		}
		return nil
	})
	s.changed()
	return err
}

func without(list []string, one string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(s string) bool { return s == one })
}
