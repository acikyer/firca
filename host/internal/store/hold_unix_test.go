//go:build unix

package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// holdAttachments makes a request's files undeletable by removing write access to their directory.
func holdAttachments(t *testing.T, dir, id string) func() {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	locked := filepath.Join(dir, "files", id, KindScreenshot)
	if err := os.Chmod(locked, 0o500); err != nil { // #nosec G302 -- read-only on purpose so deletion fails
		t.Fatal(err)
	}
	restore := func() {
		if err := os.Chmod(locked, dirMode); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Error(err)
		}
	}
	t.Cleanup(restore)
	return restore
}
