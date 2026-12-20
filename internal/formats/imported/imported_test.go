package imported

import (
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/storage"
)

func TestNotesAreKeptOnceInOrder(t *testing.T) {
	var n Notes
	if got := n.List(); got == nil || len(got) != 0 {
		t.Fatalf("%#v", got)
	}
	n.Add("b")
	n.Add("a")
	n.Add("b")
	if got := n.List(); len(got) != 2 || got[0] != "b" || got[1] != "a" {
		t.Fatal(got)
	}
}

func TestASignInKeepsOnlySecretsThatNameVariables(t *testing.T) {
	kept, dropped := SignIn(storage.SignIn{Auth: storage.AuthBasic, Basic: engine.BasicAuth{Username: "ada", Password: "typed"}})
	if !dropped || kept.Basic != (engine.BasicAuth{Username: "ada"}) {
		t.Fatal(kept, dropped)
	}
	named := storage.SignIn{Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "{{token}}"}}
	if kept, dropped := SignIn(named); dropped || kept != named {
		t.Fatal(kept, dropped)
	}
}

func TestFoldersAreMadeWhenTheyHoldARequest(t *testing.T) {
	var tree storage.Tree
	inherit := storage.SignIn{Auth: storage.AuthInherit}
	top, users, admins := In(&tree, nil, inherit), In(&tree, []string{"users"}, inherit), In(&tree, []string{"users", "admins"}, inherit)
	In(&tree, []string{"only folders"}, inherit) // holds nothing, so it is not made
	Empty(&tree, []string{"empty"}, inherit)
	admins(storage.Request{Name: "a"})
	top(storage.Request{Name: "t"})
	users(storage.Request{Name: "u"})
	admins(storage.Request{Name: "b"})
	if len(tree.Requests) != 1 || len(tree.Folders) != 3 || tree.Folders[1].Name != "users - admins" ||
		len(tree.Folders[1].Requests) != 2 || tree.Folders[2].Name != "users" {
		t.Fatalf("%+v", tree)
	}
}
