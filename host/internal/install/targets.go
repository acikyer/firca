package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/acikyer/firca/host/internal/browsers"
)

// Target is one browser registration: a manifest file and, on Windows, the registry key pointing at it.
type Target struct {
	Browser      browsers.Browser
	ManifestPath string
	RegistryKey  string
}

// Registry writes the default value of an HKCU key; tests replace it, real writes happen on Windows only.
type Registry interface {
	SetDefault(key, value string) error
	Delete(key string) error
}

// PlanTargets resolves where each browser looks for the manifest; winManifestDir holds the single Windows manifest.
func PlanTargets(goos string, dirs browsers.Dirs, winManifestDir string, list []browsers.Browser) ([]Target, error) {
	if goos != "windows" && goos != "darwin" && goos != "linux" {
		return nil, fmt.Errorf("unsupported platform %q", goos)
	}
	file := HostName + ".json"
	var targets []Target
	for _, b := range list {
		if !b.Supports(goos) {
			continue
		}
		if goos == "windows" {
			targets = append(targets, Target{Browser: b, ManifestPath: filepath.Join(winManifestDir, file), RegistryKey: b.WinRegistry + `\` + HostName})
			continue
		}
		targets = append(targets, Target{Browser: b, ManifestPath: filepath.Join(b.UserDataDir(goos, dirs), "NativeMessagingHosts", file)})
	}
	return targets, nil
}

// Apply writes every manifest and registry key; a failing browser does not stop the others.
func Apply(targets []Target, hostPath, extensionID string, reg Registry) error {
	data, err := BuildManifest(hostPath, extensionID)
	if err != nil {
		return err
	}
	var errs []error
	written := map[string]bool{}
	for _, t := range targets {
		if !written[t.ManifestPath] {
			written[t.ManifestPath] = true
			if err := writeManifest(t.ManifestPath, data); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", t.Browser.Name, err))
				continue
			}
		}
		if t.RegistryKey == "" {
			continue
		}
		if err := reg.SetDefault(t.RegistryKey, t.ManifestPath); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", t.Browser.Name, err))
		}
	}
	return errors.Join(errs...)
}

func writeManifest(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create manifest directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}

// Remove deletes what Apply created; missing pieces are not an error.
func Remove(targets []Target, reg Registry) error {
	var errs []error
	for _, t := range targets {
		if t.RegistryKey != "" {
			if err := reg.Delete(t.RegistryKey); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", t.Browser.Name, err))
			}
		}
		if err := os.Remove(t.ManifestPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("%s: remove manifest: %w", t.Browser.Name, err))
		}
	}
	return errors.Join(errs...)
}
