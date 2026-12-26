package extensions

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"wayfare/internal/core/catalogue"
	release "wayfare/internal/core/extensions"
)

func TestCatalogueListsWhatThisAppCanUse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"version": 1, "extensions": [
			{"id": "nord", "type": "theme", "name": "Nord", "publisher": "A", "version": "1.0.0", "minAppVersion": "1.1.0", "mode": "dark", "icon": "icon.png"},
			{"id": "later", "type": "theme", "name": "Later", "publisher": "A", "version": "1.0.0", "minAppVersion": "1.3.0", "mode": "dark"},
			{"id": "wayfare-cli", "type": "tool", "name": "CLI", "publisher": "A", "minAppVersion": "1.1.0"},
			{"id": "new-tool", "type": "tool", "name": "New", "publisher": "A", "minAppVersion": "1.1.0"}
		]}`))
	}))
	defer server.Close()
	s := &ExtensionService{catalogue: catalogue.Client{Address: server.URL}, release: release.Release{Tag: "v1.2.0"}}
	list, err := s.Catalogue(t.Context())
	if err != nil || len(list) != 3 {
		t.Fatalf("got %+v, %v", list, err)
	}
	if list[0].IconAddress != server.URL+"/theme/nord/icon.png" || list[0].Needs != "" {
		t.Errorf("got %+v", list[0])
	}
	if list[1].IconAddress != "" || list[1].Needs != "1.3.0" {
		t.Errorf("got %+v", list[1])
	}
	if list[2].ID != program {
		t.Errorf("got %+v", list[2])
	}
}
