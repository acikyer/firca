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

// Message types.
const (
	TypePing  = "ping"
	TypePong  = "pong"
	TypeError = "error"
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
	Message string `json:"message"`
}

const (
	maxEchoedBytes = 64
	maxEchoedIDLen = 256
)

// Handle turns one raw frame into a response; it never fails the process.
func Handle(raw []byte, version string) Response {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return errorResponse("", "invalid JSON: "+err.Error())
	}
	switch req.Type {
	case TypePing:
		return Response{Type: TypePong, ID: req.ID, Payload: PongPayload{Version: version}}
	default:
		return errorResponse(req.ID, fmt.Sprintf("unknown message type %q", truncate(req.Type, maxEchoedBytes)))
	}
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return strings.ToValidUTF8(s[:limit], "") + "..."
}

func errorResponse(id, message string) Response {
	return Response{Type: TypeError, ID: id, Payload: ErrorPayload{Message: message}}
}

// Serve answers frames from r on w until the input ends cleanly.
func Serve(r io.Reader, w io.Writer, version string) error {
	for {
		raw, err := nativemsg.Read(r)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		out, err := encodeResponse(Handle(raw, version))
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
	out, err = json.Marshal(errorResponse(id, "response exceeds the native message size limit"))
	if err != nil {
		return nil, fmt.Errorf("encode response: %w", err)
	}
	return out, nil
}
