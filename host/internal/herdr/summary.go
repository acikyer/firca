package herdr

import (
	"context"
	"strings"

	"github.com/acikyer/firca/host/internal/jstext"
)

const (
	// labelReadLines only serves the labeled-sentence search; the plain tail keeps the old 18-line read.
	labelReadLines  = "400"
	tailReadLines   = "18"
	summaryMaxLines = 5
	summaryMaxUnits = 420
)

const decorationRunes = "─━═-╭╰│┌└>❯π"

// decorationOnly reports lines made solely of box-drawing or prompt glyphs and JavaScript whitespace.
func decorationOnly(line string) bool {
	for _, r := range line {
		if !jstext.IsSpace(r) && !strings.ContainsRune(decorationRunes, r) {
			return false
		}
	}
	return true
}

const (
	escByte = 0x1b
	belByte = 0x07
)

func isLetter(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') }

// stripANSI removes CSI and OSC escape sequences.
func stripANSI(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] != escByte || i+1 >= len(raw) || (raw[i+1] != '[' && raw[i+1] != ']') {
			b.WriteByte(raw[i])
			i++
			continue
		}
		osc := raw[i+1] == ']'
		i += 2
		for i < len(raw) && ((osc && raw[i] != belByte) || (!osc && !isLetter(raw[i]))) {
			i++
		}
		i++
	}
	return b.String()
}

// Tail returns the last meaningful terminal lines of an agent (history window of 18 lines), or "" when there are none.
func (c *Client) Tail(ctx context.Context, address string) string {
	out := c.Runner.HC(ctx, []string{"read", address, "--lines", tailReadLines})
	if out.Code != 0 || jstext.Trim(out.Stdout) == "" {
		return ""
	}
	var kept []string
	for _, line := range strings.Split(strings.ReplaceAll(stripANSI(out.Stdout), "\r\n", "\n"), "\n") {
		line = jstext.Trim(line)
		if line != "" && !decorationOnly(line) {
			kept = append(kept, line)
		}
	}
	if len(kept) > summaryMaxLines {
		kept = kept[len(kept)-summaryMaxLines:]
	}
	return jstext.Clip(strings.Join(kept, "\n"), summaryMaxUnits)
}

// Summary returns the sentence the agent wrote after label, else the plain tail.
func (c *Client) Summary(ctx context.Context, address, label string) string {
	if t, ok := c.Transcript(ctx, address); ok {
		if sentence, found := t.Labeled(label); found {
			return sentence
		}
	}
	return c.Tail(ctx, address)
}

// Finished reports whether a started request on this terminal is over.
func Finished(term Terminal, targetTurn *int) bool {
	if term.State != "live" || term.Status == nil {
		return false
	}
	advanced := targetTurn != nil && term.Turn != nil && *term.Turn > *targetTurn
	return *term.Status == "done" || (*term.Status == "idle" && advanced)
}
