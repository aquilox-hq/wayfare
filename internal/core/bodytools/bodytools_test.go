package bodytools

import (
	"io"
	"strings"
	"testing"
)

func pretty(t *testing.T, in string) string {
	t.Helper()
	var out strings.Builder
	if err := Pretty(strings.NewReader(in), &out); err != nil {
		t.Fatalf("%q: %v", in, err)
	}
	return out.String()
}

func TestIndentsJSON(t *testing.T) {
	for in, want := range map[string]string{
		`{"a":1,"b":[true,null,"x"],"c":{}}`: "{\n  \"a\": 1,\n  \"b\": [\n    true,\n    null,\n    \"x\"\n  ],\n  \"c\": {}\n}",
		`[]`:                                 "[]",
		`  "text"  `:                         `"text"`,
		`[[1],{"k":[]}]`:                     "[\n  [\n    1\n  ],\n  {\n    \"k\": []\n  }\n]",
	} {
		if got := pretty(t, in); got != want {
			t.Errorf("%s:\ngot  %q\nwant %q", in, got, want)
		}
	}
}

func TestKeepsValuesAsTheyWere(t *testing.T) {
	// numbers and strings, escapes and all, are written as the server sent them
	got := pretty(t, `{"big":12345678901234567890,"e":1.50e3,"html":"<b>&amp;</b>","quote":"a\"b\u00e9 é"}`)
	want := "{\n  \"big\": 12345678901234567890,\n  \"e\": 1.50e3,\n  \"html\": \"<b>&amp;</b>\",\n  \"quote\": \"a\\\"b\\u00e9 é\"\n}"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestWritesValuesOneUnderAnother(t *testing.T) {
	if got := pretty(t, "{\"a\":1}\n{\"a\":2}\n"); got != "{\n  \"a\": 1\n}\n{\n  \"a\": 2\n}" {
		t.Errorf("got %q", got)
	}
}

func TestStopsAtWhatIsNotJSON(t *testing.T) {
	for _, in := range []string{`{"a":}`, `{"a":1`, `<html>`, `[1,]`} {
		if err := Pretty(strings.NewReader(in), &strings.Builder{}); err == nil {
			t.Errorf("%q: no error", in)
		}
	}
}

func TestCutsAPageAtAWholeCharacter(t *testing.T) {
	text := []byte("aé€😀") // 1, 2, 3 and 4 bytes
	for n, want := range map[int]string{
		1: "a", 2: "a", 3: "aé", 4: "aé", 5: "aé", 6: "aé€", 9: "aé€", 10: "aé€😀",
	} {
		if got := string(WholeRunes(text[:n])); got != want {
			t.Errorf("%d bytes: got %q, want %q", n, got, want)
		}
	}
	// bytes that are not UTF-8 are kept, so that a page always moves on
	if got := WholeRunes([]byte{0xff, 0xfe}); len(got) != 2 {
		t.Errorf("binary: got %v", got)
	}
}

func BenchmarkPretty50MB(b *testing.B) {
	var body strings.Builder
	body.WriteByte('[')
	for n := 0; body.Len() < 50<<20; n++ {
		if n > 0 {
			body.WriteByte(',')
		}
		body.WriteString(`{"id":1,"name":"user","tags":["a","b"],"ok":true}`)
	}
	body.WriteByte(']')
	text := body.String()
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		if err := Pretty(strings.NewReader(text), io.Discard); err != nil {
			b.Fatal(err)
		}
	}
}
