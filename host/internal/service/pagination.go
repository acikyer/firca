package service

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/acikyer/firca/host/internal/nativemsg"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
	"github.com/acikyer/firca/host/internal/validate"
)

// pageBudget keeps an encoded list_pins reply well under the native message limit.
const pageBudget = nativemsg.MaxOutgoing / 10 * 9

// position is the sort key of a pin: creation time, then id.
type position struct {
	createdAt int64
	id        string
}

func (p position) cursor() string { return fmt.Sprintf("%d:%s", p.createdAt, p.id) }

func parseCursor(raw string) (*position, error) {
	if raw == "" {
		return nil, nil
	}
	ts, id, ok := strings.Cut(raw, ":")
	n, err := strconv.ParseInt(ts, 10, 64)
	if !ok || err != nil || id == "" {
		return nil, &validate.Error{Code: protocol.CodeInvalid, Message: "invalid cursor"}
	}
	return &position{createdAt: n, id: id}, nil
}

func isAfter(r store.Record, p *position) bool {
	if p == nil {
		return true
	}
	if r.CreatedAt != p.createdAt {
		return r.CreatedAt > p.createdAt
	}
	return r.ID > p.id
}

// pageOfPins fills one reply page after the cursor and returns the cursor of the next page ("" on the last).
func pageOfPins(id string, shell protocol.PinsPayload, records []store.Record, after *position, budget int) ([]protocol.Pin, string, error) {
	shell.Pins = []protocol.Pin{}
	shell.NextCursor = position{createdAt: 1<<63 - 1, id: strings.Repeat("0", 36)}.cursor()
	head, err := json.Marshal(protocol.Response{Type: protocol.TypePins, ID: id, Payload: shell})
	if err != nil {
		return nil, "", fmt.Errorf("measure reply: %w", err)
	}
	used := len(head)
	pins := []protocol.Pin{}
	var last store.Record
	for _, r := range records {
		if !isAfter(r, after) {
			continue
		}
		pin := toPin(r)
		raw, err := json.Marshal(pin)
		if err != nil {
			return nil, "", fmt.Errorf("measure pin: %w", err)
		}
		if len(pins) > 0 && used+len(raw)+1 > budget {
			return pins, position{createdAt: last.CreatedAt, id: last.ID}.cursor(), nil
		}
		used += len(raw) + 1
		pins = append(pins, pin)
		last = r
	}
	return pins, "", nil
}
