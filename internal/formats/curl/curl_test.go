package curl

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"wayfare/internal/core/engine"
	"wayfare/internal/store/storage"
)

func parse(t *testing.T, command string) Command {
	t.Helper()
	got, err := Parse(command)
	if err != nil {
		t.Fatalf("%s: %v", command, err)
	}
	return got
}

func TestReadsWhatABrowserCopies(t *testing.T) {
	got := parse(t, `curl 'https://api.test/users?page=2' \
  -X 'PATCH' \
  -H 'accept: application/json' \
  -H 'accept-encoding: gzip, br' \
  -H 'authorization: Bearer abc.def' \
  -H 'content-type: application/json' \
  -b 'session=1' \
  --data-raw $'{"name":"O\'Neil","note":"a\nb"}' \
  --compressed`)

	want := storage.Request{
		Method: "PATCH",
		URL:    "https://api.test/users?page=2",
		Headers: []storage.Row{
			{Key: "accept", Value: "application/json"},
			{Key: "content-type", Value: "application/json"},
			{Key: "Cookie", Value: "session=1"},
		},
		Body:   storage.Body{Type: storage.BodyJSON, Format: storage.RawText, Text: "{\"name\":\"O'Neil\",\"note\":\"a\nb\"}"},
		Auth:   storage.AuthBearer,
		Bearer: storage.Bearer{Token: "abc.def"},
	}
	if !reflect.DeepEqual(got.Request, want) {
		t.Errorf("got %+v", got.Request)
	}
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "Cookie") {
		t.Errorf("notes %q", got.Notes)
	}
}

func TestPicksMethodAndBody(t *testing.T) {
	for command, want := range map[string]struct {
		method, url string
		body        storage.BodyType
	}{
		`curl api.test`:                         {"GET", "api.test", storage.BodyNone},
		`$ curl -sSL "https://api.test"`:        {"GET", "https://api.test", storage.BodyNone},
		`curl -XDELETE --url api.test/1`:        {"DELETE", "api.test/1", storage.BodyNone},
		`curl api.test -d a=1 -d 'b=x+y'`:       {"POST", "api.test", storage.BodyURLEncoded},
		`curl api.test -d '{"a":1}'`:            {"POST", "api.test", storage.BodyRaw},
		`curl api.test --json '{"a":1}'`:        {"POST", "api.test", storage.BodyJSON},
		`curl -G api.test?a=1 -d b=2`:           {"GET", "api.test?a=1&b=2", storage.BodyNone},
		`curl -F a=1 api.test`:                  {"POST", "api.test", storage.BodyMultipart},
		`curl -X query api.test --json 1`:       {"QUERY", "api.test", storage.BodyJSON},
		`curl -I api.test`:                      {"HEAD", "api.test", storage.BodyNone},
		`curl -X OPTIONS api.test`:              {"OPTIONS", "api.test", storage.BodyNone},
		`curl -T a.txt api.test`:                {"PUT", "api.test", storage.BodyBinary},
		`curl api.test --upload-file a -X POST`: {"POST", "api.test", storage.BodyBinary},
		`curl api.test -H "X-A: \"q\" \z"`:      {"GET", "api.test", storage.BodyNone},
	} {
		got := parse(t, command).Request
		if got.Method != want.method || got.URL != want.url || got.Body.Type != want.body {
			t.Errorf("%s: %s %s %s", command, got.Method, got.URL, got.Body.Type)
		}
	}
}

func TestNeverTakesFiles(t *testing.T) {
	got := parse(t, `curl api.test -F 'photo=@/etc/passwd' -F "note=</etc/hosts"`)
	for _, row := range got.Request.Body.Multipart {
		if row.Value != "" || row.File || !row.Off {
			t.Errorf("row %+v", row)
		}
	}
	for _, command := range []string{
		`curl api.test -d @/etc/passwd`, `curl api.test --data-binary @/etc/passwd`,
		`curl api.test --data-urlencode x@/etc/passwd`, `curl api.test --json @/etc/passwd`,
		`curl api.test -T /etc/passwd`, `curl api.test -b /etc/passwd`, `curl api.test -H @/etc/passwd`,
	} {
		got := parse(t, command)
		if b := got.Request.Body; b.Text != "" || b.File != "" || len(b.Form) != 0 || len(got.Request.Headers) != 0 {
			t.Errorf("%s: %+v", command, got.Request)
		}
		if len(got.Notes) == 0 {
			t.Errorf("%s: nothing said", command)
		}
	}
}

func TestSaysWhatIsLeftOut(t *testing.T) {
	got := parse(t, `curl -k -m 5 --wat api.test '|' | jq .`)
	if got.Request.URL != "api.test" || len(got.Notes) != 5 {
		t.Errorf("%s %q", got.Request.URL, got.Notes)
	}
}

func TestRefusesWhatItCannotRead(t *testing.T) {
	for _, command := range []string{
		"", "wget api.test", "curl", "curl 'api.test", "curl api.test -H", "curl -X TRACE api.test", `curl ^"api.test^"`,
	} {
		if _, err := Parse(command); err == nil {
			t.Errorf("%q was accepted", command)
		}
	}
}

func TestWhatIsWrittenReadsBack(t *testing.T) {
	command, err := Format(engine.Request{
		Method:  "PUT",
		URL:     "https://api.test/a b?q=a b",
		Headers: []engine.Header{{Key: "Content-Type", Value: "application/json"}, {Key: "X-Empty"}},
		Body:    `{"name":"O'Neil"}`,
		Token:   "secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := parse(t, command)
	if got.Request.Method != "PUT" || got.Request.URL != "https://api.test/a b?q=a%20b" || got.Request.Bearer.Token != "secret" ||
		got.Request.Body.Text != `{"name":"O'Neil"}` || got.Request.Headers[1].Key != "X-Empty" || len(got.Notes) != 0 {
		t.Errorf("%s\n%+v %q", command, got.Request, got.Notes)
	}
}

func TestWritesEachKindOfBody(t *testing.T) {
	for _, test := range []struct {
		request engine.Request
		want    []string
	}{
		{engine.Request{Method: "GET"}, []string{"curl 'api.test'", "--location"}},
		{engine.Request{Method: "HEAD", NoRedirects: true}, []string{"curl 'api.test'", "--head"}},
		{engine.Request{Method: "HEAD", NoRedirects: true, Body: "x"},
			[]string{"curl 'api.test'", "--request 'HEAD'", "--header 'Content-Type:'", "--data-raw 'x'"}},
		{engine.Request{Method: "OPTIONS", NoRedirects: true}, []string{"curl 'api.test'", "--request 'OPTIONS'"}},
		{engine.Request{Method: "GET", NoRedirects: true, SkipVerify: true}, []string{"curl 'api.test'", "--insecure"}},
		{engine.Request{Method: "POST", NoRedirects: true, Encoding: engine.EncodingURL, Fields: []engine.Field{{Key: "a", Value: "x y"}}},
			[]string{"curl 'api.test'", "--data-raw 'a=x+y'"}},
		{engine.Request{Method: "POST", NoRedirects: true, Encoding: engine.EncodingMultipart,
			Fields: []engine.Field{{Key: "a", Value: "@not a file"}, {Key: "f", Value: "/tmp/a;b.txt", IsFile: true}}},
			[]string{"curl 'api.test'", "--form-string 'a=@not a file'", `--form 'f=@"/tmp/a;b.txt"'`}},
		{engine.Request{Method: "POST", NoRedirects: true, Body: "@x"},
			[]string{"curl 'api.test'", "--header 'Content-Type:'", "--data-raw '@x'"}},
	} {
		test.request.URL = "api.test"
		got, err := Format(test.request)
		if err != nil {
			t.Fatal(err)
		}
		if lines := strings.Split(got, " \\\n  "); !slices.Equal(lines, test.want) {
			t.Errorf("got %q, want %q", lines, test.want)
		}
	}
}

func TestReadsAndWritesSignIn(t *testing.T) {
	got := parse(t, `curl -u 'amit:pa:ss' api.test`)
	if got.Request.Auth != storage.AuthBasic || got.Request.Basic != (engine.BasicAuth{Username: "amit", Password: "pa:ss"}) || len(got.Request.Headers) != 0 {
		t.Errorf("got %+v", got.Request)
	}
	got = parse(t, `curl -u a:b -H 'Authorization: Digest x' api.test`)
	if got.Request.Auth != storage.AuthNone || len(got.Request.Headers) != 1 {
		t.Errorf("a header of its own: got %+v", got.Request)
	}

	for want, request := range map[string]engine.Request{
		`--user 'amit:s3cret'`:      {Basic: &engine.BasicAuth{Username: "amit", Password: "s3cret"}},
		`--header 'X-Key: k1'`:      {APIKey: &engine.APIKey{Name: "X-Key", Value: "k1", In: engine.InHeader}},
		`'api.test?a=1&key=k1#top'`: {URL: "api.test?a=1#top", APIKey: &engine.APIKey{Name: "key", Value: "k1", In: engine.InQuery}},
	} {
		if request.URL == "" {
			request.URL = "api.test"
		}
		request.Method = "GET"
		command, err := Format(request)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(command, want) {
			t.Errorf("got %s, want %s in it", command, want)
		}
	}
}
