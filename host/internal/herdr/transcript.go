package herdr

import (
	"context"
	"strings"
	"unicode"

	"github.com/acikyer/firca/host/internal/jstext"
)

// Transcript is the cleaned terminal history of an agent, one trimmed entry per screen line.
type Transcript struct {
	lines []string
}

const (
	// bulletRunes start an agent's reply lines or list items.
	bulletRunes = "●⏺•✦-*+>❯"
	// emphasisRunes wrap a label or sentence in markdown.
	emphasisRunes      = "*_`"
	summaryLabelPrefix = "Fırça özeti "
)

func isBullet(r rune) bool   { return strings.ContainsRune(bulletRunes, r) }
func isEmphasis(r rune) bool { return strings.ContainsRune(emphasisRunes, r) }
func isLead(r rune) bool     { return jstext.IsSpace(r) || isBullet(r) || isEmphasis(r) }

// Transcript reads the agent's recent history; ok is false when hc returns nothing.
func (c *Client) Transcript(ctx context.Context, address string) (Transcript, bool) {
	out := c.Runner.HC(ctx, []string{"read", address, "--lines", labelReadLines})
	if out.Code != 0 || jstext.Trim(out.Stdout) == "" {
		return Transcript{}, false
	}
	raw := strings.Split(strings.ReplaceAll(stripANSI(out.Stdout), "\r\n", "\n"), "\n")
	lines := make([]string, len(raw))
	for i, line := range raw {
		lines[i] = jstext.Trim(line)
	}
	return Transcript{lines: lines}, true
}

// afterLabel returns the text following label when the line starts with it after bullets and emphasis, plus the emphasis that wrapped the label.
func afterLabel(line, label string) (rest, wrapper string, ok bool) {
	trimmed := strings.TrimLeftFunc(line, isLead)
	rest, ok = strings.CutPrefix(trimmed, label)
	if !ok {
		return "", "", false
	}
	prefix := line[:len(line)-len(trimmed)]
	wrapper = prefix[len(strings.TrimRightFunc(prefix, isEmphasis)):]
	return rest, wrapper, true
}

// structuralPrefixes start lines that are layout, not part of a wrapped sentence.
var structuralPrefixes = []string{"|", "```", "⎿", "✻", "╭", "╰", "<hc "}

// numberedItem reports a "1. " or "1) " list marker.
func numberedItem(line string) bool {
	digits := strings.TrimLeftFunc(line, unicode.IsDigit)
	if len(digits) == len(line) || len(digits) < 2 {
		return false
	}
	return (digits[0] == '.' || digits[0] == ')') && digits[1] == ' '
}

// bulletItem reports a bullet followed by a space.
func bulletItem(line string) bool {
	for i, r := range line {
		if i == 0 {
			if !isBullet(r) {
				return false
			}
			continue
		}
		return unicode.IsSpace(r)
	}
	return false
}

// endsContinuation reports a line that cannot continue a wrapped sentence: blank, decoration, list item, table, code fence, tool or footer output, prompt echo or another summary label.
func endsContinuation(line string) bool {
	if line == "" || decorationOnly(line) || bulletItem(line) || numberedItem(line) {
		return true
	}
	if strings.HasPrefix(strings.TrimLeftFunc(line, isLead), summaryLabelPrefix) {
		return true
	}
	for _, prefix := range structuralPrefixes {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// stripPair removes one matching emphasis mark from both ends.
func stripPair(text string) string {
	for _, mark := range []string{"**", "__", "*", "_"} {
		if len(text) <= 2*len(mark) || !strings.HasPrefix(text, mark) || !strings.HasSuffix(text, mark) {
			continue
		}
		if inner := text[len(mark) : len(text)-len(mark)]; !strings.Contains(inner, mark) {
			return inner
		}
	}
	return text
}

// sentenceAt joins the text after the label on line i with the wrapped lines that follow it.
func (t Transcript) sentenceAt(i int, rest, wrapper string) string {
	closedLabel := wrapper != "" && strings.HasPrefix(rest, wrapper)
	if closedLabel {
		rest = strings.TrimPrefix(rest, wrapper)
	}
	parts := []string{jstext.Trim(rest)}
	for _, next := range t.lines[i+1:] {
		if endsContinuation(next) {
			break
		}
		parts = append(parts, next)
	}
	text := jstext.Trim(strings.Join(parts, " "))
	if wrapper != "" && !closedLabel {
		text = jstext.Trim(strings.TrimSuffix(text, wrapper))
	}
	return jstext.Clip(stripPair(text), summaryMaxUnits)
}

// Labeled returns the sentence the agent wrote after label, taking the last such line; the prompt's own "<...>" placeholder never counts.
func (t Transcript) Labeled(label string) (string, bool) {
	for i := len(t.lines) - 1; i >= 0; i-- {
		rest, wrapper, ok := afterLabel(t.lines[i], label)
		if !ok {
			continue
		}
		text := t.sentenceAt(i, rest, wrapper)
		if text != "" && !strings.HasPrefix(text, "<") {
			return text, true
		}
	}
	return "", false
}
