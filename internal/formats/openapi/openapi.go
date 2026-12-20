// Package openapi reads an OpenAPI 3 file as a collection and an environment to
// send it with. The file is not trusted: nothing outside it is read, and no
// secret and no file path is taken from it. It reads only what a request needs,
// and does not check that the file follows the specification.
package openapi

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// The variables an import makes, named in requests as {{name}}.
const (
	baseURL      = "baseUrl"
	token        = "token"
	username     = "username"
	password     = "password"
	apiKey       = "apiKey"
	clientID     = "clientId"
	clientSecret = "clientSecret"
)

// maxRequests is the most requests an import makes, one file each.
const maxRequests = 2000

// These notes say what an import may have to leave out.
const (
	lostServers  = "The spec names more than one server. baseUrl holds the first."
	lostHost     = "The spec names no server host. Complete baseUrl in the environment."
	lostRefs     = "References to other files or addresses were not followed."
	lostAuth     = "Some ways of signing in are not supported, such as cookies or an OAuth 2.0 flow in the browser."
	lostBodies   = "Bodies of a kind Wayfare does not build were left empty."
	lostFiles    = "Files to upload are not set. Choose them on the Body tab."
	lostCookies  = "Cookie parameters were left out."
	lostRequests = "Only the first 2,000 requests were imported."
)

// Result is what an OpenAPI file becomes.
type Result struct {
	Tree        storage.Tree
	Environment environment.Environment
}

type reader struct {
	root      node
	out       Result
	notes     []string
	folders   map[string]int // The index in the tree of the folder of each tag.
	requests  int
	variables map[string]int // The index of each variable in the environment.
}

func (r *reader) note(what string) {
	if !slices.Contains(r.notes, what) {
		r.notes = append(r.notes, what)
	}
}

// Decode reads an OpenAPI 3 file, in JSON or YAML, and says what of it could not
// be kept.
func Decode(data []byte) (Result, []string, error) {
	var document yaml.Node
	// JSON is YAML too, so one parser reads both.
	if err := yaml.Unmarshal(data, &document); err != nil || len(document.Content) == 0 {
		return Result{}, nil, errors.New("not an OpenAPI file: it is neither JSON nor YAML")
	}
	root := wrap(document.Content[0])
	if root.get("swagger").exists() {
		return Result{}, nil, errors.New("this is a Swagger 2.0 file, and only OpenAPI 3 can be imported")
	}
	if !strings.HasPrefix(root.get("openapi").text(), "3.") {
		return Result{}, nil, errors.New("not an OpenAPI 3 file")
	}

	r := &reader{root: root, notes: []string{}, folders: map[string]int{}, variables: map[string]int{}}
	name := strings.TrimSpace(root.get("info").get("title").text())
	if name == "" {
		name = "Imported API"
	}
	r.out.Tree.Name = name
	r.out.Environment.Name = name

	server := r.server()
	r.variable(baseURL, server, false)
	r.out.Tree.SignIn = r.signIn(root.get("security"), server)
	r.paths(server)
	if r.requests == 0 {
		return Result{}, nil, fmt.Errorf("%q has no requests to import", name)
	}
	return r.out, r.notes, nil
}

// server is the address the requests are sent to, with its variables at their
// defaults.
func (r *reader) server() string {
	servers := r.root.get("servers").items()
	if len(servers) > 1 {
		r.note(lostServers)
	}
	address := ""
	if len(servers) > 0 {
		address = servers[0].get("url").text()
		for _, v := range servers[0].get("variables").pairs() {
			address = strings.ReplaceAll(address, "{"+v.key+"}", v.value.get("default").text())
		}
	}
	if !strings.Contains(address, "://") {
		r.note(lostHost)
	}
	return strings.TrimRight(address, "/")
}

// variable adds a variable to the environment. The first value given for a name
// is kept, as parameters of the same name share one.
func (r *reader) variable(name, value string, secret bool) {
	if at, ok := r.variables[name]; ok {
		if r.out.Environment.Variables[at].Value == "" && !secret {
			r.out.Environment.Variables[at].Value = value
		}
		return
	}
	r.variables[name] = len(r.out.Environment.Variables)
	r.out.Environment.Variables = append(r.out.Environment.Variables,
		environment.Variable{Key: name, Value: value, Secret: secret})
}

// resolve follows a reference to another part of the file. One that leads out of
// the file is not followed.
func (r *reader) resolve(n node) node {
	// A few hops are enough for any real file, and stop a loop of references.
	for range 16 {
		ref := n.get("$ref").text()
		if ref == "" {
			return n
		}
		path, inside := strings.CutPrefix(ref, "#/")
		if !inside {
			r.note(lostRefs)
			return node{}
		}
		n = r.root
		for part := range strings.SplitSeq(path, "/") {
			n = n.get(strings.NewReplacer("~1", "/", "~0", "~").Replace(part))
		}
	}
	return node{}
}
