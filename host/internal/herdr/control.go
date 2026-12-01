package herdr

import (
	"context"
	"strings"

	"github.com/acikyer/firca/host/internal/jstext"
	"github.com/acikyer/firca/host/internal/protocol"
)

const interruptTimeoutSeconds = "4"

// StopResult says whether the agent was interrupted and what it last showed.
type StopResult struct {
	Stopped bool
	Summary string
}

func stopFailure(out Output) *Error {
	if out.Code == exitNotFound || mentions(out, "not_found") {
		return fail(protocol.CodeAgentNotFound, "the selected agent is no longer running")
	}
	return errConnection
}

// Stop interrupts a working agent when it is still in the expected turn.
func (c *Client) Stop(ctx context.Context, address, summaryLabel string, expectedTurn *int) (StopResult, error) {
	address = jstext.Trim(address)
	if address == "" {
		return StopResult{}, fail(protocol.CodeAgentNotFound, "no agent is recorded for this request")
	}
	if strings.Contains(address, "/") {
		return StopResult{}, fail(protocol.CodeRemoteAgent, "remote agents are not supported")
	}
	list := c.Terminals(ctx)
	if list == nil {
		return StopResult{}, errConnection
	}
	term, ok := list.Get(address)
	if !ok || term.State != "live" {
		return StopResult{}, fail(protocol.CodeAgentNotFound, "the selected agent is no longer running")
	}
	sameTurn := expectedTurn == nil || term.Turn == nil || *term.Turn == *expectedTurn
	if term.Status == nil || *term.Status != statusWorking || !sameTurn {
		return StopResult{}, nil
	}
	out := c.Runner.HC(ctx, []string{"interrupt", "--json", "--timeout", interruptTimeoutSeconds, address})
	if out.Code != 0 {
		return StopResult{}, stopFailure(out)
	}
	if outcome, _ := strOf(parseObject(out.Stdout), "outcome"); outcome == "timeout" {
		return StopResult{}, nil
	}
	return StopResult{Stopped: true, Summary: c.Summary(ctx, address, summaryLabel)}, nil
}

// Focus brings the Herdr window and the agent terminal to the front.
func (c *Client) Focus(ctx context.Context, address string) bool {
	c.Runner.HerdrApp(ctx, nil)
	if c.Runner.HerdrApp(ctx, []string{"do", "agent.focus", "--terminal", address}).Code == 0 {
		return true
	}
	return c.Runner.HerdrApp(ctx, []string{"do", "pane.focus", "--terminal", address}).Code == 0
}
