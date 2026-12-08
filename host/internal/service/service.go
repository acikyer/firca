// Package service routes protocol messages to the store.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/acikyer/firca/host/internal/herdr"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
	"github.com/acikyer/firca/host/internal/validate"
)

const maxEchoedBytes = 64

// Service answers extension messages.
type Service struct {
	store   *store.Store
	agents  *herdr.Client
	version string
	// deliveryTimeout is DeliveryTimeout in production; tests shorten it.
	deliveryTimeout time.Duration
	primedMu        sync.Mutex
	primedAgents    map[string]bool
}

// New builds a service over st and the Herdr client; version is reported by ping.
func New(st *store.Store, agents *herdr.Client, version string) *Service {
	return &Service{
		store:           st,
		agents:          agents,
		version:         version,
		deliveryTimeout: DeliveryTimeout,
		primedAgents:    map[string]bool{},
	}
}

type routeFunc func(s *Service, ctx context.Context, req protocol.Request) (protocol.Response, error)

var routes = map[string]routeFunc{
	protocol.TypePing:          (*Service).ping,
	protocol.TypeCreateRequest: (*Service).createRequest,
	protocol.TypeListPins:      (*Service).listPins,
	protocol.TypeRemovePin:     (*Service).removePin,
	protocol.TypeClearDone:     (*Service).clearDone,
	protocol.TypeListRules:     (*Service).listRules,
	protocol.TypeSaveRule:      (*Service).saveRule,
	protocol.TypeDeleteRule:    (*Service).deleteRule,
	protocol.TypeStopRequest:   (*Service).stopRequest,
	protocol.TypeFocusAgent:    (*Service).focusAgent,
	protocol.TypeListAgents:    (*Service).listAgents,
}

// Handle turns one raw frame into a response; it never fails the process.
func (s *Service) Handle(raw []byte) protocol.Response {
	ctx := context.Background()
	var req protocol.Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return protocol.ErrorResponse("", protocol.CodeInvalid, "invalid JSON: "+err.Error())
	}
	route, ok := routes[req.Type]
	if !ok {
		msg := fmt.Sprintf("unknown message type %q", protocol.Truncate(req.Type, maxEchoedBytes))
		return protocol.ErrorResponse(req.ID, protocol.CodeInvalid, msg)
	}
	resp, err := route(s, ctx, req)
	if err != nil {
		return failure(req.ID, err)
	}
	return resp
}

func failure(id string, err error) protocol.Response {
	var verr *validate.Error
	switch {
	case errors.As(err, &verr):
		return protocol.ErrorResponse(id, verr.Code, verr.Message)
	case errors.Is(err, store.ErrNotFound):
		return protocol.ErrorResponse(id, protocol.CodeNotFound, "record not found")
	default:
		return protocol.ErrorResponse(id, protocol.CodeServer, "storage failure: "+err.Error())
	}
}

func decode(req protocol.Request, into any) error {
	if err := json.Unmarshal(req.Payload, into); err != nil {
		return &validate.Error{Code: protocol.CodeInvalid, Message: "invalid payload: " + err.Error()}
	}
	return nil
}

func (s *Service) ping(_ context.Context, req protocol.Request) (protocol.Response, error) {
	return protocol.Response{Type: protocol.TypePong, ID: req.ID, Payload: protocol.PongPayload{Version: s.version}}, nil
}
