package bodytools

import (
	"context"
	"strings"
	"testing"
	"unicode/utf16"
)

func search(t *testing.T, body, query string, limit int) ([]Match, bool) {
	t.Helper()
	found, more, err := Search(context.Background(), strings.NewReader(body), query, limit)
	if err != nil {
		t.Fatal(err)
	}
	return found, more
}

func TestFindsEveryPlaceWhateverTheCase(t *testing.T) {
	found, more := search(t, "Ada\nada\nbob ADA", "ada", 10)
	if more || len(found) != 3 {
		t.Fatalf("%+v %v", found, more)
	}
	for i, want := range []Match{{Offset: 0, At: 0, Line: 1, Text: "Ada"}, {Offset: 4, At: 4, Line: 2, Text: "ada"}, {Offset: 12, At: 12, Line: 3, Text: "bob ADA"}} {
		if found[i] != want {
			t.Errorf("%d: %+v, want %+v", i, found[i], want)
		}
	}
}

func TestCountsWhereAHitIsAsTheScreenDoes(t *testing.T) {
	// é is 2 bytes and 1 unit; 😀 is 4 bytes and 2 units
	body := "é😀\nx hit"
	found, _ := search(t, body, "hit", 1)
	at := strings.Index(body, "hit")
	units := len(utf16.Encode([]rune(body[:at])))
	if len(found) != 1 || found[0].Offset != int64(at) || found[0].At != int64(units) || found[0].Line != 2 {
		t.Errorf("%+v; want offset %d, at %d", found, at, units)
	}
}

func TestFindsAHitAcrossTwoChunks(t *testing.T) {
	// the hit, and a character before it, straddle the end of the first chunk
	body := strings.Repeat("a", chunk-3) + "é" + "needle" + strings.Repeat("b", 10)
	found, _ := search(t, body, "NEEDLE", 5)
	at := strings.Index(body, "needle")
	if len(found) != 1 || found[0].Offset != int64(at) || found[0].At != int64(at-1) {
		t.Errorf("%+v; want offset %d", found, at)
	}
}

func TestSearchStopsAtTheLimit(t *testing.T) {
	found, more := search(t, strings.Repeat("x", 10), "x", 4)
	if len(found) != 4 || !more {
		t.Errorf("%d found, more %v", len(found), more)
	}
	if found, more := search(t, "xx", "x", 2); len(found) != 2 || more {
		t.Errorf("exactly the limit: %d, more %v", len(found), more)
	}
}

func TestShowsAHitInItsLine(t *testing.T) {
	line := strings.Repeat("a", 100) + "HIT" + strings.Repeat("b", 100)
	found, _ := search(t, "before\n"+line+"\nafter", "hit", 1)
	if want := strings.Repeat("a", around) + "HIT" + strings.Repeat("b", around); found[0].Text != want {
		t.Errorf("got %q", found[0].Text)
	}
}

func TestStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := Search(ctx, strings.NewReader("x"), "x", 1); err == nil {
		t.Error("no error")
	}
}
