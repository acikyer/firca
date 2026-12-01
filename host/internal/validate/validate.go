// Package validate enforces the input limits of the extension protocol.
package validate

import (
	"fmt"
	"unicode/utf16"

	"github.com/acikyer/firca/host/internal/protocol"
)

// Limits of one request.
const (
	MaxBody          = 12 << 20
	MaxImage         = 8 << 20
	MaxAttachment    = 4 << 20
	MaxAttachments   = 5
	MaxNote          = 2000
	MaxTitle         = 300
	MaxURL           = 2000
	MaxExtraItems    = 10
	MaxErrorLines    = 20
	MaxErrorLineLen  = 400
	MaxAgentLen      = 120
	MaxRulePattern   = 500
	MaxRuleFolderLen = 300
)

// Error is a rejected input with its protocol error code.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func invalid(format string, args ...any) *Error {
	return &Error{Code: protocol.CodeInvalid, Message: fmt.Sprintf(format, args...)}
}

func tooLarge(format string, args ...any) *Error {
	return &Error{Code: protocol.CodeTooLarge, Message: fmt.Sprintf(format, args...)}
}

// jsLen counts UTF-16 code units, the unit the extension measures limits in.
func jsLen(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

func textBetween(s string, minLen, maxLen int) bool {
	n := jsLen(s)
	return n >= minLen && n <= maxLen
}

func inRange(v, lo, hi float64) bool { return v >= lo && v <= hi }
