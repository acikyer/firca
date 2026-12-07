package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/acikyer/firca/host/internal/install"
	"github.com/acikyer/firca/host/internal/nativemsg"
)

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"version"}, strings.NewReader(""), &out, &bytes.Buffer{}, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != version {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	if err := run([]string{"bogus"}, strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}, t.TempDir()); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseInstallArgsDefaultsToFixedID(t *testing.T) {
	got, err := parseInstallArgs(nil, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got.extensionID != install.ExtensionID || got.browser != "all" {
		t.Fatalf("args = %+v", got)
	}
}

func TestParseInstallArgsOverride(t *testing.T) {
	got, err := parseInstallArgs([]string{"--extension-id", "abcdefghijklmnopabcdefghijklmnop"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got.extensionID != "abcdefghijklmnopabcdefghijklmnop" {
		t.Fatalf("id = %q", got.extensionID)
	}
}

func TestParseInstallArgsBrowser(t *testing.T) {
	got, err := parseInstallArgs([]string{"--browser", "chrome,edge"}, &bytes.Buffer{})
	if err != nil || got.browser != "chrome,edge" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestRunChromeLaunchServesPingPong(t *testing.T) {
	var in bytes.Buffer
	if err := nativemsg.Write(&in, []byte(`{"type":"ping","id":"1"}`)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	args := []string{"chrome-extension://abcdefghijklmnopabcdefghijklmnop/"}
	if err := run(args, &in, &out, &bytes.Buffer{}, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	raw, err := nativemsg.Read(&out)
	if err != nil {
		t.Fatal(err)
	}
	var resp struct {
		Type    string `json:"type"`
		ID      string `json:"id"`
		Payload struct {
			Version string `json:"version"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Type != "pong" || resp.ID != "1" || resp.Payload.Version != version {
		t.Fatalf("response = %+v", resp)
	}
}

func TestServeSweepsExpiredRequestsOnStart(t *testing.T) {
	dataDir := t.TempDir()
	root := filepath.Join(dataDir, "firca")
	files := filepath.Join(root, "files", "old")
	if err := os.MkdirAll(files, 0o700); err != nil {
		t.Fatal(err)
	}
	doc := `{"version":1,"requests":[{"id":"old","status":"done","meta":{"url":"https://a.io/"},"created_at":1,"last_activity":1}],"rules":[]}`
	if err := os.WriteFile(filepath.Join(root, "store.json"), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := serve(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}, dataDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(files); err == nil {
		t.Fatal("expired files were not swept at start")
	}
	raw, err := os.ReadFile(filepath.Join(root, "store.json")) //nolint:gosec // path is built from a test temp dir
	if err != nil || strings.Contains(string(raw), "\"old\"") {
		t.Fatalf("expired record kept: %s %v", raw, err)
	}
}

func TestServeSurvivesFailingInitialSweep(t *testing.T) {
	dataDir := t.TempDir()
	root := filepath.Join(dataDir, "firca")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "store.json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	var in, stderr bytes.Buffer
	if err := nativemsg.Write(&in, []byte(`{"type":"ping","id":"1"}`)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := serve(&in, &out, &stderr, dataDir); err != nil {
		t.Fatalf("serve died: %v", err)
	}
	if !strings.Contains(stderr.String(), "initial sweep failed") || out.Len() == 0 {
		t.Fatalf("stderr = %q, replies = %d bytes", stderr.String(), out.Len())
	}
}

func TestServeWritesStartupLineToHostLog(t *testing.T) {
	dataDir := t.TempDir()
	if err := serve(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}, dataDir); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dataDir, "firca", "host.log")) //nolint:gosec // path is built from a test temp dir
	if err != nil {
		t.Fatalf("read host.log: %v", err)
	}
	if !strings.Contains(string(raw), "started version="+version) {
		t.Fatalf("host.log = %q", string(raw))
	}
}

func TestResolveDataDirPrefersOverride(t *testing.T) {
	fail := func() (string, error) { return "", errors.New("config directory must not be read") }
	got, err := resolveDataDir("D:/custom", fail)
	if err != nil || got != "D:/custom" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestResolveDataDirFallsBackToConfigDir(t *testing.T) {
	got, err := resolveDataDir("", func() (string, error) { return "C:/cfg", nil })
	if err != nil || got != "C:/cfg" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := resolveDataDir("", func() (string, error) { return "", errors.New("no home") }); err == nil {
		t.Fatal("config directory error was swallowed")
	}
}
