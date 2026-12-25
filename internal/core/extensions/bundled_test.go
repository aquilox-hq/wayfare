package extensions

import (
	"bytes"
	"compress/gzip"
	"testing"
)

// In the repository both files are empty; as a release is built, this checks
// what was put in.
func TestTheToolIsEmptyOrWhole(t *testing.T) {
	tool := CommandLineTool()
	if tool.Version == "" {
		if len(tool.Packed) != 0 {
			t.Error("a program without a version")
		}
		return
	}
	program, err := tool.Unpack()
	if err != nil || !bytes.Contains(program, []byte(tool.Version)) {
		t.Errorf("a program of %d bytes, %v, that does not hold its version %s", len(program), err, tool.Version)
	}
}

func TestUnpack(t *testing.T) {
	var packed bytes.Buffer
	w := gzip.NewWriter(&packed)
	_, _ = w.Write([]byte("the program"))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	whole := packed.Bytes()
	if got, err := (Program{"v1", whole}).Unpack(); err != nil || string(got) != "the program" {
		t.Errorf("got %q, %v", got, err)
	}
	for name, p := range map[string]Program{
		"no program": {},
		"cut short":  {"v1", whole[:len(whole)-4]},
		"not packed": {"v1", []byte("the program")},
	} {
		if got, err := p.Unpack(); err == nil {
			t.Errorf("%s: got %q", name, got)
		}
	}
}
