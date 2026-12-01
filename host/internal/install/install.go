// Package install registers the host with the native messaging of Chromium browsers.
package install

import (
	"encoding/json"
	"fmt"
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
