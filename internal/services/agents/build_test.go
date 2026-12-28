package agents

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// files is all that agents can change, as the files hold it.
func (k *kit) files() string {
	k.t.Helper()
	var out strings.Builder
	for _, dir := range []string{k.folders.Collections, k.folders.Environments, k.folders.Runs, k.folders.History, k.folders.TypedSecrets} {
		k.must(filepath.WalkDir(dir, func(at string, entry os.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			out.WriteString(at)
			if !entry.IsDir() {
				data, err := os.ReadFile(at)
				if err != nil {
					return err
				}
				out.Write(data)
			}
			out.WriteString("\n")
			return nil
		}))
	}
	return out.String()
}

func TestEachChangeCanBeUndone(t *testing.T) {
	server, _ := echo(t)
	k := newKit(t)
	typed := k.save("Orders", storage.Request{Name: "List", URL: byName(server), Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "typed-token"}})
	k.save("Orders", storage.Request{Name: "Other", URL: byName(server)})
	k.environment("Local", false, environment.Variable{Key: "secret", Value: "hidden-value", Secret: true}, environment.Variable{Key: "a", Value: "1"})
	k.on()
	shop := typed.Collection
	k.ask("run_collection", args{"collection": shop}, nil)
	var read requestOut
	k.ask("get_request", args{"path": typed.Path}, &read)

	for _, one := range []struct {
		tool string
		in   args
	}{
		{"create_collection", args{"name": "New"}},
		{"create_folder", args{"collection": shop, "name": "Empty"}},
		{"save_request", args{"collection": shop, "folder": "Made", "request": args{"name": "New", "url": "http://localhost"}}},
		{"save_request", args{"path": typed.Path, "revision": read.Revision, "request": args{"name": "Renamed", "url": "http://localhost/other", "testsScript": "1"}}},
		{"save_request", args{"path": typed.Path, "revision": read.Revision, "request": args{"url": "https://elsewhere.test"}}},
		{"rename", args{"path": typed.Path, "name": "Another"}},
		{"rename", args{"path": shop + "/Orders", "name": "Sales"}},
		{"rename", args{"path": shop, "name": "Store"}},
		{"move_request", args{"path": typed.Path, "folder": "Moved"}},
		{"set_sign_in", args{"path": shop, "signIn": args{"type": "bearer", "token": "{{secret}}"}}},
		{"import_collection", args{"format": "openapi", "name": "x.json", "text": `{"openapi":"3.0.0","info":{"title":"Pets"},"servers":[{"url":"https://pets.test"}],"paths":{"/pets":{"get":{}}}}`}},
		{"save_environment", args{"name": "Copy", "copyOf": "Local"}},
		{"save_environment", args{"name": "Near", "renameOf": "Local"}},
		{"set_variables", args{"environment": "Local", "variables": []args{{"name": "a", "value": "2", "secret": true}, {"name": "secret", "remove": true}}}},
		{"delete", args{"path": typed.Path}},
		{"delete", args{"path": shop + "/Orders"}},
		{"delete", args{"path": shop}},
		{"delete", args{"environment": "Local"}},
	} {
		before := k.files()
		k.ask(one.tool, one.in, nil)
		if k.files() == before {
			t.Errorf("%s %v changed nothing", one.tool, one.in)
		}
		var list changesOut
		k.ask("list_changes", args{"newest": 1}, &list)
		if list.Changes[0].Agent != "Some Agent" || list.Changes[0].On == "" || list.Changes[0].Undone {
			t.Errorf("%s is listed as %+v", one.tool, list.Changes[0])
		}
		k.ask("undo_change", args{"id": list.Changes[0].ID}, nil)
		if after := k.files(); after != before {
			t.Errorf("%s %v was not undone: got\n%s\nwant\n%s", one.tool, one.in, after, before)
		}
	}
}

func TestSavesARequest(t *testing.T) {
	k := newKit(t)
	one := k.save("", storage.Request{
		Name: "List", URL: "https://a.test/x", Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "typed-token"},
		Headers: []storage.Row{{Key: "X-Key", Value: "hidden-value"}, {Key: "A", Value: "1"}}, Params: []storage.Row{{Key: "off", Off: true}},
	})
	k.environment("Local", false, environment.Variable{Key: "secret", Value: "hidden-value", Secret: true})
	k.on()
	now := func() storage.Request {
		library, err := k.app.Collections.List()
		k.must(err)
		return library.Requests[0].Request
	}
	var read requestOut
	k.ask("get_request", args{"path": one.Path}, &read)

	// What is given back as it was read keeps the secret that is not shown.
	k.ask("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"headers": read.Request.Headers[:1], "signIn": read.Request.SignIn}}, &read)
	got := now()
	if len(got.Headers) != 1 || got.Headers[0].Value != "hidden-value" || got.Bearer.Token != "typed-token" || len(got.Params) != 1 {
		t.Errorf("got %+v", got)
	}
	k.refused("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"url": "https://a.test/[secret]"}}, "not shown to you")
	k.refused("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"signIn": args{"type": "bearer", "token": "abc"}}}, "variable")
	k.refused("save_request", args{"path": one.Path, "request": args{"url": "https://a.test"}}, "revision")

	// The typed secret does not go to a server that the user did not type it for.
	k.ask("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"url": "http://localhost/x"}}, &read)
	if got := now(); got.Bearer.Token != "" {
		t.Errorf("the token goes to another server: %+v", got)
	}

	// The user saves in between.
	edited := now()
	edited.URL = "http://localhost/user"
	_, err := k.app.Collections.Update(one.Path, edited)
	k.must(err)
	k.refused("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"url": "http://localhost/agent"}}, "not as you read it")
	if got := now(); got.URL != "http://localhost/user" {
		t.Errorf("the user's change was lost: %+v", got)
	}
	k.refused("save_request", args{"collection": one.Collection, "request": args{"name": "a", "url": "x", "body": args{"type": "binary", "file": "/etc/passwd"}}}, "choose a file")
	k.refused("save_request", args{"collection": one.Collection, "request": args{"name": "a", "url": "x", "body": args{"type": "yaml"}}}, "no body type")
	k.refused("save_request", args{"collection": one.Collection, "folder": "../..", "request": args{"name": "a", "url": "x"}}, "")
	k.refused("set_sign_in", args{"path": one.Collection, "signIn": args{"type": "bearer", "token": "abc"}}, "variable")
	for _, path := range []string{"..", "../environments", "", "/"} {
		k.refused("delete", args{"path": path + "/"}, "there is no")
		k.refused("rename", args{"path": path, "name": "x"}, "there is no")
	}
	k.refused("rename", args{"path": one.Collection, "name": "../out"}, "cannot be used")
}

func TestAUserSaveIsNotLostWhileAnAgentWaits(t *testing.T) {
	k := newKit(t)
	one := k.save("", storage.Request{Name: "a", URL: "https://a.test"})
	k.on()
	var read requestOut
	k.ask("get_request", args{"path": one.Path}, &read)
	k.changeMu.Lock() // The change of another agent is going on.
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		k.refused("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"url": "https://agent.test"}}, "not as you read it")
	}()
	k.waitFor("a")
	// The call has read the listing by the time it says what it works on.
	mine := one.Request
	mine.URL = "https://user.test"
	_, err := k.app.Collections.Update(one.Path, mine)
	k.changeMu.Unlock()
	<-ended
	k.must(err)
	library, err := k.app.Collections.List()
	k.must(err)
	if got := library.Requests[0].Request.URL; got != "https://user.test" {
		t.Errorf("the user's change was lost: %s", got)
	}
}

func TestGivesBackWhatItCannotSee(t *testing.T) {
	k := newKit(t)
	k.environment("Local", false, environment.Variable{Key: "a", Value: "secret-one", Secret: true}, environment.Variable{Key: "b", Value: "secret-two", Secret: true})
	headers := []storage.Row{{Key: "X", Value: "secret-one", Description: "not secret-two"}, {Key: "X", Value: "secret-two"}, {Key: "Y", Value: "1"}}
	one := k.save("", storage.Request{Name: "a", URL: "https://a.test", Headers: headers, Auth: storage.AuthOAuth2, OAuth2: engine.OAuth2{TokenURL: "https://a.test", ClientSecret: "{{a}}", Scope: "secret-one"}})
	k.on()
	now := func() storage.Request {
		library, err := k.app.Collections.List()
		k.must(err)
		return library.Requests[0].Request
	}
	var read requestOut
	if text := k.ask("get_request", args{"path": one.Path}, &read); strings.Contains(text, "secret-one") || strings.Contains(text, "secret-two") {
		t.Errorf("a secret was given away: %s", text)
	}
	k.ask("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"headers": read.Request.Headers, "signIn": read.Request.SignIn}}, &read)
	if got := now(); !slices.Equal(got.Headers, headers) || got.OAuth2.Scope != "secret-one" {
		t.Errorf("got %+v", got)
	}
	// Which of the two is meant is not known.
	k.refused("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"headers": read.Request.Headers[1:]}}, "all of them or none")
	k.ask("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"headers": read.Request.Headers[2:]}}, nil)
	if got := now(); !slices.Equal(got.Headers, headers[2:]) {
		t.Errorf("got %+v", got.Headers)
	}
}

func TestNoWayToReadASecretVariable(t *testing.T) {
	k := newKit(t)
	k.environment("Local", false, environment.Variable{Key: "secret", Value: "hidden-value", Secret: true})
	k.save("", storage.Request{Name: "a", URL: "http://localhost"})
	k.on()
	k.refused("set_variables", args{"environment": "Local", "variables": []args{{"name": "secret", "secret": false}}}, "only the user")
	k.refused("set_variables", args{"environment": "Local", "variables": []args{{"name": " secret ", "secret": false, "value": "x"}}}, "only the user")
	k.refused("set_variables", args{"environment": "Local", "variables": []args{{"name": "b", "value": "[secret]"}}}, "not shown")
	if list, err := k.Changes(); err != nil || len(list) != 0 {
		t.Errorf("what was refused is listed: %+v, %v", list, err)
	}
	text := k.ask("save_environment", args{"name": "Copy", "copyOf": "Local"}, nil) +
		k.ask("save_environment", args{"name": "Near", "renameOf": "Local"}, nil) +
		k.ask("set_variables", args{"environment": "Copy", "variables": []args{{"name": "secret", "secret": true}}}, nil) +
		k.ask("get_environment", args{"name": "Copy"}, nil) + k.ask("get_environment", args{"name": "Near"}, nil)
	if strings.Contains(text, "hidden-value") || !strings.Contains(text, `"hasValue":true`) {
		t.Errorf("got %s", text)
	}
	list, err := k.app.Environments.List()
	k.must(err)
	for _, e := range list.Environments {
		if e.Variables[0].Value != "hidden-value" || !e.Variables[0].Secret {
			t.Errorf("%s holds %+v", e.Name, e.Variables)
		}
	}
	if text := k.ask("set_variables", args{"collection": "My Collection", "variables": []args{{"name": "a", "value": "1"}}}, nil); !strings.Contains(text, `"a"`) {
		t.Errorf("got %s", text)
	}
}

func TestLeavesProtectedEnvironmentsAlone(t *testing.T) {
	k := newKit(t)
	k.environment("Live", true, environment.Variable{Key: "a", Value: "1"})
	mine := k.environment("Mine", false, environment.Variable{Key: "a", Value: "1"})
	k.on()
	before := k.files()
	for tool, in := range map[string]args{
		"set_variables": {"environment": "Live", "variables": []args{{"name": "a", "value": "2"}}},
		"delete":        {"environment": "live"},
	} {
		k.refused(tool, in, "protected")
	}
	k.refused("save_environment", args{"name": "Copy", "copyOf": "Live"}, "protected")
	k.refused("save_environment", args{"name": "Old", "renameOf": "Live"}, "protected")
	if k.files() != before {
		t.Error("something was changed")
	}

	// One that the user protects after an agent changed it is not undone either.
	k.ask("set_variables", args{"environment": "Mine", "variables": []args{{"name": "a", "value": "2"}}}, nil)
	mine.Protected = true
	k.must(k.app.Environments.Save(mine))
	k.refused("undo_change", args{"id": 1}, "protected since")
}

func TestHasAllItsTools(t *testing.T) {
	k := newKit(t).on()
	list, err := k.agent.ListTools(t.Context(), nil)
	k.must(err)
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" || tool.Annotations == nil || tool.Annotations.Title == "" {
			t.Errorf("%s is not described", tool.Name)
		}
	}
	slices.Sort(names)
	want := "clear_cookies create_collection create_folder delete get_environment get_request get_run import_collection list_changes list_environments list_history list_requests list_runs move_request read_response rename run_collection save_environment save_request script_guide send_request set_sign_in set_variables undo_change"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("got %s", got)
	}
}

func TestSaysWhoModifiedARequest(t *testing.T) {
	k := newKit(t)
	one := k.save("", storage.Request{Name: "List", URL: "http://localhost"})
	k.on()
	want := func(path, by string) {
		t.Helper()
		library, err := k.app.Collections.List()
		k.must(err)
		got := "nobody"
		for _, saved := range library.Requests {
			if saved.Path == path && saved.Modified != nil {
				got = strings.TrimSpace(string(saved.Modified.By) + " " + saved.Modified.Agent)
			}
		}
		if got != by || len(library.Problems) > 0 {
			t.Errorf("%s: got %q, want %q (%v)", path, got, by, library.Problems)
		}
	}
	want(one.Path, "user")
	var read requestOut
	k.ask("get_request", args{"path": one.Path}, &read)
	k.ask("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"url": "http://localhost/2"}}, nil)
	want(one.Path, "agent Some Agent")
	k.must(k.Undo(1))
	want(one.Path, "user")
	var moved pathOut
	k.ask("rename", args{"path": one.Path, "name": "Another"}, &moved)
	want(moved.Path, "agent Some Agent")
	k.ask("undo_change", args{"id": 2}, nil)
	want(one.Path, "agent Some Agent")
	_, err := k.app.Collections.Update(one.Path, one.Request)
	k.must(err)
	want(one.Path, "user")
}

func TestUndoesAVariableThoughAnotherChangedSince(t *testing.T) {
	k := newKit(t)
	e := k.environment("Local", false, environment.Variable{Key: "a", Value: "1"}, environment.Variable{Key: "token", Value: "old-token", Secret: true})
	k.on()
	k.ask("set_variables", args{"environment": "Local", "variables": []args{{"name": "a", "value": "2"}}}, nil)
	// A login that the user sends saves its token.
	k.must(k.app.Environments.Change(e.ID, func(e *environment.Environment) error { e.Set("token", "new-token"); return nil }))
	k.ask("undo_change", args{"id": 1}, nil)
	list, err := k.app.Environments.List()
	k.must(err)
	if values := list.Environments[0].Values(); values["a"] != "1" || values["token"] != "new-token" {
		t.Errorf("got %v", values)
	}

	k.ask("set_variables", args{"environment": "Local", "variables": []args{{"name": "a", "value": "2"}}}, nil)
	k.must(k.app.Environments.Change(e.ID, func(e *environment.Environment) error { e.Protected = true; return nil }))
	if text, failed := k.try("undo_change", args{"id": 2}); !failed || !strings.Contains(text, "protected") {
		t.Errorf("an agent changed a protected environment by undoing: %s", text)
	}
}

func TestAnswersWithTheSignInThatIsSet(t *testing.T) {
	k := newKit(t)
	one := k.save("", storage.Request{Name: "List", URL: "http://localhost"})
	k.on()
	var set signIn
	k.ask("set_sign_in", args{"path": one.Collection, "signIn": args{"type": "bearer", "token": "{{token}}"}}, &set)
	if set.Type != storage.AuthBearer || set.Token != "{{token}}" {
		t.Errorf("got %+v", set)
	}
}

func TestAsksForTheServersOfAnImport(t *testing.T) {
	k := newKit(t)
	// it has the variable that the import's addresses start with, for another server
	k.environment("Other", false, environment.Variable{Key: "baseUrl", Value: "https://other.test"})
	k.environment("Live", true, environment.Variable{Key: "baseUrl", Value: "https://live.test"})
	k.on()
	for server, want := range map[string]string{
		"https://pets.test":     "https://pets.test",
		"https://live.test":     "", // The user cannot allow it here.
		"http://localhost:8080": "",
	} {
		var out importOut
		k.ask("import_collection", args{"format": "openapi", "text": `{"openapi":"3.0.0","info":{"title":"Pets"},"servers":[{"url":"` + server + `"}],"paths":{"/pets":{"get":{}}}}`}, &out)
		if got := strings.Join(out.NotAllowed, " "); got != want {
			t.Errorf("%s: got %q, want %q", server, got, want)
		}
	}
	status, err := k.Status()
	k.must(err)
	if got := strings.Join(status.Asked, " "); got != "https://pets.test" {
		t.Errorf("the user is asked for %q", got)
	}
}

func TestShowsParametersThatAreOff(t *testing.T) {
	k := newKit(t)
	one := k.save("", storage.Request{Name: "Search", URL: "http://localhost/s", Params: []storage.Row{
		{Key: "q", Off: true}, {Key: "a b", Description: "Kept", Off: true}, {Key: "page", Value: "1", Off: true},
	}})
	k.on()
	var read requestOut
	k.ask("get_request", args{"path": one.Path}, &read)
	if len(read.Request.Params) != 3 || !read.Request.Params[0].Off {
		t.Fatalf("got %+v", read.Request.Params)
	}
	var saved requestOut
	k.ask("save_request", args{"path": one.Path, "revision": read.Revision, "request": args{"url": "http://localhost/s?q={{word}}&a%20b=2#page=3"}}, &saved)
	want := []row{{Name: "a b", Description: "Kept"}, {Name: "page", Value: "1", Off: true}}
	if !slices.Equal(saved.Request.Params, want) {
		t.Errorf("got %+v, want %+v", saved.Request.Params, want)
	}
}
