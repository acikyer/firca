package herdr

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/acikyer/firca/host/internal/jstext"
	"github.com/acikyer/firca/host/internal/protocol"
)

const autoTarget = "otomatik"

// SelectOptions describes what the user asked for.
type SelectOptions struct {
	Target string
	URL    string
	Rules  []protocol.SiteRule
	Agents []protocol.Agent
}

// PatternMatches matches text against a pattern whose only wildcard is "*".
func PatternMatches(pattern, text string) bool {
	if pattern == "" || jstext.Len(pattern) > 500 {
		return false
	}
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == text
	}
	pos := 0
	for i, part := range parts {
		switch {
		case i == 0:
			if !strings.HasPrefix(text, part) {
				return false
			}
			pos = len(part)
		case i == len(parts)-1:
			return part == "" || (strings.HasSuffix(text, part) && pos <= len(text)-len(part))
		case part == "":
		default:
			found := strings.Index(text[pos:], part)
			if found < 0 {
				return false
			}
			pos += found + len(part)
		}
	}
	return true
}

var trailingSeparators = regexp.MustCompile(`[\\/]+$`)

func normalizePath(raw string) string {
	cleaned := filepath.Clean(jstext.Trim(raw))
	return jstext.Lower(trailingSeparators.ReplaceAllString(cleaned, ""))
}

// preferred picks focused, then idle or done, then not blocked, then the first agent.
func preferred(agents []protocol.Agent) *protocol.Agent {
	for _, ok := range []func(protocol.Agent) bool{
		func(a protocol.Agent) bool { return a.Focused },
		func(a protocol.Agent) bool { return a.Status == "idle" || a.Status == "done" },
		func(a protocol.Agent) bool { return a.Status != "blocked" },
		func(protocol.Agent) bool { return true },
	} {
		for i := range agents {
			if ok(agents[i]) {
				return &agents[i]
			}
		}
	}
	return nil
}

func filter(agents []protocol.Agent, keep func(protocol.Agent) bool) []protocol.Agent {
	var out []protocol.Agent
	for _, a := range agents {
		if keep(a) {
			out = append(out, a)
		}
	}
	return out
}

func matchesName(a protocol.Agent, wanted string) bool {
	return a.Address == wanted || (a.Name != nil && *a.Name == wanted)
}

func underFolder(folder, root string) bool {
	k := normalizePath(folder)
	return k == root || strings.HasPrefix(k, root+string(filepath.Separator)) || strings.HasPrefix(k, root+"/")
}

func pickByRule(rule protocol.SiteRule, local []protocol.Agent) *protocol.Agent {
	if rule.Agent != nil && *rule.Agent != "" {
		for i := range local {
			if matchesName(local[i], *rule.Agent) {
				return &local[i]
			}
		}
	}
	if rule.Space != nil && *rule.Space != "" {
		wanted := jstext.Lower(*rule.Space)
		hit := preferred(filter(local, func(a protocol.Agent) bool {
			return jstext.Lower(a.Space) == wanted || jstext.Lower(a.SpaceName) == wanted
		}))
		if hit != nil {
			return hit
		}
	}
	if rule.Folder != nil && *rule.Folder != "" {
		root := normalizePath(*rule.Folder)
		return preferred(filter(local, func(a protocol.Agent) bool { return underFolder(a.Folder, root) }))
	}
	return nil
}

func selectExplicit(explicit string, agents []protocol.Agent) (protocol.Agent, error) {
	for _, a := range agents {
		if !matchesName(a, explicit) {
			continue
		}
		if !a.Local {
			return protocol.Agent{}, fail(protocol.CodeRemoteAgent, "remote agents are not supported")
		}
		return a, nil
	}
	return protocol.Agent{}, fail(protocol.CodeAgentNotFound, "the selected agent is no longer running")
}

// Select chooses the agent that receives a request.
func Select(opts SelectOptions) (protocol.Agent, error) {
	if explicit := jstext.Trim(opts.Target); explicit != "" && explicit != autoTarget {
		return selectExplicit(explicit, opts.Agents)
	}
	local := filter(opts.Agents, func(a protocol.Agent) bool { return a.Local })
	if len(local) == 0 {
		return protocol.Agent{}, errNoAgent
	}
	for _, rule := range opts.Rules {
		if !PatternMatches(rule.Pattern, opts.URL) {
			continue
		}
		if hit := pickByRule(rule, local); hit != nil {
			return *hit, nil
		}
	}
	if hit := preferred(local); hit != nil {
		return *hit, nil
	}
	return protocol.Agent{}, errNoAgent
}
