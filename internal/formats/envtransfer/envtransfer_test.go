package envtransfer

import (
	"reflect"
	"strings"
	"testing"

	"wayfare/internal/store/environment"
)

var sample = environment.Environment{Name: "Local", Variables: []environment.Variable{
	{Key: "baseUrl", Value: "http://localhost:3000"},
	{Key: "old", Value: "x", Off: true},
	{Key: "token", Secret: true},
}}

// formats are every format, for the tests that try them all.
var formats = []Format{Wayfare, Postman}

func TestEveryFormatRoundTrips(t *testing.T) {
	for _, f := range formats {
		data, err := Encode(sample, f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		got, err := Decode(data, f, "Local")
		if err != nil || !reflect.DeepEqual(got, sample) {
			t.Errorf("%s: got %+v, %v\n%s", f, got, err, data)
		}
	}
}

func TestSecretValuesAreNeverWritten(t *testing.T) {
	e := environment.Environment{Name: "Prod", Variables: []environment.Variable{{Key: "key", Value: "hunter2", Secret: true}}}
	for _, f := range formats {
		data, err := Encode(e, f)
		if err != nil || strings.Contains(string(data), "hunter2") {
			t.Errorf("%s wrote a secret: %s, %v", f, data, err)
		}
	}
}

func TestOneFormatIsNotTakenForAnother(t *testing.T) {
	for _, from := range formats {
		data, _ := Encode(sample, from)
		for _, as := range formats {
			if from == as {
				continue
			}
			if _, err := Decode(data, as, "x"); err == nil {
				t.Errorf("%s was read as %s", from, as)
			}
		}
	}
	for _, f := range formats {
		for _, nonsense := range []string{"", "nonsense", "[]", "{}"} {
			if _, err := Decode([]byte(nonsense), f, "x"); err == nil {
				t.Errorf("%q was read as %s", nonsense, f)
			}
		}
	}
}

func TestNameComesFromTheFileOrElseTheCaller(t *testing.T) {
	data, _ := Encode(sample, Postman)
	got, _ := Decode(data, Postman, "Other")
	if got.Name != "Local" {
		t.Errorf("name %q", got.Name)
	}
	got, _ = Decode([]byte(`{"format": "wayfare-environment", "version": 1, "name": "", "variables": []}`), Wayfare, " Dev ")
	if got.Name != "Dev" {
		t.Errorf("name %q", got.Name)
	}
}

func TestNewerWayfareFileIsRefused(t *testing.T) {
	if _, err := Decode([]byte(`{"format":"wayfare-environment","version":99,"variables":[]}`), Wayfare, ""); err == nil {
		t.Error("a newer version was read")
	}
}

func TestBrokenJSONSaysWhere(t *testing.T) {
	text := "{\n  \"format\": \"wayfare-environment\",\n  \"version\": 1\n  \"variables\": []\n}"
	_, err := Decode([]byte(text), Wayfare, "")
	if err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Errorf("got %v", err)
	}
	// a string that is not closed is on the line where it opens
	_, err = Decode([]byte("{\n  \"format\": \"wayfare-environment,\n  \"version\": 1\n}"), Wayfare, "")
	if err == nil || !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "wayfare-environment,") {
		t.Errorf("got %v", err)
	}
	// a curly quote, which a text field may put there, is said to be one
	_, err = Decode([]byte("{\n  \"name\": \"a”\n}"), Wayfare, "")
	if err == nil || !strings.Contains(err.Error(), "curly quote") {
		t.Errorf("got %v", err)
	}
	// valid JSON of another kind is said to be that
	if _, err := Decode([]byte(`{"values": []}`), Wayfare, ""); err == nil || strings.Contains(err.Error(), "valid JSON") {
		t.Errorf("got %v", err)
	}
}
