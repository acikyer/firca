package jstext

import "testing"

func TestTrimMatchesJavaScript(t *testing.T) {
	tests := []struct{ in, want string }{
		{"  a  ", "a"},
		{"\uFEFFa\uFEFF", "a"},
		{"\u00A0a\u3000", "a"},
		{"\u2028a\u2029", "a"},
		{"\v\fa\t\n\r", "a"},
		{"\u0085a\u0085", "\u0085a\u0085"},
		{"\u200Ba\u200B", "\u200Ba\u200B"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := Trim(tc.in); got != tc.want {
			t.Errorf("Trim(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsSpaceSet(t *testing.T) {
	for _, r := range []rune{' ', '\t', '\v', '\u00A0', '\u1680', '\u2000', '\u200A', '\u202F', '\u205F', '\u3000', '\uFEFF'} {
		if !IsSpace(r) {
			t.Errorf("IsSpace(%U) = false", r)
		}
	}
	for _, r := range []rune{'a', '\u0085', '\u200B', '\u180E'} {
		if IsSpace(r) {
			t.Errorf("IsSpace(%U) = true", r)
		}
	}
}

func TestLowerIgnoresLocale(t *testing.T) {
	if got := Lower("ISTANBUL Ünal"); got != "istanbul ünal" {
		t.Fatalf("Lower = %q", got)
	}
}

func TestLenAndClipCountUTF16Units(t *testing.T) {
	if Len("a😀") != 3 || Len("") != 0 {
		t.Fatalf("Len wrong: %d", Len("a😀"))
	}
	if got := Clip("ab😀c", 3); got != "ab" {
		t.Fatalf("Clip splits a surrogate pair: %q", got)
	}
	if got := Clip("ab😀c", 4); got != "ab😀" {
		t.Fatalf("Clip = %q", got)
	}
	if got := Clip("abc", 10); got != "abc" {
		t.Fatalf("Clip = %q", got)
	}
}
