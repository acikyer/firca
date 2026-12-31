package herdr

import (
	"context"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
)

const (
	startCheckDelay = 350 * time.Millisecond
	// remoteStartChecks gives the status of an agent on another machine time to arrive before a second send.
	remoteStartChecks = 8
	statusWorking     = "working"
	exitBlocked       = 9
	exitNotFound      = 3
)

type sendReply struct {
	out   Output
	reply object
}

func (c *Client) sendOnce(ctx context.Context, address, text string) sendReply {
	out := c.Runner.HC(ctx, []string{"send", "--json", address, text})
	return sendReply{out: out, reply: parseObject(out.Stdout)}
}

// notStarted reports a send that succeeded but did not make the agent work.
func (r sendReply) notStarted(agentStatus string) bool {
	started, ok := r.reply["started"].(bool)
	if r.out.Code != 0 || !ok || started || agentStatus == statusWorking {
		return false
	}
	status, _ := strOf(r.reply, "status")
	return status != statusWorking
}

func (r sendReply) failure() *Error {
	switch {
	case r.out.Code == exitBlocked || mentions(r.out, "blocked"):
		return fail(protocol.CodeAgentBlocked, "the agent is waiting for confirmation in its terminal")
	case r.out.Code == exitNotFound || mentions(r.out, "not_found"):
		return fail(protocol.CodeAgentNotFound, "the selected agent is no longer running")
	default:
		return errConnection
	}
}

// startedLater checks whether the agent picked the prompt up after a delay and whether a second send makes sense.
func (c *Client) startedLater(ctx context.Context, address string, firstTurn *int) (started, retry bool) {
	checks := 1
	if MachineOf(address) != "" {
		checks = remoteStartChecks
	}
	for range checks {
		started, retry = c.checkStarted(ctx, address, firstTurn)
		if started || !retry {
			break
		}
	}
	return started, retry
}

func (c *Client) checkStarted(ctx context.Context, address string, firstTurn *int) (started, retry bool) {
	c.Sleep(ctx, startCheckDelay)
	list := c.Terminals(ctx)
	if list == nil {
		return false, false
	}
	live, ok := list.Get(address)
	if !ok || live.State != "live" {
		return false, false
	}
	working := live.Status != nil && *live.Status == statusWorking
	advanced := firstTurn != nil && live.Turn != nil && *live.Turn > *firstTurn
	if working || advanced {
		return true, false
	}
	sameTurn := firstTurn == nil || live.Turn == nil || *live.Turn == *firstTurn
	return false, sameTurn
}

// Deliver sends the prompt to the agent and returns the turn the work started in.
func (c *Client) Deliver(ctx context.Context, agent protocol.Agent, text string) (*int, error) {
	if err := Ready(agent); err != nil {
		return nil, err
	}
	reply := c.sendOnce(ctx, agent.Address, text)
	if reply.notStarted(agent.Status) {
		firstTurn := optInt(reply.reply, "turn")
		started, retry := c.startedLater(ctx, agent.Address, firstTurn)
		if started {
			return firstTurn, nil
		}
		if retry {
			reply = c.sendOnce(ctx, agent.Address, text)
		}
	}
	if reply.out.Code != 0 {
		return nil, reply.failure()
	}
	if reply.notStarted(agent.Status) {
		return nil, fail(protocol.CodeAgentNotStarted, "the message did not start the agent; check the terminal and retry")
	}
	return optInt(reply.reply, "turn"), nil
}
