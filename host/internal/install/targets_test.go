package install

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/acikyer/firca/host/internal/browsers"
)

type fakeRegistry struct {
	keys    map[string]string
	failKey string
}

func newFakeRegistry() *fakeRegistry { return &fakeRegistry{keys: map[string]string{}} }

func (f *fakeRegistry) SetDefault(key, value string) error {
	if key == f.failKey {
		return errors.New("access denied")
	}
	f.keys[key] = value
	return nil
}

func (f *fakeRegistry) Delete(key string) error {
	delete(f.keys, key)
	return nil
}

func pick(t *testing.T, ids ...string) []browsers.Browser {
	t.Helper()
	var out []browsers.Browser
	for _, id := range ids {
		b, ok := browsers.Find(id)
		if !ok {
			t.Fatalf("unknown browser %s", id)
		}
		out = append(out, b)
	}
	return out
}

func TestPlanTargetsWindowsSharesOneManifest(t *testing.T) {
	dirs := browsers.Dirs{Home: "h", LocalAppData: "l"}
	targets, err := PlanTargets("windows", dirs, filepath.Join("cfg", "firca"), pick(t, "chrome", "edge", "brave", "chromium", "vivaldi"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"chrome":   `Software\Google\Chrome\NativeMessagingHosts\dev.acikyer.firca`,
		"edge":     `Software\Microsoft\Edge\NativeMessagingHosts\dev.acikyer.firca`,
		"brave":    `Software\BraveSoftware\Brave-Browser\NativeMessagingHosts\dev.acikyer.firca`,
		"chromium": `Software\Chromium\NativeMessagingHosts\dev.acikyer.firca`,
	}
	if len(targets) != len(want) {
		t.Fatalf("targets = %+v (vivaldi has no documented Windows key and must be skipped)", targets)
	}
	manifest := filepath.Join("cfg", "firca", "dev.acikyer.firca.json")
	for _, tg := range targets {
		if tg.RegistryKey != want[tg.Browser.ID] || tg.ManifestPath != manifest {
			t.Fatalf("%s: %+v", tg.Browser.ID, tg)
		}
	}
}

func TestPlanTargetsMacAndLinuxUseOwnDirectories(t *testing.T) {
	home := filepath.Join("home", "u")
	mac, err := PlanTargets("darwin", browsers.Dirs{Home: home}, "", pick(t, "chrome", "chrome-canary", "brave", "vivaldi"))
	if err != nil {
		t.Fatal(err)
	}
	wantMac := []string{
		filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "NativeMessagingHosts", "dev.acikyer.firca.json"),
		filepath.Join(home, "Library", "Application Support", "Google", "Chrome Canary", "NativeMessagingHosts", "dev.acikyer.firca.json"),
		filepath.Join(home, "Library", "Application Support", "BraveSoftware", "Brave-Browser", "NativeMessagingHosts", "dev.acikyer.firca.json"),
		filepath.Join(home, "Library", "Application Support", "Vivaldi", "NativeMessagingHosts", "dev.acikyer.firca.json"),
	}
	for i, tg := range mac {
		if tg.ManifestPath != wantMac[i] || tg.RegistryKey != "" {
			t.Fatalf("mac %d: %+v", i, tg)
		}
	}
	cfg := filepath.Join(home, ".config")
	linux, err := PlanTargets("linux", browsers.Dirs{Home: home, ConfigDir: cfg}, "", pick(t, "chrome", "chrome-beta", "edge", "brave", "chromium", "vivaldi", "chrome-canary"))
	if err != nil {
		t.Fatal(err)
	}
	wantLinux := []string{"google-chrome", "google-chrome-beta", "microsoft-edge", filepath.Join("BraveSoftware", "Brave-Browser"), "chromium", "vivaldi"}
	if len(linux) != len(wantLinux) {
		t.Fatalf("linux targets = %d (canary has no Linux build and must be skipped)", len(linux))
	}
	for i, tg := range linux {
		if want := filepath.Join(cfg, wantLinux[i], "NativeMessagingHosts", "dev.acikyer.firca.json"); tg.ManifestPath != want {
			t.Fatalf("linux %d: %s, want %s", i, tg.ManifestPath, want)
		}
	}
	if _, err := PlanTargets("plan9", browsers.Dirs{}, "", nil); err == nil {
		t.Fatal("expected error for unsupported platform")
	}
}

func TestApplyThenRemove(t *testing.T) {
	dir := t.TempDir()
	reg := newFakeRegistry()
	targets, err := PlanTargets("windows", browsers.Dirs{}, dir, pick(t, "chrome", "edge"))
	if err != nil {
		t.Fatal(err)
	}
	host := filepath.Join(dir, "firca-host.exe")
	if err := Apply(targets, host, validID, reg); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(targets[0].ManifestPath)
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
	if len(reg.keys) != 2 || reg.keys[targets[1].RegistryKey] != targets[1].ManifestPath {
		t.Fatalf("registry = %v", reg.keys)
	}
	if err := Remove(targets, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(targets[0].ManifestPath); !errors.Is(err, os.ErrNotExist) || len(reg.keys) != 0 {
		t.Fatalf("leftovers: %v %v", err, reg.keys)
	}
	if err := Remove(targets, reg); err != nil {
		t.Fatalf("second remove: %v", err)
	}
}

func TestApplyKeepsGoingWhenOneBrowserFails(t *testing.T) {
	dir := t.TempDir()
	reg := newFakeRegistry()
	targets, err := PlanTargets("windows", browsers.Dirs{}, dir, pick(t, "chrome", "edge"))
	if err != nil {
		t.Fatal(err)
	}
	reg.failKey = targets[0].RegistryKey
	err = Apply(targets, filepath.Join(dir, "h.exe"), validID, reg)
	if err == nil {
		t.Fatal("failure was swallowed")
	}
	if _, ok := reg.keys[targets[1].RegistryKey]; !ok {
		t.Fatal("second browser was skipped after the first failed")
	}
}

func TestApplyRejectsBadInputWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	targets, err := PlanTargets("linux", browsers.Dirs{ConfigDir: dir}, "", pick(t, "chrome"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Apply(targets, "relative", validID, newFakeRegistry()); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(targets[0].ManifestPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest written despite error: %v", err)
	}
}
