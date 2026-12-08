package validate

import (
	"strings"

	"github.com/acikyer/firca/host/internal/protocol"
)

const (
	coordLimit   = 100_000
	scrollLimit  = 1_000_000
	maxPathParts = 4
	maxDPR       = 16
)

type numField struct {
	name   string
	value  *float64
	lo, hi float64
}

func validatePosition(p *protocol.Position) error {
	if p == nil {
		return invalid("selector position is required")
	}
	fields := []numField{
		{"x", p.X, -coordLimit, coordLimit}, {"y", p.Y, -coordLimit, coordLimit},
		{"width", p.Width, 0, coordLimit}, {"height", p.Height, 0, coordLimit},
		{"visible_x", p.VisibleX, -coordLimit, coordLimit}, {"visible_y", p.VisibleY, -coordLimit, coordLimit},
		{"ratio_x", p.RatioX, 0, 1}, {"ratio_y", p.RatioY, 0, 1},
		{"page_width", p.PageWidth, -coordLimit, coordLimit}, {"page_height", p.PageHeight, -coordLimit, coordLimit},
		{"viewport_width", p.ViewportWidth, -coordLimit, coordLimit},
		{"viewport_height", p.ViewportHeight, -coordLimit, coordLimit},
		{"device_pixel_ratio", p.DevicePixelRatio, 0, maxDPR},
	}
	return checkFields("position", fields)
}

func checkFields(group string, fields []numField) error {
	for _, f := range fields {
		if f.value == nil {
			return invalid("%s.%s is required", group, f.name)
		}
		if !inRange(*f.value, f.lo, f.hi) {
			return invalid("%s.%s is out of range", group, f.name)
		}
	}
	return nil
}

func validateSelector(s protocol.Selector) error {
	switch {
	case !textBetween(s.XPath, 1, 2000):
		return invalid("selector xpath must be 1 to 2000 characters")
	case !textBetween(s.Tag, 1, 40):
		return invalid("selector tag must be 1 to 40 characters")
	case !textBetween(s.Name, 1, 120):
		return invalid("selector name must be 1 to 120 characters")
	case s.CSS != nil && !textBetween(*s.CSS, 1, 500):
		return invalid("selector css must be 1 to 500 characters when present")
	case s.Text != nil && !textBetween(*s.Text, 1, 80):
		return invalid("selector text must be 1 to 80 characters when present")
	case s.Component != nil && !textBetween(*s.Component, 1, 160):
		return invalid("selector component must be 1 to 160 characters when present")
	case s.Source != nil && !textBetween(*s.Source, 1, 240):
		return invalid("selector source must be 1 to 240 characters when present")
	case len(s.Path) < 1 || len(s.Path) > maxPathParts:
		return invalid("selector path must have 1 to %d parts", maxPathParts)
	}
	for _, part := range s.Path {
		if !textBetween(part, 1, 80) {
			return invalid("selector path parts must be 1 to 80 characters")
		}
	}
	return validatePosition(s.Position)
}

func validateViewport(v protocol.Viewport) error {
	return checkFields("viewport", []numField{
		{"width", v.Width, 1, coordLimit}, {"height", v.Height, 1, coordLimit},
		{"device_pixel_ratio", v.DevicePixelRatio, 0.1, maxDPR},
		{"scroll_x", v.ScrollX, -scrollLimit, scrollLimit}, {"scroll_y", v.ScrollY, -scrollLimit, scrollLimit},
	})
}

func validateExtraItems(items []protocol.ExtraItem) error {
	if len(items) > MaxExtraItems {
		return invalid("at most %d extra items are allowed", MaxExtraItems)
	}
	for i, item := range items {
		if item.Role != "" && item.Role != protocol.RoleTarget && item.Role != protocol.RoleReference {
			return invalid("extra item %d role must be target or reference", i+1)
		}
		if item.URL != "" && jsLen(item.URL) > MaxURL {
			return invalid("extra item %d url exceeds %d characters", i+1, MaxURL)
		}
		if jsLen(item.Note) > MaxNote {
			return invalid("extra item %d note exceeds %d characters", i+1, MaxNote)
		}
		if err := validateSelector(item.Selector); err != nil {
			return err
		}
	}
	return nil
}

func normalizeErrors(lines []string) ([]string, error) {
	if len(lines) > MaxErrorLines {
		return nil, invalid("at most %d error lines are allowed", MaxErrorLines)
	}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if !textBetween(line, 1, MaxErrorLineLen) {
			return nil, invalid("error lines must be 1 to %d characters", MaxErrorLineLen)
		}
		out = append(out, strings.TrimSpace(line))
	}
	return out, nil
}

// Meta checks the request metadata and returns it with the page URL made canonical.
func Meta(m protocol.RequestMeta) (protocol.RequestMeta, error) {
	page, err := CanonicalPage(m.URL)
	if err != nil {
		return m, err
	}
	m.URL = page
	switch {
	case !textBetween(m.Title, 1, MaxTitle):
		return m, invalid("title must be 1 to %d characters", MaxTitle)
	case m.TargetAgent != nil && !textBetween(*m.TargetAgent, 1, MaxAgentLen):
		return m, invalid("target_agent must be 1 to %d characters", MaxAgentLen)
	case strings.TrimSpace(m.Note) == "" || jsLen(m.Note) > MaxNote:
		return m, invalid("note must be 1 to %d characters", MaxNote)
	}
	if err := validateViewport(m.Viewport); err != nil {
		return m, err
	}
	if err := validateExtraItems(m.ExtraItems); err != nil {
		return m, err
	}
	if m.Errors, err = normalizeErrors(m.Errors); err != nil {
		return m, err
	}
	return m, validateSelector(m.Selector)
}
