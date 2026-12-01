package service

import (
	"context"

	"github.com/acikyer/firca/host/internal/jstext"
	"github.com/acikyer/firca/host/internal/prompt"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/validate"
)

const maxAgentAddress = 120

func (s *Service) listAgents(ctx context.Context, req protocol.Request) (protocol.Response, error) {
	listing := s.agents.ListAgents(ctx)
	if !listing.Reachable {
		return protocol.Response{}, &validate.Error{Code: protocol.CodeConnection, Message: "Herdr is not reachable"}
	}
	body := protocol.AgentsPayload{Agents: listing.Agents, Focused: listing.Focused}
	return protocol.Response{Type: protocol.TypeAgents, ID: req.ID, Payload: body}, nil
}

func (s *Service) focusAgent(ctx context.Context, req protocol.Request) (protocol.Response, error) {
	var p protocol.FocusPayload
	if err := decode(req, &p); err != nil {
		return protocol.Response{}, err
	}
	address := jstext.Trim(p.Agent)
	if address == "" || jstext.Len(address) > maxAgentAddress {
		return protocol.Response{}, &validate.Error{Code: protocol.CodeInvalid, Message: "agent must be 1 to 120 characters"}
	}
	if !s.agents.Focus(ctx, address) {
		return protocol.Response{}, &validate.Error{Code: protocol.CodeConnection, Message: "Herdr could not focus the agent"}
	}
	return protocol.Response{Type: protocol.TypeAgentFocused, ID: req.ID, Payload: protocol.AgentFocusedPayload{Focused: true}}, nil
}

func (s *Service) stopRequest(ctx context.Context, req protocol.Request) (protocol.Response, error) {
	var p protocol.IDPayload
	if err := decode(req, &p); err != nil {
		return protocol.Response{}, err
	}
	rec, err := s.store.Get(p.ID)
	if err != nil {
		return protocol.Response{}, err
	}
	reply := func(stopped bool, status protocol.Status) (protocol.Response, error) {
		body := protocol.RequestStoppedPayload{ID: rec.ID, Stopped: stopped, Status: status}
		return protocol.Response{Type: protocol.TypeRequestStopped, ID: req.ID, Payload: body}, nil
	}
	if rec.Agent == nil {
		return protocol.Response{}, &validate.Error{Code: protocol.CodeAgentNotFound, Message: "no agent is recorded for this request"}
	}
	if rec.Status != protocol.StatusStarted {
		return reply(false, rec.Status)
	}
	head, err := s.isQueueHead(rec)
	if err != nil {
		return protocol.Response{}, err
	}
	if !head {
		return reply(false, rec.Status)
	}
	result, err := s.agents.Stop(ctx, *rec.Agent, prompt.SummaryLabel(rec.ID), rec.TargetTurn)
	if err != nil {
		return protocol.Response{}, herdrFailure(err)
	}
	if !result.Stopped {
		return reply(false, rec.Status)
	}
	answer := result.Summary
	if answer == "" {
		answer = *rec.Agent + " durduruldu"
	}
	if err := s.store.ForcedFinish(rec.ID, answer); err != nil {
		return protocol.Response{}, err
	}
	return reply(true, protocol.StatusDone)
}
