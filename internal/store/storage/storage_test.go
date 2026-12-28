package storage

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const col = DefaultCollection

func example(name string) Request {
	return Request{
		Name:    name,
		Method:  "POST",
		URL:     "{{baseUrl}}/v1/users?limit=2",
		Params:  []Row{{Key: "page", Value: "1", Off: true}},
		Headers: []Row{{Key: "Accept", Value: "*/*", Description: "anything"}},
		Body:    Body{Type: BodyJSON, Text: "{\n  \"a\": \"yes\"\n}"},
		Auth:    AuthBearer,
	}
}

func list(t *testing.T, s Store) Library {
	t.Helper()
	all, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// store is a new one, with its first collection made.
func store(t *testing.T) Store {
	t.Helper()
	s := Store{filepath.Join(t.TempDir(), "collections")}
	list(t, s)
	return s
}

func create(t *testing.T, s Store, folder, name string) Saved {
	t.Helper()
	saved, err := s.Create(col, folder, example(name))
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func paths(all Library) []string {
	found := []string{}
	for _, r := range all.Requests {
		found = append(found, strings.TrimPrefix(r.Path, col+"/"))
	}
	slices.Sort(found)
	return found
}

func folders(all Library) []string {
	return all.Collections[0].Folders
}

func TestThereIsAlwaysACollection(t *testing.T) {
	all := list(t, Store{filepath.Join(t.TempDir(), "collections")})
	want := []Collection{{DefaultCollection, []string{}}}
	if !reflect.DeepEqual(all.Collections, want) || len(all.Requests) != 0 || len(all.Problems) != 0 {
		t.Fatalf("got %+v", all)
	}
}

func TestKeepsWhatWasSaved(t *testing.T) {
	s := store(t)
	want := example("List users!")
	saved := create(t, s, "users", "List users!")
	if saved.Path != col+"/users/list-users.yaml" || saved.Collection != col || saved.Folder != "users" {
		t.Fatalf("saved at %+v", saved)
	}
	all := list(t, s)
	if len(all.Requests) != 1 || !reflect.DeepEqual(all.Requests[0], Saved{Path: saved.Path, Collection: col, Folder: "users", Request: want}) {
		t.Fatalf("got %+v, want %+v", all.Requests, want)
	}
	if !slices.Equal(folders(all), []string{"users"}) {
		t.Errorf("folders %v", folders(all))
	}
}

func TestKeepsTests(t *testing.T) {
	s := store(t)
	r := example("With tests")
	r.Tests = "test('ok', () => expect(response.status).toBe(200));\n"
	saved, err := s.Create(col, "", r)
	if err != nil {
		t.Fatal(err)
	}
	all := list(t, s)
	if len(all.Requests) != 1 || all.Requests[0].Request.Tests != r.Tests || all.Requests[0].Path != saved.Path {
		t.Errorf("got %+v", all.Requests)
	}
}

func TestMakesCollectionsAndFolders(t *testing.T) {
	s := store(t)
	if _, err := s.CreateCollection(" payments "); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateFolder("payments", "refunds"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"payments", "", "..", "a/b"} {
		if _, err := s.CreateCollection(name); err == nil {
			t.Errorf("made collection %q", name)
		}
	}
	for _, at := range [][2]string{{"payments", "refunds"}, {"payments", "../x"}, {"none", "x"}, {"..", "x"}} {
		if err := s.CreateFolder(at[0], at[1]); err == nil {
			t.Errorf("made folder %q", at)
		}
	}
	if _, err := s.Create("none", "", example("x")); err == nil {
		t.Error("saved into a collection that is not there")
	}
	all := list(t, s)
	want := []Collection{{col, []string{}}, {"payments", []string{"refunds"}}}
	if !reflect.DeepEqual(all.Collections, want) {
		t.Errorf("got %+v, want %+v", all.Collections, want)
	}
}

func TestNeverWritesOverAnotherRequest(t *testing.T) {
	s := store(t)
	for range 2 {
		create(t, s, "", "Ping")
	}
	other := create(t, s, "", "Other")
	renamed, err := s.Rename(other.Path, "ping")
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Path != col+"/ping-3.yaml" {
		t.Errorf("renamed to %s", renamed.Path)
	}
	want := []string{"ping-2.yaml", "ping-3.yaml", "ping.yaml"}
	if got := paths(list(t, s)); !slices.Equal(got, want) {
		t.Errorf("files %v, want %v", got, want)
	}
}

func TestRenameAndUpdate(t *testing.T) {
	s := store(t)
	saved := create(t, s, "a", "Old")
	saved, err := s.Rename(saved.Path, "  New name ")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Path != col+"/a/new-name.yaml" || saved.Request.Name != "New name" {
		t.Fatalf("renamed to %+v", saved)
	}
	// a change of capitals keeps the file
	if again, err := s.Rename(saved.Path, "NEW NAME"); err != nil || again.Path != saved.Path {
		t.Fatalf("%+v, %v", again, err)
	}

	changed := example("ignored")
	changed.URL = "http://localhost"
	if _, err := s.Update(saved.Path, changed); err != nil {
		t.Fatal(err)
	}
	all := list(t, s)
	if len(all.Requests) != 1 || all.Requests[0].Request.URL != changed.URL || all.Requests[0].Request.Name != "NEW NAME" {
		t.Errorf("got %+v", all.Requests)
	}
}

func TestMoveBetweenFolders(t *testing.T) {
	s := store(t)
	saved := create(t, s, "a", "Ping")
	create(t, s, "", "Ping")

	// to the top, where the name is taken; the folder stays, empty
	moved, err := s.Move(saved.Path, "")
	if err != nil {
		t.Fatal(err)
	}
	if moved.Path != col+"/ping-2.yaml" || moved.Folder != "" {
		t.Fatalf("moved to %+v", moved)
	}
	if all := list(t, s); !slices.Equal(folders(all), []string{"a"}) || len(all.Requests) != 2 {
		t.Fatalf("after: %+v", all)
	}

	moved, err = s.Move(moved.Path, "b")
	if err != nil || moved.Path != col+"/b/ping.yaml" {
		t.Fatalf("%+v, %v", moved, err)
	}
	if same, err := s.Move(moved.Path, "b"); err != nil || same.Path != moved.Path {
		t.Fatalf("%+v, %v", same, err)
	}
	if _, err := s.Move(moved.Path, "../out"); err == nil {
		t.Error("moved outside")
	}
}

func TestDeleteKeepsTheFolder(t *testing.T) {
	s := store(t)
	saved := create(t, s, "f", "one")
	if err := s.Delete(saved.Path); err != nil {
		t.Fatal(err)
	}
	if all := list(t, s); len(all.Requests) != 0 || !slices.Equal(folders(all), []string{"f"}) {
		t.Fatalf("after: %+v", all)
	}
}

func TestRenameFolder(t *testing.T) {
	s := store(t)
	create(t, s, "a", "x")
	create(t, s, "b", "x")
	for _, name := range []string{"b", "../c", ""} {
		if _, err := s.RenameFolder(col+"/a", name); err == nil {
			t.Errorf("renamed to %q", name)
		}
	}
	if _, err := s.RenameFolder(col, "c"); err == nil {
		t.Error("renamed a collection as a folder")
	}
	for _, name := range []string{"A", "c"} {
		old := col + "/" + folders(list(t, s))[0]
		if next, err := s.RenameFolder(old, name); err != nil || next != col+"/"+name {
			t.Fatalf("%s: %s, %v", name, next, err)
		}
	}
	if got := paths(list(t, s)); !slices.Equal(got, []string{"b/x.yaml", "c/x.yaml"}) {
		t.Errorf("files %v", got)
	}
}

func TestDeleteFolderKeepsWhatIsNotARequest(t *testing.T) {
	s := store(t)
	create(t, s, "plain", "x")
	create(t, s, "mixed", "x")
	for _, name := range []string{"plain/.DS_Store", "mixed/notes.txt"} {
		if err := os.WriteFile(filepath.Join(s.Dir, col, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"..", ".", "", col, col + "/..", col + "/plain/x.yaml"} {
		if err := s.DeleteFolder(name); err == nil {
			t.Errorf("deleted %q", name)
		}
	}
	for _, folder := range []string{"plain", "mixed"} {
		if err := s.DeleteFolder(col + "/" + folder); err != nil {
			t.Fatal(err)
		}
	}
	all := list(t, s)
	if len(all.Requests) != 0 || !slices.Equal(folders(all), []string{"mixed"}) {
		t.Errorf("left %+v", all)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, col, "mixed", "notes.txt")); err != nil {
		t.Error(err)
	}
}

func TestStaysInsideItsFolder(t *testing.T) {
	s := store(t)
	for _, folder := range []string{"..", "../x", "a/b", `a\b`, ".git", "con"} {
		if _, err := s.Create(col, folder, example("x")); err == nil {
			t.Errorf("created in %q", folder)
		}
	}
	outside := filepath.Dir(s.Dir)
	if err := os.WriteFile(filepath.Join(outside, "secret.yaml"), []byte("version: 1\nname: s\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("../secret.yaml"); err == nil {
		t.Error("deleted a file outside")
	}
	if _, err := s.Rename("../secret.yaml", "taken"); err == nil {
		t.Error("renamed a file outside")
	}
	if _, err := s.Update("../secret.yaml", example("x")); err == nil {
		t.Error("wrote a file outside")
	}
}

func TestReportsAFileItCannotRead(t *testing.T) {
	s := store(t)
	create(t, s, "", "Good")
	for name, content := range map[string]string{"broken.yaml": "{", "newer.yaml": "version: 2\nname: n\n"} {
		if err := os.WriteFile(filepath.Join(s.Dir, col, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	all := list(t, s)
	if len(all.Requests) != 1 || len(all.Problems) != 2 {
		t.Errorf("requests %v, problems %v", paths(all), all.Problems)
	}
}

func TestWritesNoToken(t *testing.T) {
	s := store(t)
	saved := create(t, s, "", "x")
	data, err := os.ReadFile(filepath.Join(s.Dir, saved.Path))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "version: 1\n") || strings.Contains(string(data), "token") {
		t.Errorf("file:\n%s", data)
	}
}

func TestCollectionRenameAndDelete(t *testing.T) {
	s := store(t)
	create(t, s, "", "top")
	create(t, s, "users", "list")
	if _, err := s.CreateCollection("other"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenameCollection(col, "other"); err == nil {
		t.Error("took another's name")
	}
	for _, bad := range []string{"", ".", "..", col + "/users", "missing"} {
		if err := s.DeleteCollection(bad); err == nil {
			t.Errorf("deleted %q", bad)
		}
	}
	next, err := s.RenameCollection(col, "api")
	if err != nil || next != "api" {
		t.Fatal(next, err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "api", "users", "notes.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCollection("api"); err != nil {
		t.Fatal(err)
	}
	// the user's own file keeps its folder, and so the collection
	if all := list(t, s); len(all.Requests) != 0 || len(all.Collections) != 2 {
		t.Errorf("%+v", all)
	}
	if err := s.DeleteCollection("other"); err != nil {
		t.Fatal(err)
	}
	if all := list(t, s); len(all.Collections) != 1 {
		t.Errorf("%+v", all.Collections)
	}
}

func TestAddAndRead(t *testing.T) {
	s := store(t)
	tree := Tree{
		Name:     col,
		Requests: []Request{example("same"), example("same"), example(" ")},
		Folders:  []Folder{{Name: "../a/b", Requests: []Request{example("in")}}, {Name: "CON"}, {Name: "..."}},
	}
	name, err := s.Add(tree)
	if err != nil || name != col+" 2" {
		t.Fatal(name, err)
	}
	got, problems, err := s.Read(name)
	if err != nil || len(problems) != 0 {
		t.Fatal(problems, err)
	}
	folders := []string{}
	for _, f := range got.Folders {
		folders = append(folders, f.Name)
	}
	slices.Sort(folders)
	if want := []string{"-a-b", "Folder", "_CON"}; !slices.Equal(folders, want) {
		t.Errorf("folders %q", folders)
	}
	if len(got.Requests) != 3 {
		t.Errorf("requests %+v", got.Requests)
	}
	if _, _, err := s.Read("missing"); err == nil {
		t.Error("read a collection that is not there")
	}
}

func TestAllRequestsListsTheTopOnesFirst(t *testing.T) {
	tree := Tree{
		Requests: []Request{{Name: "top"}},
		Folders:  []Folder{{Name: "users", Requests: []Request{{Name: "list"}, {Name: "get"}}}},
	}
	var got []string
	for _, r := range tree.AllRequests() {
		got = append(got, r.Name)
	}
	if want := "top list get"; strings.Join(got, " ") != want {
		t.Errorf("got %v, want %q", got, want)
	}
}

// The file format is the user's: this is what a saved request looks like on
// disk, and a change to it needs a new version and a migration.
func TestWritesTheFileFormat(t *testing.T) {
	s := store(t)
	saved, err := s.Create(col, "", example("List users"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(s.Dir, saved.Path))
	if err != nil {
		t.Fatal(err)
	}
	want := `version: 1
name: List users
method: POST
url: '{{baseUrl}}/v1/users?limit=2'
params:
  - key: page
    value: "1"
    disabled: true
headers:
  - key: Accept
    value: '*/*'
    description: anything
body:
  type: json
  text: |-
    {
      "a": "yes"
    }
auth: bearer
`
	if string(got) != want {
		t.Errorf("got\n%s", got)
	}
}

// The frontend compares what a save returned with the next listing, to tell a
// file changed by someone else from its own save.
func TestWhatIsSavedIsWhatIsListed(t *testing.T) {
	s := store(t)
	r := Request{
		Name: "Odd text", Method: "POST", URL: "https://api.test/{{id}}?a=1",
		Params:  []Row{{Key: "off", Value: " 1 ", Off: true}},
		Headers: []Row{{Key: "X-Note", Value: "true", Description: "a: b # c"}},
		Body:    Body{Type: BodyRaw, Format: RawText, Text: "\r\n  one\r\ntwo\t \n\n\u0085\u2028é😀\n"},
		Auth:    AuthBearer, Bearer: Bearer{Token: "{{token}}"},
		Tests: "\n\twa.test('ok', () => {});  \n\n",
	}
	saved, err := s.Create(col, "", r)
	if err != nil {
		t.Fatal(err)
	}
	if saved, err = s.Update(saved.Path, r); err != nil {
		t.Fatal(err)
	}
	all := list(t, s)
	if len(all.Requests) != 1 || !reflect.DeepEqual(all.Requests[0], saved) {
		t.Errorf("listed %+v, saved %+v", all.Requests, saved)
	}
}

func TestReadCollectionReadsOneAndMakesNothing(t *testing.T) {
	s := store(t)
	create(t, s, "Users", "List")
	if err := s.SetSignIn(col+"/Users", SignIn{Auth: AuthBearer, Bearer: Bearer{Token: "{{token}}"}}); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(s.Dir, "Other"), 0o700); err != nil {
		t.Fatal(err)
	}
	whole := list(t, s)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Join(s.Dir, col), link); err != nil {
		t.Skip("links cannot be made here")
	}
	for _, dir := range []string{filepath.Join(s.Dir, col), link} {
		one, err := ReadCollection(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(one.Requests, whole.Requests) || !reflect.DeepEqual(one.SignIns, whole.SignIns) ||
			len(one.Collections) != 1 || one.Collections[0].Name != col || len(one.Problems) != 0 {
			t.Errorf("%s: got %+v, want the collection of %+v", dir, one, whole)
		}
	}

	gone := filepath.Join(s.Dir, "Gone")
	if _, err := ReadCollection(gone); err == nil {
		t.Error("a missing folder gave no error")
	}
	if _, err := os.Stat(gone); err == nil {
		t.Error("the missing folder was made")
	}
}

func TestGivesTheRequestsInTheOrderOfARun(t *testing.T) {
	shop := Collection{Name: "Shop", Folders: []string{"Orders"}}
	library := Library{Requests: []Saved{
		{Path: "Shop/Orders/a.yaml", Collection: "Shop", Folder: "Orders"},
		{Path: "Other/b.yaml", Collection: "Other"},
		{Path: "Shop/c.yaml", Collection: "Shop"},
	}}
	paths := func(folder string) string {
		all, err := library.InOrder(shop, folder)
		if err != nil {
			return err.Error()
		}
		var got []string
		for _, s := range all {
			got = append(got, s.Path)
		}
		return strings.Join(got, " ")
	}
	if got := paths(""); got != "Shop/c.yaml Shop/Orders/a.yaml" {
		t.Errorf("got %s", got)
	}
	if got := paths("Orders"); got != "Shop/Orders/a.yaml" {
		t.Errorf("got %s", got)
	}
	if got := paths("None"); !strings.Contains(got, `no requests in a folder "None"`) {
		t.Errorf("got %s", got)
	}
}
