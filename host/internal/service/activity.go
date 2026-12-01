package service

import (
	"context"

	"github.com/acikyer/firca/host/internal/herdr"
	"github.com/acikyer/firca/host/internal/prompt"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
)

// startedByAgent groups creation-ordered started requests per agent; the first entry of a group is the one the agent works on.
func startedByAgent(started []store.Record) map[string][]store.Record {
	groups := map[string][]store.Record{}
	for _, r := range started {
		groups[*r.Agent] = append(groups[*r.Agent], r)
	}
	return groups
}

// isQueueHead reports whether id is the oldest started request of its agent.
func (s *Service) isQueueHead(rec store.Record) (bool, error) {
	started, err := s.store.StartedRequests()
	if err != nil {
		return false, err
	}
	group := startedByAgent(started)[*rec.Agent]
	return len(group) == 0 || group[0].ID == rec.ID, nil
}

func startedOf(records []store.Record) []store.Record {
	var started []store.Record
	for _, r := range records {
		if r.Status == protocol.StatusStarted && r.Agent != nil {
			started = append(started, r)
		}
	}
	return started
}

func activitiesOf(reqs []store.Record, term herdr.Terminal, known bool) map[string]protocol.Activity {
	out := map[string]protocol.Activity{}
	for i, r := range reqs {
		out[r.ID] = activityOf(i == 0, term, known, r)
	}
	return out
}

func activityOf(isHead bool, term herdr.Terminal, known bool, r store.Record) protocol.Activity {
	if !isHead {
		return protocol.ActivityQueued
	}
	if !known {
		return protocol.ActivityWorking
	}
	if term.Status != nil && *term.Status == "blocked" {
		return protocol.ActivityBlocked
	}
	if term.Turn != nil && r.TargetTurn != nil && *term.Turn < *r.TargetTurn {
		return protocol.ActivityQueued
	}
	return protocol.ActivityWorking
}

// syncStarted settles the started requests of every agent that has one on the page and returns their live activity.
func (s *Service) syncStarted(ctx context.Context, page string) (map[string]protocol.Activity, error) {
	records, err := s.store.Pins(page)
	if err != nil {
		return nil, err
	}
	onPage := startedOf(records)
	if len(onPage) == 0 {
		return nil, nil
	}
	all, err := s.store.StartedRequests()
	if err != nil {
		return nil, err
	}
	groups := startedByAgent(all)
	terminals := s.agents.Terminals(ctx)
	activity := map[string]protocol.Activity{}
	done := map[string]bool{}
	for _, r := range onPage {
		if done[*r.Agent] {
			continue
		}
		done[*r.Agent] = true
		part, err := s.syncAgent(ctx, groups[*r.Agent], terminals)
		if err != nil {
			return nil, err
		}
		for id, act := range part {
			activity[id] = act
		}
	}
	return activity, nil
}

// agentView is one agent's terminal state and, when needed, its labeled history read once per poll.
type agentView struct {
	term       herdr.Terminal
	known      bool
	transcript herdr.Transcript
	readable   bool
	read       bool
}

func (v *agentView) history(ctx context.Context, s *Service, agent string) (herdr.Transcript, bool) {
	if !v.read {
		v.transcript, v.readable = s.agents.Transcript(ctx, agent)
		v.read = true
	}
	return v.transcript, v.readable
}

// turnPassed reports a request whose turn the terminal has certainly left: Herdr only advances the turn once the agent finished its queue.
func turnPassed(term herdr.Terminal, r store.Record) bool {
	return r.TargetTurn != nil && term.Turn != nil && *r.TargetTurn < *term.Turn
}

// syncAgent closes the requests of one agent that are over: all of them when its turn ended, those of passed turns while it works, then the head when its labeled sentence is already visible.
func (s *Service) syncAgent(ctx context.Context, reqs []store.Record, terminals *herdr.Terminals) (map[string]protocol.Activity, error) {
	view := &agentView{}
	if terminals != nil {
		view.term, view.known = terminals.Get(*reqs[0].Agent)
	}
	if view.known && herdr.Finished(view.term, reqs[0].TargetTurn) {
		return nil, s.finishGroup(ctx, reqs, view, true)
	}
	remaining := reqs
	if view.known {
		var over []store.Record
		over, remaining = splitPassed(reqs, view.term)
		if err := s.finishGroup(ctx, over, view, false); err != nil {
			return nil, err
		}
	}
	if view.known && len(remaining) > 0 {
		closed, err := s.finishLabeledHead(ctx, remaining[0], view)
		if err != nil {
			return nil, err
		}
		if closed {
			remaining = remaining[1:]
		}
	}
	return activitiesOf(remaining, view.term, view.known), nil
}

func splitPassed(reqs []store.Record, term herdr.Terminal) (over, remaining []store.Record) {
	for _, r := range reqs {
		if turnPassed(term, r) {
			over = append(over, r)
		} else {
			remaining = append(remaining, r)
		}
	}
	return over, remaining
}

// finishGroup closes requests in creation order with their own labeled sentence; only the newest may fall back to the terminal tail, and only when the agent is idle: a working agent's screen belongs to its next job.
func (s *Service) finishGroup(ctx context.Context, reqs []store.Record, view *agentView, agentDone bool) error {
	if len(reqs) == 0 {
		return nil
	}
	agent := *reqs[0].Agent
	t, readable := view.history(ctx, s, agent)
	for i, r := range reqs {
		answer := ""
		if sentence, ok := t.Labeled(prompt.SummaryLabel(r.ID)); readable && ok {
			answer = sentence
		} else if agentDone && i == len(reqs)-1 {
			answer = s.agents.Tail(ctx, agent)
		}
		if answer == "" {
			answer = agent + " tamamladı"
		}
		if err := s.store.Finish(r.ID, answer); err != nil {
			return err
		}
	}
	return nil
}

// finishLabeledHead closes the head request when its sentence already shows in the terminal while the agent is still working (on a later request, or still writing its reply).
func (s *Service) finishLabeledHead(ctx context.Context, head store.Record, view *agentView) (bool, error) {
	t, readable := view.history(ctx, s, *head.Agent)
	if !readable {
		return false, nil
	}
	sentence, ok := t.Labeled(prompt.SummaryLabel(head.ID))
	if !ok {
		return false, nil
	}
	return true, s.store.Finish(head.ID, sentence)
}

func applyActivity(records []store.Record, activity map[string]protocol.Activity) {
	for i := range records {
		if records[i].Status == protocol.StatusStarted {
			records[i].Activity = activity[records[i].ID]
		}
	}
}
