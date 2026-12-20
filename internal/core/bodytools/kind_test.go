package bodytools

import (
	"strings"
	"testing"
)

func TestSaysWhatABodyIs(t *testing.T) {
	for _, c := range []struct {
		head        string
		contentType string
		kind        Kind
	}{
		{`{"a":1}`, "application/json", KindText},
		{"plain", "", KindText},
		{"caf\xe9", "text/plain; charset=iso-8859-1", KindText}, // Latin-1 is text
		{"caf\xe9", "application/octet-stream", KindBinary},
		{"PK\x03\x04\x00\x00", "application/zip", KindBinary},
		{"a\x00b", "text/plain", KindBinary},
		{"\x89PNG\r\n\x1a\n", "", KindBinary},
		{strings.Repeat("a", sniffBytes-2) + "😀 and more", "", KindText}, // a character cut where the look stops
		{"", "application/octet-stream", KindText},
		{"\x89PNG", "image/png", KindImage},
		{"%PDF-1.7", "Application/PDF; name=a.pdf", KindPDF},
		{"<svg/>", "image/svg+xml", KindText}, // it can hold a script
		{"<p>", "text/html", KindText},
	} {
		if got := KindOf([]byte(c.head), c.contentType); got != c.kind {
			t.Errorf("%q, %q: %s", c.head, c.contentType, got)
		}
	}
}

func BenchmarkHex512KB(b *testing.B) {
	data := make([]byte, 512<<10)
	for i := range data {
		data[i] = byte(i)
	}
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		_ = Hex(data, 0)
	}
}

func TestLaysOutBytesAsHex(t *testing.T) {
	got := Hex([]byte("Hello, world!\n\x00\xff\x01xyz"), 0x10)
	want := "" +
		"00000010  48 65 6c 6c 6f 2c 20 77  6f 72 6c 64 21 0a 00 ff  |Hello, world!...|\n" +
		"00000020  01 78 79 7a                                       |.xyz|\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if lines := strings.Count(Hex(make([]byte, 64), 0), "\n"); lines != 4 {
		t.Errorf("%d lines for 64 bytes", lines)
	}
}
