package setup

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestWriteHostReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bin", "firca-host")
	if err := writeHost(path, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := writeHost(path, []byte("two")); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, path); got != "two" {
		t.Fatalf("host = %q", got)
	}
}

func TestWriteHostRemovesLeftoverFromEarlierUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "firca-host")
	if err := os.WriteFile(path+staleSuffix, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeHost(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + staleSuffix); err == nil {
		t.Fatal("stale copy kept")
	}
}

func TestWriteExtensionClearsOldFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "extension")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "stale.js"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeExtension(dir, fstest.MapFS{"a/b.js": {Data: []byte("y")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "stale.js")); err == nil {
		t.Fatal("stale file kept")
	}
	if got := readFile(t, filepath.Join(dir, "a", "b.js")); got != "y" {
		t.Fatalf("file = %q", got)
	}
}
