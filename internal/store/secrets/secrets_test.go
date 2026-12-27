package secrets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newKey(t *testing.T) Key {
	t.Helper()
	return Key{File: filepath.Join(t.TempDir(), "wayfare", "secrets.key")}
}

func encrypt(t *testing.T, k Key, value string) string {
	t.Helper()
	text, err := k.Encrypt(value)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestDecryptGivesTheValueBack(t *testing.T) {
	k := newKey(t)
	const value = "pässword 🔑"
	first, second := encrypt(t, k, value), encrypt(t, k, value)
	if first == second || strings.Contains(first, value) {
		t.Errorf("got %q and %q", first, second)
	}
	for _, text := range []string{first, second} {
		if got, err := k.Decrypt(text); err != nil || got != value {
			t.Errorf("got %q, %v", got, err)
		}
	}
	info, err := os.Stat(k.File)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("others can read the key: %v", mode)
	}
}

func TestDecryptRefusesWhatItDidNotEncrypt(t *testing.T) {
	k := newKey(t)
	text := encrypt(t, k, "value")
	changed := "A" + text[1:]
	if changed == text {
		changed = "B" + text[1:]
	}
	for _, bad := range []string{"", "not base64!", "QUJD", changed, encrypt(t, newKey(t), "value")} {
		if got, err := k.Decrypt(bad); err == nil {
			t.Errorf("%q gave %q", bad, got)
		}
	}
}

func TestDecryptMakesNoKey(t *testing.T) {
	k := newKey(t)
	if _, err := k.Decrypt("QUJD"); err == nil {
		t.Error("it decrypted with no key")
	}
	if _, err := os.Stat(filepath.Dir(k.File)); err == nil {
		t.Error("it made the folder of the key")
	}
}

func TestADamagedKeyIsNotReplaced(t *testing.T) {
	k := Key{File: filepath.Join(t.TempDir(), "secrets.key")}
	if err := os.WriteFile(k.File, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Encrypt("value"); err == nil {
		t.Error("it encrypted with a damaged key")
	}
	if got, _ := os.ReadFile(k.File); string(got) != "damaged" {
		t.Errorf("the file is now %q", got)
	}
}
