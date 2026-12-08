package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	dirMode  = 0o700
	fileMode = 0o600
	// Retention is how long a request and its files survive without activity.
	Retention = 72 * time.Hour
)

// ErrNotFound reports a missing request or rule.
var ErrNotFound = errors.New("not found")

// Store is a JSON file shared by every host process of the user.
type Store struct {
	dir    string
	now    func() time.Time
	logger *log.Logger
	mu     sync.Mutex
}

// Open prepares dir for use; nil now means the system clock and nil logger discards cleanup warnings.
func Open(dir string, now func() time.Time, logger *log.Logger) (*Store, error) {
	if now == nil {
		now = time.Now
	}
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return nil, fmt.Errorf("create store directory: %w", err)
	}
	return &Store{dir: dir, now: now, logger: logger}, nil
}

func (s *Store) dataPath() string { return filepath.Join(s.dir, "store.json") }
func (s *Store) lockPath() string { return filepath.Join(s.dir, "store.lock") }
func (s *Store) filesDir() string { return filepath.Join(s.dir, "files") }

func (s *Store) nowMillis() int64 { return s.now().UnixMilli() }

// transact runs fn on the current data under both process and file locks; a non-nil save writes the result.
func (s *Store) transact(fn func(d *data) (save bool, err error)) (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := os.OpenFile(s.lockPath(), os.O_CREATE|os.O_RDWR, fileMode)
	if err != nil {
		return fmt.Errorf("open store lock: %w", err)
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	if err := lockFile(lock); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, unlockFile(lock)) }()
	d, err := s.load()
	if err != nil {
		return err
	}
	save, err := fn(d)
	if err != nil || !save {
		return err
	}
	return s.write(d)
}

func (s *Store) load() (*data, error) {
	raw, err := os.ReadFile(s.dataPath())
	if errors.Is(err, fs.ErrNotExist) {
		return &data{Version: schemaVersion}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read store: %w", err)
	}
	var d data
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("parse store: %w", err)
	}
	if d.Version != schemaVersion {
		return nil, fmt.Errorf("store schema version %d is not supported", d.Version)
	}
	return &d, nil
}

func (s *Store) write(d *data) (err error) {
	raw, err := json.Marshal(d)
	if err != nil {
		return fmt.Errorf("encode store: %w", err)
	}
	tmp, err := os.CreateTemp(s.dir, "store-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary store file: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmp.Name()))
		}
	}()
	if _, err := tmp.Write(raw); err != nil {
		return errors.Join(fmt.Errorf("write store: %w", err), tmp.Close())
	}
	if err := tmp.Sync(); err != nil {
		return errors.Join(fmt.Errorf("sync store: %w", err), tmp.Close())
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close store: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.dataPath()); err != nil {
		return fmt.Errorf("replace store: %w", err)
	}
	return nil
}
