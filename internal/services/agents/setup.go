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
	// Keys are the keys, in the order they were made, without their text. The screen
	// asks for that only as the user shows or copies it.
	Keys       []KeyName `json:"keys"`
	MaxKeys    int       `json:"maxKeys"`
	MaxKeyName int       `json:"maxKeyName"`
	Last       Seen      `json:"last"`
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

// KeyName tells a key from the others, without giving it away.
type KeyName struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Status returns how the server is now.
func (s *AgentService) Status() (Status, error) {
	setup, err := s.store.Load()
	s.mu.Lock()
	defer s.mu.Unlock()
	status := Status{
		Enabled: setup.Enabled, On: setup.On, Problem: s.problem, Port: setup.Port, Address: "http://" + addressOf(setup.Port) + Path, Last: s.last,
		Active: []Activity{}, Started: setup.Started, Servers: setup.Servers, Asked: setup.Asked,
		Sent: s.limit.Sent(time.Now()), MaxSent: agentrules.MaxPerHour, Keys: []KeyName{}, MaxKeys: agentfile.MaxKeys, MaxKeyName: agentfile.MaxKeyName,
	}
	for _, key := range setup.Keys {
		status.Keys = append(status.Keys, KeyName{ID: key.ID, Name: key.Name})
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
// a key is made and the list of servers is filled with those that the saved
// requests use, so that the user can set up an agent and change the list before
// turning the server on.
func (s *AgentService) Enable(enabled bool) error {
	setup, err := s.configure(func(setup *agentfile.Setup) error {
		setup.Enabled = enabled
		if !enabled {
			setup.On = false
			return nil
		}
		if len(setup.Keys) == 0 {
			if err := setup.AddKey(agentfile.FirstKeyName); err != nil {
				return err
			}
		}
		if !setup.Listed {
			suggested, err := s.suggested()
			if err != nil {
				return err
			}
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
		// There is none if they could not be decrypted.
		if on && len(setup.Keys) == 0 {
			return setup.AddKey(agentfile.FirstKeyName)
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

// Key returns a key, for the user to see or copy.
func (s *AgentService) Key(id int) (string, error) {
	setup, err := s.store.Load()
	if err != nil {
		return "", err
	}
	for _, key := range setup.Keys {
		if key.ID == id {
			return key.Text, nil
		}
	}
	return "", fmt.Errorf("there is no key %d", id)
}

// AddKey makes one more key, under a name of its own. The agents that have another go on.
func (s *AgentService) AddKey(name string) error {
	setup, err := s.configure(func(setup *agentfile.Setup) error { return setup.AddKey(name) })
	if err != nil {
		return err
	}
	if setup.On && len(setup.Keys) == 1 {
		return s.restart(setup) // It could not start without a key.
	}
	s.useKeys(setup.Keys)
	return nil
}

// DeleteKey deletes a key, which cuts off the agents that have it and no other.
// The last one stays, as nobody could connect without it.
func (s *AgentService) DeleteKey(id int) error {
	setup, err := s.configure(func(setup *agentfile.Setup) error {
		left := slices.DeleteFunc(slices.Clone(setup.Keys), func(k agentfile.Key) bool { return k.ID == id })
		if len(left) == 0 {
			return errors.New("the last key cannot be deleted; add another first")
		}
		setup.Keys = left
		return nil
	})
	if err != nil {
		return err
	}
	s.useKeys(setup.Keys)
	return nil
}

// useKeys has the server take these keys from now on, and ends the calls that came
// with any other.
func (s *AgentService) useKeys(keys []agentfile.Key) {
	s.mu.Lock()
	if s.server != nil {
		s.keys = keys
	}
	for id, call := range s.active {
		if !slices.ContainsFunc(keys, func(k agentfile.Key) bool { return k.ID == call.Key }) {
			s.stops[id]()
		}
	}
	s.mu.Unlock()
	s.changed()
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
