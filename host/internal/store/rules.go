package store

import (
	"slices"

	"github.com/acikyer/firca/host/internal/protocol"
)

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Rules lists the site rules, newest first.
func (s *Store) Rules() ([]protocol.SiteRule, error) {
	var out []protocol.SiteRule
	err := s.transact(func(d *data) (bool, error) {
		out = sortedRules(d.Rules)
		return false, nil
	})
	return out, err
}

func sortedRules(rules []protocol.SiteRule) []protocol.SiteRule {
	out := slices.Clone(rules)
	slices.SortStableFunc(out, func(a, b protocol.SiteRule) int {
		switch {
		case a.CreatedAt > b.CreatedAt:
			return -1
		case a.CreatedAt < b.CreatedAt:
			return 1
		}
		return 0
	})
	return out
}

// SaveRule inserts a rule, or replaces the targets of the rule with the same pattern.
func (s *Store) SaveRule(in protocol.RuleInput) (protocol.SiteRule, error) {
	var saved protocol.SiteRule
	err := s.transact(func(d *data) (bool, error) {
		saved = protocol.SiteRule{
			Pattern: in.Pattern, Agent: optional(in.Agent), Space: optional(in.Space),
			Folder: optional(in.Folder), CreatedAt: s.nowMillis(),
		}
		for i := range d.Rules {
			if d.Rules[i].Pattern == in.Pattern {
				saved.ID = d.Rules[i].ID
				d.Rules[i] = saved
				return true, nil
			}
		}
		id, err := newUUID()
		if err != nil {
			return false, err
		}
		saved.ID = id
		d.Rules = append(d.Rules, saved)
		return true, nil
	})
	return saved, err
}

// DeleteRule removes a rule by id.
func (s *Store) DeleteRule(id string) error {
	return s.transact(func(d *data) (bool, error) {
		for i := range d.Rules {
			if d.Rules[i].ID == id {
				d.Rules = slices.Delete(d.Rules, i, i+1)
				return true, nil
			}
		}
		return false, ErrNotFound
	})
}
