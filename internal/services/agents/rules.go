// This file applies the rules that agents are kept to (internal/core/agentrules)
// to what the user has saved.

package agents

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/core/engine"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// environmentNamed returns the environment that an agent names, or the one in use
// in the app if it names none. A protected one is refused.
func (s *AgentService) environmentNamed(name string) (environment.Environment, error) {
	list, err := s.app.Environments.List()
	if err != nil {
		return environment.Environment{}, err
	}
	inUse := ""
	if name == "" {
		current, _ := s.app.Settings.Load() // It gives the defaults with an error, and so no environment.
		inUse = current.Environment
		if inUse == "" {
			return environment.Environment{}, nil
		}
	}
	for _, e := range list.Environments {
		if name != "" && !strings.EqualFold(e.Name, name) || name == "" && e.ID != inUse {
			continue
		}
		if e.Protected {
			return environment.Environment{}, fmt.Errorf("the environment %q is protected, so agents cannot use or change it", e.Name)
		}
		return e, nil
	}
	if name == "" {
		return environment.Environment{}, nil // The one in use was deleted, as for the user.
	}
	return environment.Environment{}, fmt.Errorf("there is no environment %q; list_environments gives their names", name)
}

// protectedHosts are the hosts named in the values of protected environments,
// those of variables that are off included.
func protectedHosts(all []environment.Environment) []string {
	var hosts []string
	for _, e := range all {
		if !e.Protected {
			continue
		}
		values := e.Values()
		for _, v := range e.Variables {
			text := strings.TrimSpace(engine.FillText(v.Value, values))
			// A bare name counts too, if it looks like one of a server.
			if !strings.Contains(text, "://") && (!strings.Contains(text, ".") && !strings.Contains(text, ":") || strings.ContainsAny(text, " @")) {
				continue
			}
			if u, err := engine.ParseURL(text); err == nil {
				hosts = append(hosts, agentrules.HostOf(u))
			}
		}
	}
	return hosts
}

// serversOf are the servers that saved requests use, with the variables of each
// environment that is not protected: what the list starts with.
func serversOf(library storage.Library, all []environment.Environment) []string {
	protected := agentrules.Servers{Protected: protectedHosts(all)}
	found := map[string]bool{agentrules.LocalServer: true}
	sets := []map[string]string{{}}
	for _, e := range all {
		if !e.Protected {
			sets = append(sets, e.Values())
		}
	}
	for _, saved := range library.Requests {
		addresses := []string{saved.Request.URL}
		if signIn := library.SignInFor(saved.Request, dirOf(saved)); signIn.Auth == storage.AuthOAuth2 {
			addresses = append(addresses, signIn.OAuth2.TokenURL)
		}
		for _, address := range addresses {
			for _, values := range sets {
				u, err := engine.ParseURL(engine.FillText(address, values))
				if err != nil || strings.ContainsAny(u.Host, "{}%") || protected.Judge(u) == agentrules.Protected {
					continue
				}
				found[agentrules.ServerOf(u)] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(found))
}

// dirOf is the folder a request is in, or else its collection.
func dirOf(saved storage.Saved) string {
	return saved.Path[:max(strings.LastIndex(saved.Path, "/"), 0)]
}

// mask knows every secret that is saved: the values of Secret variables, in all
// environments, and the secrets typed in requests. more are others, such as a
// token that was just sent.
func (s *AgentService) mask(more ...string) (agentrules.Mask, error) {
	list, err := s.app.Environments.List()
	if err != nil {
		return agentrules.Mask{}, err
	}
	library, err := s.app.Collections.List()
	if err != nil {
		return agentrules.Mask{}, err
	}
	known := more
	for _, e := range list.Environments {
		for _, v := range e.Variables {
			if v.Secret {
				known = append(known, v.Value)
			}
		}
	}
	for _, saved := range library.Requests {
		if secret := saved.Request.TypedSecret(); secret != "" {
			known = append(known, secret)
			if saved.Request.Auth == storage.AuthBasic {
				known = append(known, saved.Request.Basic.Username+":"+secret)
			}
		}
	}
	return agentrules.NewMask(known), nil
}

// withoutSecrets gives an error as an agent may read it.
func (s *AgentService) withoutSecrets(err error) error {
	mask, failed := s.mask()
	if failed != nil {
		return errors.New("it failed, and the reason may hold a secret, so it is not given")
	}
	return errors.New(mask.Text(err.Error()))
}
