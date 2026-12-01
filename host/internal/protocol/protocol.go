// Package protocol defines the messages exchanged with the extension.
package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/acikyer/firca/host/internal/nativemsg"
)

// Request is a message sent by the extension.
type Request struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Response is a message sent by the host.
type Response struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Payload any    `json:"payload,omitempty"`
}

// PongPayload carries host build information.
type PongPayload struct {
	Version string `json:"version"`
}

// ErrorPayload describes a failed request.
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Handler turns one raw frame into a response; it never fails the process.
type Handler func(raw []byte) Response

const maxEchoedIDLen = 256

// Truncate shortens s to at most limit bytes on a rune boundary.
func Truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return strings.ToValidUTF8(s[:limit], "") + "..."
}

// ErrorResponse builds an error reply.
func ErrorResponse(id, code, message string) Response {
	return Response{Type: TypeError, ID: id, Payload: ErrorPayload{Code: code, Message: message}}
}

// Serve answers frames from r on w until the input ends cleanly.
func Serve(r io.Reader, w io.Writer, handle Handler) error {
	for {
		raw, err := nativemsg.Read(r)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		out, err := encodeResponse(handle(raw))
		if err != nil {
			return err
		}
		if err := nativemsg.Write(w, out); err != nil {
			return err
		}
	}
}

// encodeResponse swaps a response that cannot fit in one frame for a short error.
func encodeResponse(resp Response) ([]byte, error) {
	out, err := json.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("encode response: %w", err)
	}
	if len(out) <= nativemsg.MaxOutgoing {
		return out, nil
	}
	id := resp.ID
	if len(id) > maxEchoedIDLen {
		id = ""
	}
	out, err = json.Marshal(ErrorResponse(id, CodeTooLarge, "response exceeds the native message size limit"))
	if err != nil {
		return nil, fmt.Errorf("encode response: %w", err)
	}
	return out, nil
}
