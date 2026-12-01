package service

import (
	"context"

	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/validate"
)

func (s *Service) listRules(_ context.Context, req protocol.Request) (protocol.Response, error) {
	rules, err := s.store.Rules()
	if err != nil {
		return protocol.Response{}, err
	}
	if rules == nil {
		rules = []protocol.SiteRule{}
	}
	return protocol.Response{Type: protocol.TypeRules, ID: req.ID, Payload: protocol.RulesPayload{Rules: rules}}, nil
}

func (s *Service) saveRule(_ context.Context, req protocol.Request) (protocol.Response, error) {
	var in protocol.RuleInput
	if err := decode(req, &in); err != nil {
		return protocol.Response{}, err
	}
	in, err := validate.Rule(in)
	if err != nil {
		return protocol.Response{}, err
	}
	rule, err := s.store.SaveRule(in)
	if err != nil {
		return protocol.Response{}, err
	}
	return protocol.Response{Type: protocol.TypeRuleSaved, ID: req.ID, Payload: protocol.RuleSavedPayload{Rule: rule}}, nil
}

func (s *Service) deleteRule(_ context.Context, req protocol.Request) (protocol.Response, error) {
	var p protocol.IDPayload
	if err := decode(req, &p); err != nil {
		return protocol.Response{}, err
	}
	if err := s.store.DeleteRule(p.ID); err != nil {
		return protocol.Response{}, err
	}
	body := protocol.RuleDeletedPayload{ID: p.ID, Deleted: true}
	return protocol.Response{Type: protocol.TypeRuleDeleted, ID: req.ID, Payload: body}, nil
}
