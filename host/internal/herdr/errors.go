// Package herdr talks to the Herdr terminal multiplexer through the hc and herdr-app commands.
package herdr

import "github.com/acikyer/firca/host/internal/protocol"

// Error is a failed Herdr operation with its protocol error code.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func fail(code, message string) *Error { return &Error{Code: code, Message: message} }

var (
	errConnection = fail(protocol.CodeConnection, "Herdr is not reachable")
	errNoAgent    = fail(protocol.CodeNoAgent, "no local running agent found")
)
