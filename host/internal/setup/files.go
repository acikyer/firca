package setup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/acikyer/firca/host/internal/install"
)

// writeHost replaces the installed host; a locked file (running host on Windows) is renamed aside first.
func writeHost(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create install directory: %w", err)
	}
	if err := removeStale(path); err != nil {
		return err
	}
	tmp := path + newSuffix
	if err := os.WriteFile(tmp, data, 0o700); err != nil { //nolint:gosec // the host must be executable by its owner
		return fmt.Errorf("write host: %w", err)
	}
	if err := os.Rename(tmp, path); err == nil {
		return nil
	}
	aside := path + staleSuffix
	if err := os.Rename(path, aside); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(fmt.Errorf("move the running host aside: %w", err), os.Remove(tmp))
	}
	if err := os.Rename(tmp, path); err != nil {
		return errors.Join(fmt.Errorf("install host: %w", err), os.Remove(tmp))
	}
	return nil
}

// removeStale drops a host left aside by an earlier update.
func removeStale(path string) error {
	if err := os.Remove(path + staleSuffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the previous host copy (is Firca running? close the browser and retry): %w", err)
	}
	return nil
}

// writeExtension replaces the extension folder with the embedded files.
func writeExtension(dir string, src fs.FS) error {
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("clear extension directory: %w", err)
	}
	return fs.WalkDir(src, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(name))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		data, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600)
	})
}

// errLocked says a file could not be removed because a running host still holds it.
var errLocked = errors.New("the local program is still running")

// removeOwned deletes only what firca-setup writes into dir, then the folder itself when nothing else is in it.
func removeOwned(goos, dir string) error {
	host := filepath.Join(dir, HostFileName(goos))
	for _, path := range []string{host + newSuffix, filepath.Join(dir, install.HostName+".json")} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", path, err)
		}
	}
	if err := os.RemoveAll(filepath.Join(dir, extensionDir)); err != nil {
		return fmt.Errorf("remove extension folder: %w", err)
	}
	if err := removeHost(host); err != nil {
		return err
	}
	return removeIfEmpty(dir)
}

// removeHost moves a possibly running host aside and deletes it; a copy that stays locked is left for the next run.
func removeHost(host string) error {
	aside := host + staleSuffix
	if err := os.Remove(aside); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %w", errLocked, err)
	}
	if err := os.Rename(host, aside); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("%w: %w", errLocked, err)
	}
	if err := os.Remove(aside); err != nil {
		return fmt.Errorf("%w: %w", errLocked, err)
	}
	return nil
}

func removeIfEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", dir, err)
	}
	if len(entries) > 0 {
		return nil
	}
	if err := os.Remove(dir); err != nil {
		return fmt.Errorf("remove %s: %w", dir, err)
	}
	return nil
}
