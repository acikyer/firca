package store

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
)

// Sweep removes requests idle past the retention period, keeping any whose files could not be deleted.
func (s *Store) Sweep() (int, error) {
	cutoff := s.now().Add(-Retention).UnixMilli()
	removed := 0
	var failures error
	err := s.transact(func(d *data) (bool, error) {
		kept := d.Requests[:0]
		for _, r := range d.Requests {
			if !expired(r, cutoff) {
				kept = append(kept, r)
				continue
			}
			if err := s.removeRequestFiles([]string{r.ID}); err != nil {
				failures = errors.Join(failures, err)
				kept = append(kept, r)
				continue
			}
			removed++
		}
		d.Requests = kept
		failures = errors.Join(failures, s.removeOrphans(kept, cutoff))
		return removed > 0, nil
	})
	return removed, errors.Join(err, failures)
}

func expired(r Record, cutoff int64) bool {
	running := r.Status == protocol.StatusStarted && !r.Archived
	return !running && r.LastActivity < cutoff
}

// removeOrphans deletes file directories without a record; recent ones may belong to a request still being created.
func (s *Store) removeOrphans(known []Record, cutoff int64) error {
	entries, err := os.ReadDir(s.filesDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list attachment directories: %w", err)
	}
	owned := make(map[string]bool, len(known))
	for _, r := range known {
		owned[r.ID] = true
	}
	var errs []error
	for _, e := range entries {
		if owned[e.Name()] {
			continue
		}
		if err := s.removeStale(e, cutoff); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Store) removeStale(e os.DirEntry, cutoff int64) error {
	info, err := e.Info()
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat attachment directory %s: %w", e.Name(), err)
	}
	if info.ModTime().UnixMilli() >= cutoff {
		return nil
	}
	if err := os.RemoveAll(filepath.Join(s.filesDir(), e.Name())); err != nil {
		return fmt.Errorf("remove orphan attachments %s: %w", e.Name(), err)
	}
	return nil
}

// RunSweeper sweeps every interval until ctx ends; failures go to logger.
func (s *Store) RunSweeper(ctx context.Context, interval time.Duration, logger *log.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := s.Sweep(); err != nil {
				logger.Printf("sweep failed: %v", err)
			}
		}
	}
}
