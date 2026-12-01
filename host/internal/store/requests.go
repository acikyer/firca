package store

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/validate"
)

// Create stores a validated request as pending and writes its files.
func (s *Store) Create(meta protocol.RequestMeta, files validate.Files) (Record, error) {
	id, err := newUUID()
	if err != nil {
		return Record{}, err
	}
	pending := []pendingFile{{KindScreenshot, files.Screenshot}, {KindCrop, files.Crop}}
	for _, a := range files.Attachments {
		pending = append(pending, pendingFile{KindAttachment, a})
	}
	stored, err := s.writeFiles(id, pending)
	if err != nil {
		return Record{}, err
	}
	var rec Record
	err = s.transact(func(d *data) (bool, error) {
		now := s.nowMillis()
		rec = Record{
			ID: id, Status: protocol.StatusPending, Meta: meta, Files: stored,
			CreatedAt: now, LastActivity: now,
		}
		d.Requests = append(d.Requests, rec)
		return true, nil
	})
	if err != nil {
		return Record{}, errors.Join(err, s.removeRequestFiles([]string{id}))
	}
	return rec, nil
}

// Pins returns the unarchived requests of a canonical page ordered by creation time, then id.
func (s *Store) Pins(page string) ([]Record, error) {
	var out []Record
	err := s.transact(func(d *data) (bool, error) {
		for _, r := range d.Requests {
			if !r.Archived && r.Meta.URL == page {
				out = append(out, r)
			}
		}
		slices.SortStableFunc(out, comparePins)
		return false, nil
	})
	return out, err
}

// StartedRequests returns the started requests of every page that have an agent, removed ones included because the agent still works on them, ordered by creation time then id.
func (s *Store) StartedRequests() ([]Record, error) {
	var out []Record
	err := s.transact(func(d *data) (bool, error) {
		for _, r := range d.Requests {
			if r.Status == protocol.StatusStarted && r.Agent != nil {
				out = append(out, r)
			}
		}
		slices.SortStableFunc(out, comparePins)
		return false, nil
	})
	return out, err
}

func comparePins(a, b Record) int {
	return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), strings.Compare(a.ID, b.ID))
}

// Remove archives one request and deletes its files.
func (s *Store) Remove(id string) error {
	err := s.transact(func(d *data) (bool, error) {
		for i := range d.Requests {
			if d.Requests[i].ID == id {
				s.archive(&d.Requests[i])
				return true, nil
			}
		}
		return false, ErrNotFound
	})
	if err != nil {
		return err
	}
	s.logRemoval([]string{id})
	return nil
}

// logRemoval deletes the files of archived requests; a failure is logged and left to the next sweep.
func (s *Store) logRemoval(ids []string) {
	if err := s.removeRequestFiles(ids); err != nil {
		s.logger.Printf("attachment cleanup failed: %v", err)
	}
}

// ClearDone archives the finished requests of a page and returns how many there were.
func (s *Store) ClearDone(page string) (int, error) {
	var ids []string
	err := s.transact(func(d *data) (bool, error) {
		for i := range d.Requests {
			r := &d.Requests[i]
			if !r.Archived && r.Meta.URL == page && r.Status == protocol.StatusDone {
				s.archive(r)
				ids = append(ids, r.ID)
			}
		}
		return len(ids) > 0, nil
	})
	if err != nil {
		return 0, err
	}
	s.logRemoval(ids)
	return len(ids), nil
}

func (s *Store) archive(r *Record) {
	r.Archived = true
	r.Files = nil
	r.LastActivity = s.nowMillis()
}
