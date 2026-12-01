// Package install registers the host with Chrome's native messaging.
package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// HostName is the native messaging host name used by the extension.
const HostName = "dev.acikyer.firca"

// ExtensionID is the ID derived from the public key pinned in the extension manifest.
const ExtensionID = "genmnocofofjaajajafnfjnbcmpjjpkc"

var extensionIDPattern = regexp.MustCompile(`^[a-p]{32}$`)

// Manifest is the native messaging host manifest.
type Manifest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Path           string   `json:"path"`
	Type           string   `json:"type"`
	AllowedOrigins []string `json:"allowed_origins"`
}

// Location says where the manifest lives on a platform.
type Location struct {
	ManifestPath string
	// RegistryKey is set on Windows, where Chrome finds the manifest through the registry.
	RegistryKey string
}

// BuildManifest renders the manifest JSON for an absolute host path.
func BuildManifest(hostPath, extensionID string) ([]byte, error) {
	if !filepath.IsAbs(hostPath) {
		return nil, fmt.Errorf("host path %q is not absolute", hostPath)
	}
	if !extensionIDPattern.MatchString(extensionID) {
		return nil, fmt.Errorf("extension ID %q must be 32 characters from a to p", extensionID)
	}
	data, err := json.MarshalIndent(Manifest{
		Name:           HostName,
		Description:    "Firca native messaging host",
		Path:           hostPath,
		Type:           "stdio",
		AllowedOrigins: []string{"chrome-extension://" + extensionID + "/"},
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	return append(data, '\n'), nil
}

// LocationFor resolves the manifest location; configDir is os.UserConfigDir().
func LocationFor(goos, home, configDir string) (Location, error) {
	file := HostName + ".json"
	switch goos {
	case "windows":
		return Location{
			ManifestPath: filepath.Join(configDir, "firca", file),
			RegistryKey:  `Software\Google\Chrome\NativeMessagingHosts\` + HostName,
		}, nil
	case "darwin":
		return Location{ManifestPath: filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "NativeMessagingHosts", file)}, nil
	case "linux":
		return Location{ManifestPath: filepath.Join(home, ".config", "google-chrome", "NativeMessagingHosts", file)}, nil
	default:
		return Location{}, fmt.Errorf("unsupported platform %q", goos)
	}
}

// Install writes the manifest and registers it where the platform requires.
func Install(loc Location, hostPath, extensionID string) error {
	if err := writeManifestFile(loc, hostPath, extensionID); err != nil {
		return err
	}
	return register(loc)
}

func writeManifestFile(loc Location, hostPath, extensionID string) error {
	data, err := BuildManifest(hostPath, extensionID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(loc.ManifestPath), 0o750); err != nil {
		return fmt.Errorf("create manifest directory: %w", err)
	}
	if err := os.WriteFile(loc.ManifestPath, data, 0o600); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}

// Uninstall removes what Install created; missing pieces are not an error.
func Uninstall(loc Location) error {
	if err := unregister(loc); err != nil {
		return err
	}
	if err := os.Remove(loc.ManifestPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove manifest: %w", err)
	}
	return nil
}
