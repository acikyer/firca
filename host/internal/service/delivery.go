package service

import (
	"context"
	"errors"
	"time"

	"github.com/acikyer/firca/host/internal/herdr"
	"github.com/acikyer/firca/host/internal/prompt"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
	"github.com/acikyer/firca/host/internal/validate"
)

func promptInput(rec store.Record) prompt.Input {
	files := make([]prompt.File, 0, len(rec.Files))
	for _, f := range rec.Files {
		files = append(files, prompt.File{Kind: f.Kind, Name: f.Name, Mime: f.Mime, Path: f.Path})
	}
	return prompt.Input{ID: rec.ID, Meta: rec.Meta, Files: files}
}

func herdrFailure(err error) error {
	var herr *herdr.Error
	if errors.As(err, &herr) {
		return &validate.Error{Code: herr.Code, Message: herr.Message}
	}
	return err
}

// DeliveryTimeout caps one create_request delivery; the extension waits this long plus a 10 s margin (SEND_TIMEOUT_MS).
const DeliveryTimeout = 50 * time.Second

func (s *Service) undelivered(rec store.Record, text string) (protocol.RequestCreatedPayload, error) {
	if _, err := s.store.MarkUndelivered(rec.ID); err != nil {
		return protocol.RequestCreatedPayload{}, err
	}
	return protocol.RequestCreatedPayload{ID: rec.ID, Status: protocol.StatusUndelivered, Prompt: text}, nil
}

// deliver sends a stored request to an agent, or keeps it for the clipboard when Herdr is unreachable or too slow.
func (s *Service) deliver(parent context.Context, rec store.Record) (protocol.RequestCreatedPayload, error) {
	ctx, cancel := context.WithTimeout(parent, s.deliveryTimeout)
	defer cancel()
	text := prompt.Build(promptInput(rec))
	listing := s.agents.ListAgents(ctx)
	if !listing.Reachable {
		return s.undelivered(rec, text)
	}
	rules, err := s.store.Rules()
	if err != nil {
		return protocol.RequestCreatedPayload{}, err
	}
	target := ""
	if rec.Meta.TargetAgent != nil {
		target = *rec.Meta.TargetAgent
	}
	agent, err := herdr.Select(herdr.SelectOptions{Target: target, URL: rec.Meta.URL, Rules: rules, Agents: listing.Agents})
	if err != nil {
		return protocol.RequestCreatedPayload{}, err
	}
	turn, err := s.agents.Deliver(ctx, agent, text)
	if err != nil && ctx.Err() != nil {
		return s.undelivered(rec, text)
	}
	if err != nil {
		return protocol.RequestCreatedPayload{}, err
	}
	done, err := s.store.MarkStarted(rec.ID, store.Delivery{Agent: agent.Address, AgentApp: agent.App, Turn: turn})
	if err != nil {
		return protocol.RequestCreatedPayload{}, err
	}
	return protocol.RequestCreatedPayload{ID: done.ID, Status: done.Status, Agent: done.Agent, AgentApp: done.AgentApp}, nil
}

// syncStarted closes the started requests of a page whose agent finished its turn.
func (s *Service) syncStarted(ctx context.Context, page string) error {
	records, err := s.store.Pins(page)
	if err != nil {
		return err
	}
	var started []store.Record
	for _, r := range records {
		if r.Status == protocol.StatusStarted && r.Agent != nil {
			started = append(started, r)
		}
	}
	if len(started) == 0 {
		return nil
	}
	terminals := s.agents.Terminals(ctx)
	if terminals == nil {
		return nil
	}
	for _, r := range started {
		term, ok := terminals.Get(*r.Agent)
		if !ok || !herdr.Finished(term, r.TargetTurn) {
			continue
		}
		answer := s.agents.Summary(ctx, *r.Agent)
		if answer == "" {
			answer = *r.Agent + " tamamladı"
		}
		if err := s.store.Finish(r.ID, answer); err != nil {
			return err
		}
	}
	return nil
}

// fillAgentApps shows the live app of pins that never recorded one; the record itself stays untouched.
func (s *Service) fillAgentApps(ctx context.Context, records []store.Record) {
	missing := false
	for _, r := range records {
		missing = missing || (r.Agent != nil && r.AgentApp == nil)
	}
	if !missing {
		return
	}
	live := map[string]*string{}
	for _, a := range s.agents.ListAgents(ctx).Agents {
		live[a.Address] = a.App
	}
	for i := range records {
		if records[i].Agent != nil && records[i].AgentApp == nil {
			records[i].AgentApp = live[*records[i].Agent]
		}
	}
}
