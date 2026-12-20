// Package imported holds what the readers of other tools' files share: the
// notes on what an import left out, the rule that a file never gives a typed
// secret, and the one level of folders a collection has.
package imported

import (
	"slices"
	"strings"

	"wayfare/internal/store/storage"
)

// The notes that more than one reader may give.
const (
	LostSecrets = "Typed tokens, passwords and keys were not imported. Enter them on the Auth tab."
	LostFiles   = "Files to upload were not linked. Choose them on the Body tab."
	Flattened   = "Folders inside folders were put side by side."
)

// Notes say what an import had to leave out, each once, in the order first met.
type Notes struct{ list []string }

// Add notes something, unless it is noted already.
func (n *Notes) Add(what string) {
	if !slices.Contains(n.list, what) {
		n.list = append(n.list, what)
	}
}

// List is every note, and never nil, so that the frontend is given a list.
func (n *Notes) List() []string {
	return append([]string{}, n.list...)
}

// SignIn keeps a sign-in as a file may give it: its token, password, key and
// client secret only where they name variables, as a typed one would be the
// file's, not the user's. dropped says that one was left out.
func SignIn(in storage.SignIn) (kept storage.SignIn, dropped bool) {
	var request storage.Request
	request.SetSignIn(in)
	for _, secret := range []string{in.Bearer.Token, in.Basic.Password, in.APIKey.Value, in.OAuth2.ClientSecret} {
		if secret != "" && !storage.OnlyVariables(secret) {
			dropped = true
		}
	}
	return storage.WithoutSecrets(request).SignIn(), dropped
}

// In returns what puts a request in the folder a path of folders names, which
// is made with signIn when the first request is put in it, so that a folder
// holding only folders is not made. A collection has one level of folders, so
// one inside another is named by the path to it: "users - admins". An empty
// path is the collection's top.
func In(tree *storage.Tree, path []string, signIn storage.SignIn) func(storage.Request) {
	index := -1 // The folder's place in the tree, once it is made.
	return func(request storage.Request) {
		if len(path) == 0 {
			tree.Requests = append(tree.Requests, request)
			return
		}
		if index < 0 {
			index = len(tree.Folders)
			tree.Folders = append(tree.Folders, storage.Folder{Name: strings.Join(path, " - "), SignIn: signIn})
		}
		tree.Folders[index].Requests = append(tree.Folders[index].Requests, request)
	}
}

// Empty adds a folder that holds nothing, which would otherwise be lost.
func Empty(tree *storage.Tree, path []string, signIn storage.SignIn) {
	tree.Folders = append(tree.Folders, storage.Folder{Name: strings.Join(path, " - "), SignIn: signIn})
}
