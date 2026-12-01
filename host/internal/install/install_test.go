package install

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validID = "abcdefghijklmnopabcdefghijklmnop"

func TestBuildManifest(t *testing.T) {
	host := filepath.Join(t.TempDir(), "firca-host")
	data, err := BuildManifest(host, validID)
	if err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if m.Name != "dev.acikyer.firca" || m.Path != host || m.Type != "stdio" {
		t.Fatalf("manifest = %+v", m)
	}
	if len(m.AllowedOrigins) != 1 || m.AllowedOrigins[0] != "chrome-extension://"+validID+"/" {
		t.Fatalf("origins = %v", m.AllowedOrigins)
	}
}

func TestBuildManifestRejectsBadInput(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "h")
	for name, tc := range map[string]struct{ path, id string }{
		"relative path":  {"firca-host", validID},
		"short id":       {abs, "abc"},
		"bad characters": {abs, strings.Repeat("z", 32)},
		"empty id":       {abs, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := BuildManifest(tc.path, tc.id); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestExtensionIDMatchesManifestKey(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "extension", "src", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	der, err := base64.StdEncoding.DecodeString(manifest.Key)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(der)
	id := make([]byte, 0, 32)
	for _, b := range sum[:16] {
		id = append(id, 'a'+b>>4, 'a'+b&15)
	}
	if string(id) != ExtensionID {
		t.Fatalf("ExtensionID = %s, manifest key gives %s", ExtensionID, id)
	}
}

func TestDefaultExtensionIDGoesIntoAllowedOrigins(t *testing.T) {
	data, err := BuildManifest(filepath.Join(t.TempDir(), "h"), ExtensionID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "chrome-extension://"+ExtensionID+"/") {
		t.Fatalf("manifest = %s", data)
	}
}
