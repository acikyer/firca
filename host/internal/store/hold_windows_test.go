package store

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// holdAttachments keeps a stored file open, which makes Windows refuse to delete its directory.
func holdAttachments(t *testing.T, dir, id string) func() {
	t.Helper()
	var path string
	err := filepath.WalkDir(filepath.Join(dir, "files", id), func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && path == "" {
			path = p
		}
		return err
	})
	if err != nil || path == "" {
		t.Fatalf("no file to hold: %v", err)
	}
	f, err := os.Open(path) //nolint:gosec // path comes from a walk of a test temp dir
	if err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}
}
