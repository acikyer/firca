package store

import (
	"slices"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
)

// remoteGiveUp is when files on a machine that never came back are forgotten.
const remoteGiveUp = 30 * 24 * time.Hour

// RemoteFile is a copy of an attachment on another machine; it outlives its request record until it is deleted there.
type RemoteFile struct {
	RequestID string `json:"request_id"`
	Machine   string `json:"machine"`
	Path      string `json:"path"`
	CreatedAt int64  `json:"created_at"`
}

// AddRemoteFile remembers a copy so that it can be deleted after the retention period.
func (s *Store) AddRemoteFile(requestID, machine, path string) error {
	return s.transact(func(d *data) (bool, error) {
		d.RemoteFiles = append(d.RemoteFiles, RemoteFile{RequestID: requestID, Machine: machine, Path: path, CreatedAt: s.nowMillis()})
		return true, nil
	})
}

// DueRemoteFiles returns the copies past retention, grouped by machine; those of running or recently active requests are left out.
func (s *Store) DueRemoteFiles() (map[string][]string, error) {
	due := map[string][]string{}
	err := s.transact(func(d *data) (bool, error) {
		cutoff := s.now().Add(-Retention).UnixMilli()
		giveUp := s.now().Add(-remoteGiveUp).UnixMilli()
		inUse := map[string]bool{}
		for _, r := range d.Requests {
			running := r.Status == protocol.StatusStarted && !r.Archived
			inUse[r.ID] = running || r.LastActivity >= cutoff
		}
		before := len(d.RemoteFiles)
		d.RemoteFiles = slices.DeleteFunc(d.RemoteFiles, func(f RemoteFile) bool {
			return !inUse[f.RequestID] && f.CreatedAt < giveUp
		})
		for _, f := range d.RemoteFiles {
			if !inUse[f.RequestID] && f.CreatedAt < cutoff {
				due[f.Machine] = append(due[f.Machine], f.Path)
			}
		}
		return len(d.RemoteFiles) != before, nil
	})
	return due, err
}

// ForgetRemoteFiles drops copies that no longer exist on their machine.
func (s *Store) ForgetRemoteFiles(machine string, paths []string) error {
	return s.transact(func(d *data) (bool, error) {
		d.RemoteFiles = slices.DeleteFunc(d.RemoteFiles, func(f RemoteFile) bool {
			return f.Machine == machine && slices.Contains(paths, f.Path)
		})
		return true, nil
	})
}
