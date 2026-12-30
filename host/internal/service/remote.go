package service

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/acikyer/firca/host/internal/herdr"
	"github.com/acikyer/firca/host/internal/store"
)

const (
	// UploadTimeout caps copying the files of one request to another machine.
	UploadTimeout = 60 * time.Second
	// deleteBatch keeps the remote rm command line short.
	deleteBatch = 50
)

// uploadFiles copies the files of a request to the agent's machine and returns the record with the paths valid there.
func (s *Service) uploadFiles(parent context.Context, rec store.Record, address string) (store.Record, error) {
	ctx, cancel := context.WithTimeout(parent, UploadTimeout)
	defer cancel()
	machine := herdr.MachineOf(address)
	files := slices.Clone(rec.Files)
	for i := range files {
		path, err := s.agents.Upload(ctx, address, files[i].Path)
		if err != nil {
			return rec, err
		}
		if err := s.store.AddRemoteFile(rec.ID, machine, path); err != nil {
			return rec, err
		}
		files[i].Path = path
	}
	rec.Files = files
	return rec, nil
}

// CleanRemote deletes expired copies on other machines; an unreachable machine is tried again on the next run.
func (s *Service) CleanRemote(ctx context.Context) error {
	due, err := s.store.DueRemoteFiles()
	if err != nil {
		return err
	}
	for machine, paths := range due {
		for batch := range slices.Chunk(paths, deleteBatch) {
			if !s.agents.DeleteRemote(ctx, machine, batch) {
				break
			}
			if err := s.store.ForgetRemoteFiles(machine, batch); err != nil {
				return err
			}
		}
	}
	return nil
}

// RunRemoteCleaner cleans at once and then every interval until ctx ends; failures go to logger.
func (s *Service) RunRemoteCleaner(ctx context.Context, interval time.Duration, logger *log.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := s.CleanRemote(ctx); err != nil {
			logger.Printf("remote cleanup failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
