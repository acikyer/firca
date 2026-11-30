// Package nativemsg reads and writes Chrome native messaging frames.
package nativemsg

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	// MaxOutgoing is Chrome's limit for a single message sent by a host.
	MaxOutgoing = 1 << 20
	// MaxIncoming bounds memory use for messages sent by the extension.
	MaxIncoming = 64 << 20
)

var (
	// ErrTooLarge reports a frame that exceeds the size limit.
	ErrTooLarge = errors.New("native message exceeds size limit")
)

// Read returns the next frame payload; io.EOF means a clean end on a frame boundary.
func Read(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.EOF
		}
		return nil, fmt.Errorf("read frame header: %w", err)
	}
	size := binary.LittleEndian.Uint32(header[:])
	if size > MaxIncoming {
		return nil, fmt.Errorf("incoming frame of %d bytes: %w", size, ErrTooLarge)
	}
	payload := make([]byte, size)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, fmt.Errorf("read frame payload: %w", err)
	}
	return payload, nil
}

// Write sends payload as a single frame.
func Write(w io.Writer, payload []byte) error {
	if len(payload) > MaxOutgoing {
		return fmt.Errorf("outgoing frame of %d bytes: %w", len(payload), ErrTooLarge)
	}
	frame := make([]byte, 4, 4+len(payload))
	binary.LittleEndian.PutUint32(frame, uint32(len(payload))) // #nosec G115 -- bounded by MaxOutgoing above
	frame = append(frame, payload...)
	if _, err := w.Write(frame); err != nil {
		return fmt.Errorf("write frame: %w", err)
	}
	return nil
}
