// Package jstext reproduces the string semantics the extension and the legacy bridge relied on.
package jstext

import (
	"strings"
	"unicode"
	"unicode/utf16"
)

// IsSpace reports whether r is whitespace for String.prototype.trim.
func IsSpace(r rune) bool {
	return r == 0xFEFF || (unicode.IsSpace(r) && r != 0x85)
}

// Trim removes leading and trailing whitespace the way String.prototype.trim does.
func Trim(s string) string { return strings.TrimFunc(s, IsSpace) }

// Lower lowercases machine text without locale rules.
func Lower(s string) string { return strings.Map(unicode.ToLower, s) }

// Clip keeps at most units UTF-16 code units of s.
func Clip(s string, units int) string {
	n := 0
	for i, r := range s {
		n += utf16.RuneLen(r)
		if n > units {
			return s[:i]
		}
	}
	return s
}

// Len counts UTF-16 code units, the unit String.prototype.length reports.
func Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}
