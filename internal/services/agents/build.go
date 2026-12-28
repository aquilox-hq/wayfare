// This file holds the tools that make and change requests, folders and
// collections.

package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wayfare/internal/core/agentrules"
	"wayfare/internal/services/collections"
	agentfile "wayfare/internal/store/agents"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
	"wayfare/internal/store/typedsecrets"
)

type nameIn struct {
	Name string `json:"name"`
}

type folderIn struct {
	Collection string `json:"collection"`
	Name       string `json:"name"`
}

type saveIn struct {
	Path       string `json:"path,omitempty" jsonschema:"the saved request to change; leave out to make a new one"`
	Revision   string `json:"revision,omitempty" jsonschema:"what get_request gave for it; needed to change one"`
	Collection string `json:"collection,omitempty" jsonschema:"for a new request"`
	Folder     string `json:"folder,omitempty" jsonschema:"for a new request: a folder of the collection, made if it is not there"`
	Request    edit   `json:"request" jsonschema:"for a new request, name and url are needed; for a change, give only what changes. A new name changes the path too"`
}

type renameIn struct {
	Path string `json:"path" jsonschema:"a collection (Shop), a folder (Shop/Orders) or the path of a request"`
	Name string `json:"name" jsonschema:"the new name"`
}

type moveIn struct {
	Path   string `json:"path" jsonschema:"the path of a request"`
	Folder string `json:"folder" jsonschema:"a folder of its collection, made if it is not there; empty for the top"`
}

type signInIn struct {
	Path   string `json:"path" jsonschema:"a collection (Shop) or a folder (Shop/Orders)"`
	SignIn signIn `json:"signIn"`
}

type importIn struct {
	Format collections.Format `json:"format" jsonschema:"openapi (version 3), postman, postman-environment, bruno (one OpenCollection YAML file) or wayfare"`
	Text   string             `json:"text" jsonschema:"the whole file"`
	Name   string             `json:"name,omitempty" jsonschema:"the name of the file"`
}

type pathOut struct {
	Path string `json:"path" jsonschema:"where it is now"`
}

type importOut struct {
	Collection   string   `json:"collection,omitempty"`
	Requests     int      `json:"requests"`
	Environments []string `json:"environments,omitempty"`
	Notes        []string `json:"notes,omitempty" jsonschema:"what could not be carried over"`
	NotAllowed   []string `json:"notAllowed,omitempty" jsonschema:"servers of these requests that agents may not send to yet. The user is asked in Wayfare (MCP server, then Servers) and may allow them while you go on; a send tells"`
}

// changes marks a tool that changes saved work, which can be undone.
func changes(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: title, DestructiveHint: no(), OpenWorldHint: no()}
}

func (s *AgentService) addBuild(server *mcp.Server) {
	tool(s, server, &mcp.Tool{Name: "create_collection", Annotations: changes("Make a collection"),
		Description: "Make an empty collection."}, s.createCollection)
	tool(s, server, &mcp.Tool{Name: "create_folder", Annotations: changes("Make a folder"),
		Description: "Make an empty folder in a collection."}, s.createFolder)
	tool(s, server, &mcp.Tool{Name: "save_request", Annotations: changes("Save a request"),
		Description: "Make a request, or change one that is saved, with its headers, body, sign-in, scripts and tests. It answers with the path, which a new name changes. If somebody else changed it since you read it, nothing is saved."}, s.saveRequest)
	tool(s, server, &mcp.Tool{Name: "rename", Annotations: changes("Rename"),
		Description: "Rename a collection, a folder or a request. Its path changes."}, s.rename)
	tool(s, server, &mcp.Tool{Name: "move_request", Annotations: changes("Move a request"),
		Description: "Move a request to another folder of its collection."}, s.moveRequest)
	tool(s, server, &mcp.Tool{Name: "set_sign_in", Annotations: changes("Set how a folder signs in"),
		Description: "Set how a collection or a folder signs in, for the requests in it whose sign-in is inherit. It answers with what is set now."}, s.setSignIn)
	tool(s, server, &mcp.Tool{Name: "import_collection", Annotations: changes("Import a collection"),
		Description: "Make a collection from the text of an OpenAPI, Postman, Bruno or Wayfare file. The environments that the file describes are made too, beside those there are, and named in the answer. Of an OpenAPI file, bodies hold sample values, variables may have none yet, and optional parameters are off, for you to fill in. Requests run in order of name, not of the file; see run_collection."}, s.importCollection)
}

// change makes a change that can be undone. scope is where it may be, as
// agentfile.Change has it, and changed is what the screen must read again.
func (s *AgentService) change(c *call, scope []string, changed Changed, do func() error) error {
	s.changeMu.Lock()
	defer s.changeMu.Unlock()
	done, err := s.changes.Do(agentfile.Change{Agent: c.agent, What: c.title, On: c.subject, Scope: scope}, do)
	// The collection service has taken these for changes of the user.
	s.app.Collections.Wrote(c.agent, done.Requests(false))
	s.emit(ChangedEvent, changed) // A change that failed may have done a part.
	return err
}

// inCollections is the scope of a path in the collections folder.
func inCollections(path string) string { return string(agentfile.Collections) + "/" + path }

var changedCollections = Changed{Collections: true}

func (s *AgentService) createCollection(_ context.Context, c *call, in nameIn) (pathOut, error) {
	name := strings.TrimSpace(in.Name)
	c.on(name)
	if _, taken, _ := s.library(name); taken.Name != "" || name == "" {
		return pathOut{}, fmt.Errorf("give the collection a name that is not taken, not %q", name)
	}
	// Its name is not checked yet, so the scope is all collections.
	return pathOut{name}, s.change(c, []string{string(agentfile.Collections)}, changedCollections, func() error {
		_, err := s.app.Collections.CreateCollection(name)
		return err
	})
}

func (s *AgentService) createFolder(_ context.Context, c *call, in folderIn) (pathOut, error) {
	_, collection, err := s.library(in.Collection)
	if err != nil || collection.Name == "" {
		return pathOut{}, errors.Join(err, needsCollection(in.Collection))
	}
	name := strings.TrimSpace(in.Name)
	c.on(collection.Name + "/" + name)
	return pathOut{collection.Name + "/" + name}, s.change(c, []string{inCollections(collection.Name)}, changedCollections, func() error {
		return s.app.Collections.CreateFolder(collection.Name, name)
	})
}

// needsCollection is the error of a call that names no collection.
func needsCollection(name string) error {
	if name == "" {
		return errors.New("name the collection")
	}
	return nil
}

func (s *AgentService) saveRequest(_ context.Context, c *call, in saveIn) (requestOut, error) {
	library, collection, err := s.library(in.Collection)
	if err != nil {
		return requestOut{}, err
	}
	mask, err := s.mask()
	if err != nil {
		return requestOut{}, err
	}
	if in.Path == "" {
		if err := needsCollection(collection.Name); err != nil {
			return requestOut{}, err
		}
		request, err := in.Request.apply(storage.Request{}, mask)
		if err != nil {
			return requestOut{}, err
		}
		c.on(request.Name)
		var made storage.Saved
		err = s.change(c, []string{inCollections(collection.Name)}, changedCollections, func() (err error) {
			made, err = s.app.Collections.Create(collection.Name, in.Folder, request)
			return err
		})
		if err != nil {
			return requestOut{}, err
		}
		return s.shown(made)
	}

	one, err := saved(library, in.Path)
	if err != nil {
		return requestOut{}, err
	}
	c.on(one.Request.Name)
	err = s.change(c, []string{inCollections(one.Collection)}, changedCollections, func() (err error) {
		var name string
		one, err = s.app.Collections.Change(one.Path, func(now storage.Request) (storage.Request, error) {
			// Looked at only here, as the user may save it while this waits for its turn.
			if in.Revision != revisionOf(now) {
				return now, errors.New("the request is not as you read it, or you gave no revision; read it again with get_request, and make your change to that")
			}
			next, err := in.Request.apply(now, mask)
			if err != nil {
				return now, err
			}
			// A secret that the user typed for one server is not for another that an
			// agent puts in its place.
			if field := next.SecretField(); field != nil && !storage.OnlyVariables(*field) && !typedsecrets.SameUse(now, next) {
				*field = ""
			}
			name = next.Name
			return next, nil
		})
		if err != nil || name == one.Request.Name {
			return err
		}
		one, err = s.app.Collections.Rename(one.Path, name)
		return err
	})
	if err != nil {
		return requestOut{}, err
	}
	return s.shown(one)
}

// kind is what a path in the listing names.
type kind int

const (
	noKind kind = iota
	aCollection
	aFolder
	aRequest
)

// kindOf finds a path in the listing.
func kindOf(library storage.Library, path string) (kind, error) {
	if _, err := saved(library, path); err == nil {
		return aRequest, nil
	}
	for _, c := range library.Collections {
		if c.Name == path {
			return aCollection, nil
		}
		if folder, inside := strings.CutPrefix(path, c.Name+"/"); inside && slices.Contains(c.Folders, folder) {
			return aFolder, nil
		}
	}
	return noKind, fmt.Errorf("there is no collection, folder or request at %q; list_requests gives their paths", path)
}

func (s *AgentService) rename(_ context.Context, c *call, in renameIn) (pathOut, error) {
	library, _, err := s.library("")
	if err != nil {
		return pathOut{}, err
	}
	what, err := kindOf(library, in.Path)
	if err != nil {
		return pathOut{}, err
	}
	c.on(in.Path)
	if what == aRequest {
		var one storage.Saved
		err := s.change(c, []string{inCollections(in.Path[:strings.LastIndex(in.Path, "/")])}, changedCollections, func() (err error) {
			one, err = s.app.Collections.Rename(in.Path, in.Name)
			return err
		})
		return pathOut{one.Path}, err
	}
	// renameFolder takes the last name of a path, so this would be lost there.
	if strings.Contains(in.Name, "/") {
		return pathOut{}, fmt.Errorf("%q cannot be used as a folder name", in.Name)
	}
	s.changeMu.Lock()
	defer s.changeMu.Unlock()
	var next string
	err = s.changes.DoRename(agentfile.Change{Agent: c.agent, What: c.title, On: c.subject}, func() (agentfile.Rename, error) {
		next, err = s.renameFolder(agentfile.Rename{From: in.Path, To: in.Name})
		return agentfile.Rename{From: in.Path, To: next}, err
	})
	s.emit(ChangedEvent, Changed{Collections: true, History: true, Runs: true})
	return pathOut{next}, err
}

// renameFolder gives a collection or a folder the last name of a path, and returns
// its new path.
func (s *AgentService) renameFolder(r agentfile.Rename) (string, error) {
	name := r.To[strings.LastIndex(r.To, "/")+1:]
	if strings.Contains(r.From, "/") {
		return s.app.Collections.RenameFolder(r.From, name)
	}
	return s.app.Collections.RenameCollection(r.From, name)
}

func (s *AgentService) moveRequest(_ context.Context, c *call, in moveIn) (pathOut, error) {
	library, _, err := s.library("")
	if err != nil {
		return pathOut{}, err
	}
	one, err := saved(library, in.Path)
	if err != nil {
		return pathOut{}, err
	}
	c.on(one.Request.Name)
	err = s.change(c, []string{inCollections(one.Collection)}, changedCollections, func() (err error) {
		one, err = s.app.Collections.Move(in.Path, in.Folder)
		return err
	})
	return pathOut{one.Path}, err
}

func (s *AgentService) setSignIn(_ context.Context, c *call, in signInIn) (signIn, error) {
	library, _, err := s.library("")
	if err != nil {
		return signIn{}, err
	}
	if what, err := kindOf(library, in.Path); err != nil || what == aRequest {
		return signIn{}, errors.Join(err, errors.New("give the path of a collection or a folder; save_request sets the sign-in of a request"))
	}
	c.on(in.Path)
	mask, err := s.mask()
	if err != nil {
		return signIn{}, err
	}
	to := editor{mask: mask}
	next := to.signIn(library.SignIns[in.Path], in.SignIn)
	if to.err != nil {
		return signIn{}, to.err
	}
	set := details{SignIn: signInOut(next, false)}.masked(mask)
	return set.SignIn, s.change(c, []string{inCollections(in.Path)}, changedCollections, func() error {
		return s.app.Collections.SetSignIn(in.Path, next)
	})
}

func (s *AgentService) importCollection(_ context.Context, c *call, in importIn) (importOut, error) {
	c.on(in.Name)
	var done collections.Transfer
	err := s.change(c, []string{string(agentfile.Collections), string(agentfile.Environments)}, Changed{Collections: true, Environments: true}, func() (err error) {
		done, err = s.app.Collections.ImportText(in.Format, in.Name, in.Text)
		return err
	})
	if err != nil {
		return importOut{}, err
	}
	out := importOut{done.Collection, done.Requests, done.Environments, done.Notes, nil}
	out.NotAllowed, err = s.askForImported(done)
	return out, err
}

// askForImported puts the servers of an import that agents may not send to before
// the user at once, rather than when the agent is done and its first send fails.
func (s *AgentService) askForImported(done collections.Transfer) ([]string, error) {
	library, err := s.app.Collections.List()
	if err != nil {
		return nil, err
	}
	list, err := s.app.Environments.List()
	if err != nil {
		return nil, err
	}
	library.Requests = slices.DeleteFunc(library.Requests, func(r storage.Saved) bool {
		return done.Collection == "" || !strings.HasPrefix(r.Path, done.Collection+"/")
	})
	// Another environment may have a variable of the same name, for another server.
	list.Environments = slices.DeleteFunc(list.Environments, func(e environment.Environment) bool {
		return !e.Protected && !slices.Contains(done.Environments, e.Name)
	})
	setup, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, server := range serversOf(library, list.Environments) {
		// serversOf always names this computer, whether the import uses it or not.
		if server == agentrules.LocalServer || slices.Contains(setup.Servers, server) {
			continue
		}
		if err := s.ask(server); err != nil {
			return nil, err
		}
		missing = append(missing, server)
	}
	return missing, nil
}
