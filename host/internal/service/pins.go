package service

import (
	"context"
	"errors"

	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
	"github.com/acikyer/firca/host/internal/validate"
)

func (s *Service) createRequest(ctx context.Context, req protocol.Request) (protocol.Response, error) {
	var payload protocol.CreateRequestPayload
	if err := decode(req, &payload); err != nil {
		return protocol.Response{}, err
	}
	meta, files, err := validate.Request(payload)
	if err != nil {
		return protocol.Response{}, err
	}
	rec, err := s.store.Create(meta, files)
	if err != nil {
		return protocol.Response{}, err
	}
	body, err := s.deliver(ctx, rec)
	if err != nil {
		return protocol.Response{}, errors.Join(herdrFailure(err), s.store.Discard(rec.ID))
	}
	return protocol.Response{Type: protocol.TypeRequestCreated, ID: req.ID, Payload: body}, nil
}

func pageOf(req protocol.Request) (string, error) {
	var q protocol.PageQuery
	if err := decode(req, &q); err != nil {
		return "", err
	}
	return validate.CanonicalPage(q.URL)
}

func toPin(r store.Record) protocol.Pin {
	return protocol.Pin{
		ID: r.ID, Status: r.Status, Activity: r.Activity, Agent: r.Agent, AgentApp: r.AgentApp, Answer: r.Answer,
		Selector: r.Meta.Selector, ExtraItems: r.Meta.ExtraItems, Note: r.Meta.Note, CreatedAt: r.CreatedAt,
	}
}

func (s *Service) listPins(ctx context.Context, req protocol.Request) (protocol.Response, error) {
	var q protocol.ListPinsQuery
	if err := decode(req, &q); err != nil {
		return protocol.Response{}, err
	}
	page, err := validate.CanonicalPage(q.URL)
	if err != nil {
		return protocol.Response{}, err
	}
	after, err := parseCursor(q.Cursor)
	if err != nil {
		return protocol.Response{}, err
	}
	activity, err := s.syncStarted(ctx, page)
	if err != nil {
		return protocol.Response{}, err
	}
	records, err := s.store.Pins(page)
	if err != nil {
		return protocol.Response{}, err
	}
	applyActivity(records, activity)
	s.fillAgentApps(ctx, records)
	body := protocol.PinsPayload{Counts: countStates(records)}
	body.Pins, body.NextCursor, err = pageOfPins(req.ID, body, records, after, pageBudget)
	if err != nil {
		return protocol.Response{}, err
	}
	return protocol.Response{Type: protocol.TypePins, ID: req.ID, Payload: body}, nil
}

func countStates(records []store.Record) protocol.Counts {
	var c protocol.Counts
	for _, r := range records {
		switch r.Status {
		case protocol.StatusStarted:
			c.Started++
		case protocol.StatusDone:
			c.Done++
		default:
			c.Pending++
		}
	}
	return c
}

func (s *Service) removePin(_ context.Context, req protocol.Request) (protocol.Response, error) {
	var p protocol.IDPayload
	if err := decode(req, &p); err != nil {
		return protocol.Response{}, err
	}
	if err := s.store.Remove(p.ID); err != nil {
		return protocol.Response{}, err
	}
	body := protocol.PinRemovedPayload{ID: p.ID, Removed: true}
	return protocol.Response{Type: protocol.TypePinRemoved, ID: req.ID, Payload: body}, nil
}

func (s *Service) clearDone(_ context.Context, req protocol.Request) (protocol.Response, error) {
	page, err := pageOf(req)
	if err != nil {
		return protocol.Response{}, err
	}
	n, err := s.store.ClearDone(page)
	if err != nil {
		return protocol.Response{}, err
	}
	return protocol.Response{Type: protocol.TypeDoneCleared, ID: req.ID, Payload: protocol.DoneClearedPayload{Cleared: n}}, nil
}
