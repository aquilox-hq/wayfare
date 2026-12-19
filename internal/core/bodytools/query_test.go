package bodytools

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const store = `{
	"store": {
		"book": [
			{"title": "Sayings", "price": 8.95, "tags": ["old"]},
			{"title": "Sword", "price": 12.99, "isbn": "0-553"}
		],
		"bicycle": {"color": "red", "price": 19.95},
		"odd key": "x",
		"esc\"aped": 1
	}
}`

func TestPicksWhatAPathNames(t *testing.T) {
	for path, want := range map[string]string{
		`$`:                        `[` + compact(store) + `]`,
		`$.store.book[0].title`:    `["Sayings"]`,
		`$.store.book[*].price`:    `[8.95,12.99]`,
		`$.store.book[1]`:          `[{"title":"Sword","price":12.99,"isbn":"0-553"}]`,
		`$..price`:                 `[8.95,12.99,19.95]`,
		`$.store['odd key']`:       `["x"]`,
		`$.store["bicycle"].color`: `["red"]`,
		`$['store']['esc"aped']`:   `[1]`,
		`$..book[1].isbn`:          `["0-553"]`,
		`$.store.*.color`:          `["red"]`,
		`$..tags[0]`:               `["old"]`,
		`$..[0].title`:             `["Sayings"]`,
		`$.store.nothing`:          `[]`,
		`$.store.book[5]`:          `[]`,
	} {
		got, err := Query(context.Background(), strings.NewReader(store), path, 1<<20)
		if err != nil || string(got) != want {
			t.Errorf("%s: got %s, %v; want %s", path, got, err, want)
		}
	}
}

func TestPicksNestedValuesInOrder(t *testing.T) {
	got, err := Query(context.Background(), strings.NewReader(`{"a":{"a":1}}`), `$..a`, 100)
	if err != nil || string(got) != `[{"a":1},1]` {
		t.Errorf("got %s, %v", got, err)
	}
}

func TestSaysWhatIsWrongWithAPath(t *testing.T) {
	for _, path := range []string{``, `store`, `$.`, `$..`, `$[`, `$[?(@.x==1)]`, `$[-1]`, `$x`, `$...a`} {
		if _, err := parsePath(path); err == nil {
			t.Errorf("%q: no error", path)
		}
	}
}

func TestSaysWhatIsWrongWithTheBody(t *testing.T) {
	for _, body := range []string{`{"a":}`, `{"a":1`, `[1,]`, `{"a":1} x`, `nul`} {
		if _, err := Query(context.Background(), strings.NewReader(body), `$`, 100); err == nil {
			t.Errorf("%q: no error", body)
		}
	}
}

func TestQueryStopsAtTheLimit(t *testing.T) {
	_, err := Query(context.Background(), strings.NewReader(`["`+strings.Repeat("x", 100)+`"]`), `$[0]`, 50)
	if !errors.Is(err, ErrTooLong) {
		t.Errorf("error %v", err)
	}
}

func TestQueryStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body := "[" + strings.Repeat("1,", 10000) + "1]"
	if _, err := Query(ctx, strings.NewReader(body), `$[0]`, 100); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v", err)
	}
}

func BenchmarkQuery50MB(b *testing.B) {
	item := `{"id":1,"name":"item","tags":["a","b"],"nested":{"price":9.5}},`
	body := "[" + strings.Repeat(item, 50<<20/len(item)) + "{}]"
	b.SetBytes(int64(len(body)))
	for b.Loop() {
		if _, err := Query(context.Background(), strings.NewReader(body), `$[*].nested.price`, 8<<20); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearch50MB(b *testing.B) {
	body := strings.Repeat("some line of text with words\n", 50<<20/30) + "needle"
	b.SetBytes(int64(len(body)))
	for b.Loop() {
		if _, _, err := Search(context.Background(), strings.NewReader(body), "NEEDLE", 1000); err != nil {
			b.Fatal(err)
		}
	}
}

// compact is JSON without the white space outside strings, as Query copies it.
func compact(text string) string {
	var out strings.Builder
	inString := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case inString && c == '\\':
			out.WriteByte(c)
			i++
			out.WriteByte(text[i])
			continue
		case c == '"':
			inString = !inString
		case !inString && (c == ' ' || c == '\n' || c == '\t'):
			continue
		}
		out.WriteByte(c)
	}
	return out.String()
}
