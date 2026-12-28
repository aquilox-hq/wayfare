package collections

import (
	"path/filepath"
	"testing"

	"wayfare/internal/services/environments"
	"wayfare/internal/store/environment"
	"wayfare/internal/store/storage"
	"wayfare/internal/store/typedsecrets"
)

func TestExportThenImport(t *testing.T) {
	dir := t.TempDir()
	s := New(filepath.Join(dir, "collections"), typedsecrets.Store{}, noMarks(t), nil, nil, nil, environments.New(filepath.Join(dir, "environments"), filepath.Join(dir, "secrets.key")))
	if _, err := s.List(); err != nil {
		t.Fatal(err)
	}
	request := storage.Request{Name: "List", Method: "GET", URL: "http://a.test"}
	if _, err := s.Create(storage.DefaultCollection, "users", request); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(dir, "out.json")
	out, err := s.exportTo(storage.DefaultCollection, FormatPostman, file)
	if err != nil || out.Requests != 1 {
		t.Fatal(out, err)
	}
	in, err := s.importFrom(FormatPostman, file)
	if err != nil || in.Requests != 1 || in.Collection != storage.DefaultCollection+" 2" {
		t.Fatal(in, err)
	}
	all, err := s.List()
	if err != nil || len(all.Requests) != 2 {
		t.Fatal(all, err)
	}
}

func TestOpenAPIImportMakesTheCollectionAndItsEnvironment(t *testing.T) {
	dir := t.TempDir()
	envs := environments.New(filepath.Join(dir, "environments"), filepath.Join(dir, "secrets.key"))
	s := New(filepath.Join(dir, "collections"), typedsecrets.Store{}, noMarks(t), nil, nil, nil, envs)
	spec := `{"openapi": "3.0.0", "info": {"title": "Shop"}, "servers": [{"url": "https://shop.test"}],
		"paths": {"/a": {"get": {}}}}`

	in, err := s.ImportText(FormatOpenAPI, "shop.json", spec)
	if err != nil || in.Collection != "Shop" || len(in.Environments) != 1 || in.Environments[0] != "Shop" || in.Requests != 1 {
		t.Fatal(in, err)
	}
	list, err := envs.List()
	if err != nil || len(list.Environments) != 1 || list.Environments[0].Values()["baseUrl"] != "https://shop.test" {
		t.Fatal(list, err)
	}
	// The format is the one the user chose, so a file of another is refused.
	if _, err := s.ImportText(FormatPostman, "shop.json", spec); err == nil {
		t.Fatal("an OpenAPI file was read as a Postman collection")
	}
}

func TestAWayfareExportCarriesTheEnvironments(t *testing.T) {
	dir := t.TempDir()
	envs := environments.New(filepath.Join(dir, "environments"), filepath.Join(dir, "secrets.key"))
	s := New(filepath.Join(dir, "collections"), typedsecrets.Store{}, noMarks(t), nil, nil, nil, envs)
	if _, err := s.List(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(storage.DefaultCollection, "", storage.Request{Name: "A", Method: "GET", URL: "{{host}}"}); err != nil {
		t.Fatal(err)
	}
	if _, err := envs.Add(environment.Environment{Name: "Dev", Variables: []environment.Variable{{Key: "host", Value: "http://a.test"}}}); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(dir, "out.wayfare.json")
	out, err := s.exportTo(storage.DefaultCollection, FormatWayfare, file)
	if err != nil || len(out.Environments) != 1 {
		t.Fatal(out, err)
	}
	in, err := s.importFrom(FormatWayfare, file)
	if err != nil || in.Requests != 1 || len(in.Environments) != 1 || in.Environments[0] != "Dev 2" {
		t.Fatal(in, err)
	}
}

func TestAPostmanEnvironmentIsImportedAlone(t *testing.T) {
	dir := t.TempDir()
	envs := environments.New(filepath.Join(dir, "environments"), filepath.Join(dir, "secrets.key"))
	s := New(filepath.Join(dir, "collections"), typedsecrets.Store{}, noMarks(t), nil, nil, nil, envs)
	in, err := s.ImportText(FormatPostmanEnvironment, "Staging.postman_environment.json",
		`{"name": "Staging", "values": [{"key": "host", "value": "http://s.test", "enabled": true}]}`)
	if err != nil || in.Collection != "" || len(in.Environments) != 1 || in.Environments[0] != "Staging" {
		t.Fatal(in, err)
	}
}
