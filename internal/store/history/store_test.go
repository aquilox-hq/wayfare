package history

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wayfare/internal/store/storage"
)

func entry(url string) Entry {
	return Entry{Request: storage.Request{Method: "GET", URL: url}, Status: 200}
}

func TestKeepsTheNewestFirst(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	for range Max + 5 {
		if err := store.Add("a", entry("x")); err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.List("a")
	if err != nil || len(got) != Max || got[0].ID != Max+5 || got[Max-1].ID != 6 {
		t.Fatalf("%d entries, %v", len(got), err)
	}
	if err := store.Delete("a", got[0].ID); err != nil {
		t.Fatal(err)
	}
	if got, err = store.List("a"); err != nil || len(got) != Max-1 || got[0].ID != Max+4 {
		t.Errorf("after delete: %d entries, %v", len(got), err)
	}
	if other, err := store.List("b"); err != nil || len(other) != 0 {
		t.Errorf("another collection has %d, %v", len(other), err)
	}
}

func TestFollowsItsCollection(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	if err := store.Add("a", entry("x")); err != nil {
		t.Fatal(err)
	}
	if err := store.Rename("a", "b"); err != nil {
		t.Fatal(err)
	}
	if err := store.Rename("none", "c"); err != nil {
		t.Error(err)
	}
	if got, _ := store.List("b"); len(got) != 1 {
		t.Errorf("renamed to %d entries", len(got))
	}
	if err := store.Clear("b"); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.List("b"); len(got) != 0 {
		t.Errorf("cleared to %d entries", len(got))
	}
	if _, err := store.List("../b"); err == nil {
		t.Error("read outside the folder")
	}
}

func TestWritesNoSecrets(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	e := entry("https://amy:hunter2@example.com/a")
	e.Request.Auth, e.Request.Bearer.Token = storage.AuthBearer, "tok-secret"
	e.Request.Headers = []storage.Row{
		{Key: "Authorization", Value: "Bearer abc-secret"},
		{Key: "cookie", Value: "id=sess-secret"},
		{Key: "X-Api-Key", Value: "{{key}}"},
		{Key: "Accept", Value: "text/plain"},
	}
	e.Request.Body.Text = strings.Repeat("x", MaxBody+1)
	if err := store.Add("a", e); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(store.Dir, "a.json"))
	if err != nil || strings.Contains(string(data), "secret") || strings.Contains(string(data), "hunter2") {
		t.Fatalf("%s %v", data, err)
	}
	got, _ := store.List("a")
	headers := got[0].Request.Headers
	if got[0].Request.URL != "https://amy@example.com/a" || !headers[0].Off || headers[2].Value != "{{key}}" || headers[3].Value != "text/plain" || !got[0].BodyLeftOut {
		t.Errorf("got %+v", got[0])
	}
	if e.Request.Headers[0].Value == "" {
		t.Error("changed what it was given")
	}

	e = entry("x")
	e.Request.Auth, e.Request.Bearer.Token = storage.AuthBearer, "{{token}}"
	if err := store.Add("a", e); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.List("a"); got[0].Request.Bearer.Token != "{{token}}" {
		t.Errorf("token %q", got[0].Request.Bearer.Token)
	}
}

func TestKeepsNoScript(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	e := entry("x")
	e.Request.Pre = "pm.environment.set('k', 'v')"
	e.Request.Tests = "test('x', () => {})"
	if err := store.Add("a", e); err != nil {
		t.Fatal(err)
	}
	got, err := store.List("a")
	if err != nil || len(got) != 1 || got[0].Request.Tests != "" || got[0].Request.Pre != "" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestReadsTheTokenOfAnOlderFile(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	old := `{"version":1,"entries":[{"id":1,"token":"{{token}}","request":{"auth":"bearer"}}]}`
	if err := os.WriteFile(filepath.Join(store.Dir, "a.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := store.List("a")
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Request.Bearer.Token != "{{token}}" || got[0].Token != "" {
		t.Errorf("got %+v", got[0])
	}
}
