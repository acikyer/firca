package store

import "github.com/acikyer/firca/host/internal/protocol"

// Delivery is what a successful send records on a request.
type Delivery struct {
	Agent    string
	AgentApp *string
	Turn     *int
}

func (s *Store) update(id string, apply func(r *Record)) (Record, error) {
	return s.updateWhere(id, false, apply)
}

// updateWhere applies a change to a request; archived ones only when includeArchived is set.
func (s *Store) updateWhere(id string, includeArchived bool, apply func(r *Record)) (Record, error) {
	var out Record
	err := s.transact(func(d *data) (bool, error) {
		for i := range d.Requests {
			r := &d.Requests[i]
			if r.ID == id && (includeArchived || !r.Archived) {
				apply(r)
				r.LastActivity = s.nowMillis()
				out = *r
				return true, nil
			}
		}
		return false, ErrNotFound
	})
	return out, err
}

// Get returns an unarchived request.
func (s *Store) Get(id string) (Record, error) {
	var out Record
	err := s.transact(func(d *data) (bool, error) {
		for _, r := range d.Requests {
			if r.ID == id && !r.Archived {
				out = r
				return false, nil
			}
		}
		return false, ErrNotFound
	})
	return out, err
}

// MarkStarted records the agent that took the request.
func (s *Store) MarkStarted(id string, d Delivery) (Record, error) {
	return s.update(id, func(r *Record) {
		r.Status = protocol.StatusStarted
		r.Agent, r.AgentApp, r.TargetTurn = &d.Agent, d.AgentApp, d.Turn
	})
}

// MarkUndelivered keeps a request whose prompt only exists on the clipboard.
func (s *Store) MarkUndelivered(id string) (Record, error) {
	return s.update(id, func(r *Record) { r.Status = protocol.StatusUndelivered })
}

// Discard drops a request and its files as if it had never been created.
func (s *Store) Discard(id string) error {
	err := s.transact(func(d *data) (bool, error) {
		for i := range d.Requests {
			if d.Requests[i].ID == id {
				d.Requests = append(d.Requests[:i], d.Requests[i+1:]...)
				return true, nil
			}
		}
		return false, ErrNotFound
	})
	if err != nil {
		return err
	}
	return s.removeRequestFiles([]string{id})
}

// Finish marks a started request done, keeps an existing answer and deletes its files; a request the user removed meanwhile stays archived.
func (s *Store) Finish(id, answer string) error {
	finished := false
	_, err := s.updateWhere(id, true, func(r *Record) {
		if r.Status != protocol.StatusStarted {
			return
		}
		finished = true
		r.Status = protocol.StatusDone
		if r.Answer == nil {
			r.Answer = &answer
		}
		r.Files = nil
	})
	if err != nil || !finished {
		return err
	}
	return s.removeRequestFiles([]string{id})
}

// ForcedFinish is Finish with the stop semantics: the new answer wins over an older one.
func (s *Store) ForcedFinish(id, answer string) error {
	finished := false
	_, err := s.update(id, func(r *Record) {
		if r.Status != protocol.StatusStarted {
			return
		}
		finished = true
		r.Status = protocol.StatusDone
		r.Answer = &answer
		r.Files = nil
	})
	if err != nil || !finished {
		return err
	}
	return s.removeRequestFiles([]string{id})
}
