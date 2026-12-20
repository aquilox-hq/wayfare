package openapi

import (
	"slices"
	"strings"
	"testing"

	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
)

const spec = `
openapi: 3.0.3
info: {title: Shop}
servers:
  - url: https://{region}.shop.test/v1/
    variables: {region: {default: eu}}
security: [{key: []}]
paths:
  /users/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: integer}, example: 7}
    get:
      tags: [users]
      summary: Get a user
      parameters:
        - {name: fields, in: query, required: true, example: "a b"}
        - {name: verbose, in: query, schema: {type: boolean, default: false}}
        - {name: X-Trace, in: header, required: true}
        - {name: Authorization, in: header, example: Bearer typed-secret}
    put:
      tags: [users]
      security: []
      requestBody:
        content:
          application/json:
            schema: {$ref: '#/components/schemas/User'}
  /login:
    post:
      operationId: login
      security: [{oauth: [read, write]}]
      requestBody:
        content:
          multipart/form-data:
            schema:
              properties:
                name: {type: string, example: ada}
                photo: {type: string, format: binary}
components:
  securitySchemes:
    key: {type: apiKey, in: header, name: X-Key}
    oauth:
      type: oauth2
      flows: {clientCredentials: {tokenUrl: /token}}
  schemas:
    User:
      allOf:
        - properties:
            id: {type: integer, readOnly: true}
            born: {type: string, example: 2000-01-02}
        - properties:
            tags: {type: array, items: {type: string}}
            friend: {$ref: '#/components/schemas/User'}
`

func decode(t *testing.T, text string) (Result, []string) {
	t.Helper()
	out, notes, err := Decode([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return out, notes
}

func TestRequestsAreFiledByTagAndFilledFromTheSpec(t *testing.T) {
	out, _ := decode(t, spec)
	if out.Tree.Name != "Shop" || len(out.Tree.Folders) != 1 || out.Tree.Folders[0].Name != "users" || len(out.Tree.Requests) != 1 {
		t.Fatalf("%+v", out.Tree)
	}
	get := out.Tree.Folders[0].Requests[0]
	if get.Name != "Get a user" || get.URL != "{{baseUrl}}/users/{{id}}?fields=a+b" || get.Auth != storage.AuthInherit {
		t.Fatalf("%+v", get)
	}
	if len(get.Params) != 1 || get.Params[0].Key != "verbose" || !get.Params[0].Off || get.Params[0].Value != "false" {
		t.Fatalf("%+v", get.Params)
	}
	if len(get.Headers) != 1 || get.Headers[0].Key != "X-Trace" {
		t.Fatalf("an Authorization header was taken: %+v", get.Headers)
	}

	put := out.Tree.Folders[0].Requests[1]
	if put.Name != "PUT /users/{id}" || put.Auth != storage.AuthNone || put.Body.Type != storage.BodyJSON {
		t.Fatalf("%+v", put)
	}
	// The schema refers to itself, so it is cut off, and what is read only is not sent.
	if !strings.HasPrefix(put.Body.Text, "{\n  \"born\": \"2000-01-02\",\n  \"tags\": [\n    \"string\"\n  ],\n  \"friend\": {") ||
		strings.Contains(put.Body.Text, `"id"`) {
		t.Fatal(put.Body.Text)
	}

	login := out.Tree.Requests[0]
	if login.Name != "login" || login.Body.Type != storage.BodyMultipart || len(login.Body.Multipart) != 2 ||
		login.Body.Multipart[0].Value != "ada" || login.Body.Multipart[1].Value != "" || login.Body.Multipart[1].File {
		t.Fatalf("%+v", login)
	}
}

func TestSignInsUseVariablesTheEnvironmentHolds(t *testing.T) {
	out, _ := decode(t, spec)
	if in := out.Tree.SignIn; in.Auth != storage.AuthAPIKey || in.APIKey.Name != "X-Key" || in.APIKey.Value != "{{apiKey}}" {
		t.Fatalf("%+v", in)
	}
	login := out.Tree.Requests[0]
	if login.OAuth2.TokenURL != "https://eu.shop.test/token" || login.OAuth2.Scope != "read write" || login.OAuth2.ClientSecret != "{{clientSecret}}" {
		t.Fatalf("%+v", login.OAuth2)
	}
	want := []environment.Variable{
		{Key: "baseUrl", Value: "https://eu.shop.test/v1"},
		{Key: "apiKey", Secret: true},
		{Key: "id", Value: "7"},
		{Key: "clientId"},
		{Key: "clientSecret", Secret: true},
	}
	if !slices.Equal(out.Environment.Variables, want) || out.Environment.Name != "Shop" {
		t.Fatalf("%+v", out.Environment)
	}
}

func TestNothingOutsideTheFileIsRead(t *testing.T) {
	out, notes := decode(t, `{"openapi": "3.1.0", "info": {"title": "A"}, "paths": {
		"/a": {"post": {"requestBody": {"$ref": "https://evil.test/body.json"}}},
		"/b": {"$ref": "./other.yaml#/paths/b"}}}`)
	if len(out.Tree.Requests) != 1 || out.Tree.Requests[0].Body.Type != storage.BodyNone {
		t.Fatalf("%+v", out.Tree.Requests)
	}
	if !slices.Contains(notes, lostRefs) || !slices.Contains(notes, lostHost) {
		t.Fatal(notes)
	}
}

func TestSchemasThatReferToThemselvesManyTimesEnd(t *testing.T) {
	self := `{"$ref": "#/components/schemas/S"}`
	out, _ := decode(t, `{"openapi": "3.0.0", "paths": {"/a": {"post": {"requestBody": {"content":
		{"application/json": {"schema": `+self+`}}}}}}, "components": {"schemas": {"S": {"allOf": [`+
		strings.Repeat(self+",", 20)+self+`], "properties": {"next": `+self+`}}}}}`)
	if size := len(out.Tree.Requests[0].Body.Text); size > 1<<20 {
		t.Fatal(size)
	}
}

func TestOtherFilesAreRefusedByName(t *testing.T) {
	for text, want := range map[string]string{
		`{"swagger": "2.0"}`:           "Swagger 2.0",
		`{"info": {"schema": "v2.1"}}`: "not an OpenAPI 3 file",
		`{`:                            "neither JSON nor YAML",
		`{"openapi": "3.0.0"}`:         "no requests",
	} {
		if _, _, err := Decode([]byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", text, err)
		}
	}
}
