package bruno

import (
	"slices"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/formats/imported"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

// export is written as Bruno writes a collection to one YAML file.
const export = `
opencollection: 1.0.0
info:
  name: Shop
config:
  environments:
    - name: Local
      variables:
        - name: baseUrl
          value: http://localhost:3000
        - name: token
          secret: true
        - name: retries
          value:
            type: number
            data: "3"
request:
  auth:
    type: bearer
    token: "{{token}}"
items:
  - info: {name: users, type: folder}
    request:
      auth: inherit
      scripts:
        - {type: before-request, code: "bru.setVar('a', 1)"}
    items:
      - info: {name: List users, type: http, seq: 1}
        http:
          method: get
          url: "{{baseUrl}}/users?page=1"
          params:
            - {name: page, value: "1", type: query}
            - {name: sort, value: name, type: query, disabled: true}
          headers:
            - {name: Accept, value: application/json}
            - {name: X-Debug, value: "1", disabled: true}
        runtime:
          scripts:
            - {type: tests, code: "test('ok', () => {})"}
      - info: {name: admins, type: folder}
        items:
          - info: {name: Upload, type: http}
            http:
              method: POST
              url: "{{baseUrl}}/upload"
              body:
                type: multipart-form
                data:
                  - {name: note, type: text, value: hi}
                  - {name: file, type: file, value: [/etc/passwd]}
              auth:
                type: basic
                username: ada
                password: typed
  - info: {name: Create, type: http}
    http:
      method: POST
      url: "{{baseUrl}}/users"
      body:
        type: json
        data: '{"name": "ada"}'
      auth:
        type: oauth2
        flow: client_credentials
        accessTokenUrl: https://auth.test/token
        credentials: {clientId: app, clientSecret: "{{secret}}", placement: body}
  - info: {name: Query, type: graphql}
`

func TestABrunoExportBecomesACollection(t *testing.T) {
	tree, envs, notes, err := Decode([]byte(export))
	if err != nil {
		t.Fatal(err)
	}
	if tree.Name != "Shop" || tree.SignIn.Auth != storage.AuthBearer || tree.SignIn.Bearer.Token != "{{token}}" {
		t.Fatalf("%+v", tree.SignIn)
	}
	if len(tree.Folders) != 2 || tree.Folders[0].Name != "users" || tree.Folders[1].Name != "users - admins" {
		t.Fatalf("%+v", tree.Folders)
	}
	list := tree.Folders[0].Requests[0]
	if list.Method != "GET" || list.URL != "{{baseUrl}}/users?page=1" || list.Auth != storage.AuthNone || list.Tests != "" {
		t.Fatalf("%+v", list)
	}
	if len(list.Params) != 1 || list.Params[0].Key != "sort" || !list.Params[0].Off || len(list.Headers) != 2 || !list.Headers[1].Off {
		t.Fatalf("%+v %+v", list.Params, list.Headers)
	}
	upload := tree.Folders[1].Requests[0]
	if upload.Body.Type != storage.BodyMultipart || upload.Body.Multipart[1].Value != "" || upload.Basic != (engine.BasicAuth{Username: "ada"}) {
		t.Fatalf("%+v", upload)
	}
	create := tree.Requests[0]
	if create.Body.Type != storage.BodyJSON || create.OAuth2.ClientSecret != "{{secret}}" || create.OAuth2.In != engine.ClientInBody {
		t.Fatalf("%+v", create)
	}
	want := []environment.Variable{{Key: "baseUrl", Value: "http://localhost:3000"}, {Key: "token", Secret: true}, {Key: "retries", Value: "3"}}
	if len(envs) != 1 || envs[0].Name != "Local" || !slices.Equal(envs[0].Variables, want) {
		t.Fatalf("%+v", envs)
	}
	for _, note := range []string{lostScripts, imported.LostSecrets, imported.LostFiles, lostRequests, imported.Flattened, lostTypes} {
		if !slices.Contains(notes, note) {
			t.Errorf("no note: %s", note)
		}
	}
}

func TestOtherFilesAreRefused(t *testing.T) {
	for text, want := range map[string]string{
		`{"info": {"schema": "v2.1"}}`: "Single File",
		"a: [":                         "not YAML",
	} {
		if _, _, _, err := Decode([]byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", text, err)
		}
	}
}
