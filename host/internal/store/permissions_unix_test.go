//go:build unix

package store

import (
	"io/fs"
	"path/filepath"
	"testing"
)

func TestStoredDataIsPrivateToTheUser(t *testing.T) {
	f := newFixture(t)
	f.create()
	err := filepath.WalkDir(f.dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		want := fs.FileMode(fileMode)
		if e.IsDir() {
			want = dirMode
		}
		if got := info.Mode().Perm(); got != want && path != f.dir {
			t.Errorf("%s mode = %o, want %o", path, got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
