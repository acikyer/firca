package setup

import (
	"bytes"
	"testing"
)

func TestClipboardUTF16HasNoBOMAndNoTerminator(t *testing.T) {
	got, err := ClipboardUTF16(`C:\Users\Işıl\Firca`)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != 0x43 || got[1] != 0x00 {
		t.Fatalf("starts with % X, want 43 00 (a BOM is FF FE)", got[:2])
	}
	if !bytes.Contains(got, []byte{0x31, 0x01}) || !bytes.Contains(got, []byte{0x5F, 0x01}) {
		t.Fatalf("dotless i and s-cedilla are not encoded as UTF-16LE: % X", got)
	}
	if want := 2 * len([]rune(`C:\Users\Işıl\Firca`)); len(got) != want {
		t.Fatalf("length = %d, want %d", len(got), want)
	}
	if bytes.HasSuffix(got, []byte{0, 0}) {
		t.Fatal("terminator was kept")
	}
}

func TestClipboardUTF16RejectsNUL(t *testing.T) {
	if _, err := ClipboardUTF16("a\x00b"); err == nil {
		t.Fatal("NUL accepted")
	}
}
