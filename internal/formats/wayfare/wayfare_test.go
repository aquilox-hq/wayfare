package wayfare

import (
	"slices"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/formats/imported"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

func TestACollectionAndItsEnvironmentsComeBack(t *testing.T) {
	tree := storage.Tree{
		Name:   "Shop",
		SignIn: storage.SignIn{Auth: storage.AuthBearer, Bearer: storage.Bearer{Token: "{{token}}"}},
		Requests: []storage.Request{{Name: "List", Method: "GET", URL: "{{baseUrl}}/a", Auth: storage.AuthInherit,
			Body: storage.Body{Type: storage.BodyNone}, Pre: "wa.environment.set('a', 1)"}},
		Folders: []storage.Folder{{Name: "users", SignIn: storage.SignIn{Auth: storage.AuthInherit}, Requests: []storage.Request{
			{Name: "Login", Method: "POST", Auth: storage.AuthBasic, Basic: engine.BasicAuth{Username: "ada", Password: "typed"}},
		}}},
	}
	envs := []environment.Environment{{Name: "Shop", Variables: []environment.Variable{
		{Key: "baseUrl", Value: "https://shop.test"}, {Key: "token", Value: "secret", Secret: true}}}}

	data, err := Encode(tree, envs)
	if err != nil || strings.Contains(string(data), "typed") || strings.Contains(string(data), `"value": "secret"`) {
		t.Fatal(string(data), err)
	}
	back, gotEnvs, notes, err := Decode(data)
	if err != nil || len(notes) != 0 {
		t.Fatal(notes, err)
	}
	if back.Name != "Shop" || back.SignIn != tree.SignIn || back.Requests[0].Pre != tree.Requests[0].Pre ||
		back.Folders[0].Requests[0].Basic != (engine.BasicAuth{Username: "ada"}) {
		t.Fatalf("%+v", back)
	}
	want := []environment.Variable{{Key: "baseUrl", Value: "https://shop.test"}, {Key: "token", Secret: true}}
	if len(gotEnvs) != 1 || gotEnvs[0].Name != "Shop" || !slices.Equal(gotEnvs[0].Variables, want) {
		t.Fatalf("%+v", gotEnvs)
	}
}

func TestAFileGivesNoSecretAndNoPath(t *testing.T) {
	data := `{"format": "wayfare-collection", "version": 1, "name": "A",
		"signIn": {"auth": "inherit"},
		"requests": [{"name": "x", "method": "POST", "auth": "bearer", "bearer": {"token": "typed"},
			"body": {"type": "multipart", "file": "/etc/passwd", "multipart": [{"key": "f", "value": "/etc/hosts", "file": true}]}}]}`
	tree, _, notes, err := Decode([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	r := tree.Requests[0]
	if r.Bearer.Token != "" || r.Body.File != "" || r.Body.Multipart[0].Value != "" || tree.SignIn.Auth != storage.AuthNone {
		t.Fatalf("%+v %+v", tree.SignIn, r)
	}
	if !slices.Contains(notes, imported.LostSecrets) || !slices.Contains(notes, imported.LostFiles) || !slices.Contains(notes, lostAuth) {
		t.Fatal(notes)
	}
}

func TestOtherFilesAreRefused(t *testing.T) {
	for text, want := range map[string]string{
		`{"info": {"schema": "v2.1"}}`:                   "not a Wayfare collection",
		`{"format": "wayfare-collection", "version": 9}`: "newer Wayfare",
		`{`: "not a Wayfare collection",
	} {
		if _, _, _, err := Decode([]byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", text, err)
		}
	}
}
