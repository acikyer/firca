package validate

import (
	"strings"

	"github.com/acikyer/firca/host/internal/protocol"
)

func clip(s string, limit int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > limit {
		return string(r[:limit])
	}
	return s
}

// Rule trims and clips a site rule; it needs a pattern and at least one target.
func Rule(in protocol.RuleInput) (protocol.RuleInput, error) {
	out := protocol.RuleInput{
		Pattern: strings.TrimSpace(in.Pattern),
		Agent:   clip(in.Agent, MaxAgentLen),
		Space:   clip(in.Space, MaxAgentLen),
		Folder:  clip(in.Folder, MaxRuleFolderLen),
	}
	if !textBetween(out.Pattern, 1, MaxRulePattern) {
		return out, invalid("pattern must be 1 to %d characters", MaxRulePattern)
	}
	if out.Agent == "" && out.Space == "" && out.Folder == "" {
		return out, invalid("a rule needs an agent, space or folder")
	}
	return out, nil
}
