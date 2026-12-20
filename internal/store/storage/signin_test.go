package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
)

func library(t *testing.T, s Store) Library {
	t.Helper()
	all, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Problems) != 0 {
		t.Fatalf("problems %q", all.Problems)
	}
	return all
}

func TestKeepsTheSignInOfAFolder(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	library(t, s)
	if err := s.CreateFolder(DefaultCollection, "users"); err != nil {
		t.Fatal(err)
	}
	dir := DefaultCollection + "/users"
	basic := engine.BasicAuth{Username: "amit", Password: "s3cret"}
	if err := s.SetSignIn(dir, SignIn{Auth: AuthBasic, Basic: basic}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(s.Dir, dir, signInFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "s3cret") {
		t.Errorf("the password was written:\n%s", data)
	}
	all := library(t, s)
	if got := all.SignIns[dir]; got.Basic.Username != "amit" || len(all.Requests) != 0 {
		t.Errorf("got %+v, requests %v", got, all.Requests)
	}

	// Inherit is what a folder does without a file, but No auth is a choice.
	if err := s.SetSignIn(dir, SignIn{Auth: AuthNone}); err != nil {
		t.Fatal(err)
	}
	if got := library(t, s).SignIns[dir].Auth; got != AuthNone {
		t.Errorf("got %q", got)
	}
	if err := s.SetSignIn(dir, SignIn{Auth: AuthInherit}); err != nil {
		t.Fatal(err)
	}
	if got := library(t, s).SignIns; len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestDeletingAFolderTakesItsSignIn(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	library(t, s)
	if err := s.CreateFolder(DefaultCollection, "users"); err != nil {
		t.Fatal(err)
	}
	dir := DefaultCollection + "/users"
	if err := s.SetSignIn(dir, SignIn{Auth: AuthNone}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteFolder(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, dir)); !os.IsNotExist(err) {
		t.Errorf("the folder is still there: %v", err)
	}
}

func TestAWholeCollectionKeepsItsSignIns(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	bearer := SignIn{Auth: AuthBearer, Bearer: Bearer{"{{token}}"}}
	name, err := s.Add(Tree{Name: "c", SignIn: bearer, Folders: []Folder{{Name: "f", SignIn: SignIn{Auth: AuthNone}}}})
	if err != nil {
		t.Fatal(err)
	}
	tree, _, err := s.Read(name)
	if err != nil {
		t.Fatal(err)
	}
	if tree.SignIn != bearer || tree.Folders[0].SignIn.Auth != AuthNone {
		t.Errorf("got %+v", tree)
	}
}
