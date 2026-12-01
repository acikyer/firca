package install

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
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

func TestLocationFor(t *testing.T) {
	home := filepath.Join("home", "u")
	cfg := filepath.Join("cfg")
	tests := []struct {
		goos     string
		wantPath string
		wantKey  string
	}{
		{"windows", filepath.Join(cfg, "firca", "dev.acikyer.firca.json"), `Software\Google\Chrome\NativeMessagingHosts\dev.acikyer.firca`},
		{"darwin", filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "NativeMessagingHosts", "dev.acikyer.firca.json"), ""},
		{"linux", filepath.Join(home, ".config", "google-chrome", "NativeMessagingHosts", "dev.acikyer.firca.json"), ""},
	}
	for _, tc := range tests {
		t.Run(tc.goos, func(t *testing.T) {
			got, err := LocationFor(tc.goos, home, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if got.ManifestPath != tc.wantPath || got.RegistryKey != tc.wantKey {
				t.Fatalf("got %+v", got)
			}
		})
	}
	if _, err := LocationFor("plan9", home, cfg); err == nil {
		t.Fatal("expected error for unsupported platform")
	}
}

func TestInstallThenUninstall(t *testing.T) {
	loc := Location{ManifestPath: filepath.Join(t.TempDir(), "nested", "m.json")}
	host := filepath.Join(t.TempDir(), "h")
	if err := Install(loc, host, validID); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(loc.ManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	want, err := BuildManifest(host, validID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("manifest = %s, want %s", got, want)
	}
	if err := Uninstall(loc); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(loc.ManifestPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest still present: %v", err)
	}
	if err := Uninstall(loc); err != nil {
		t.Fatalf("second uninstall: %v", err)
	}
}

func TestInstallRejectsBadInputWithoutWriting(t *testing.T) {
	loc := Location{ManifestPath: filepath.Join(t.TempDir(), "m.json")}
	if err := Install(loc, "relative", validID); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(loc.ManifestPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest written despite error: %v", err)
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
