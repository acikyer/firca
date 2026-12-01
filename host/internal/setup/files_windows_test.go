//go:build windows

package setup

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteHostMovesAsideARunningHost(t *testing.T) {
	system, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "ping.exe")) //nolint:gosec // reads a fixed system tool
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "firca-host.exe")
	if err := os.WriteFile(path, system, 0o700); err != nil { //nolint:gosec // a copy of a system tool that must be runnable
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	running := exec.CommandContext(ctx, path, "-n", "20", "127.0.0.1") //nolint:gosec // temp copy of ping.exe
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		reap(t, running)
	}()
	time.Sleep(300 * time.Millisecond)
	if err := os.WriteFile(path, []byte("x"), 0o700); err == nil { //nolint:gosec // proves the file is locked
		t.Fatal("expected the running host to be locked")
	}
	if err := writeHost(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, path); got != "new" {
		t.Fatalf("host = %q", got)
	}
	if _, err := os.Stat(path + staleSuffix); err != nil {
		t.Fatalf("old host was not kept aside: %v", err)
	}
	cancel()
	reap(t, running)
	if err := writeHost(path, []byte("newer")); err != nil {
		t.Fatalf("leftover from the locked update blocked the next install: %v", err)
	}
	if _, err := os.Stat(path + staleSuffix); err == nil {
		t.Fatal("stale copy kept after the lock went away")
	}
}

// reap collects a killed child; its error is the kill itself and says nothing about the test.
func reap(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	if err := cmd.Wait(); err != nil {
		t.Logf("child ended: %v", err)
	}
}

func TestUninstallWithRunningHostKeepsRegistrationsGoneAndAsksToCloseBrowser(t *testing.T) {
	system, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "ping.exe")) //nolint:gosec // reads a fixed system tool
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, "windows")
	h.addBrowser(t, "chrome")
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	host := filepath.Join(h.env.Dirs.LocalAppData, "Firca", "app", "firca-host.exe")
	if err := os.Remove(host); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(host, system, 0o700); err != nil { //nolint:gosec // a runnable copy of a system tool
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	running := exec.CommandContext(ctx, host, "-n", "20", "127.0.0.1") //nolint:gosec // temp copy of ping.exe
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		reap(t, running)
	}()
	time.Sleep(300 * time.Millisecond)
	err = Uninstall(h.env, Options{})
	if err == nil || !strings.Contains(err.Error(), "Close the browser and run firca-setup uninstall again") {
		t.Fatalf("err = %v", err)
	}
	if len(h.reg.keys) != 0 {
		t.Fatalf("registrations left: %v", h.reg.keys)
	}
	cancel()
	reap(t, running)
	if err := Uninstall(h.env, Options{}); err != nil {
		t.Fatalf("second uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(h.env.Dirs.LocalAppData, "Firca")); err == nil {
		t.Fatal("install folder left after the second uninstall")
	}
}

func TestUninstallAsksToCloseBrowserWhenOldCopyIsStillRunning(t *testing.T) {
	system, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "ping.exe")) //nolint:gosec // reads a fixed system tool
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, "windows")
	h.addBrowser(t, "chrome")
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(h.env.Dirs.LocalAppData, "Firca", "app", "firca-host.exe"+staleSuffix)
	if err := os.WriteFile(old, system, 0o700); err != nil { //nolint:gosec // a runnable copy of a system tool
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	running := exec.CommandContext(ctx, old, "-n", "20", "127.0.0.1") //nolint:gosec // temp copy of ping.exe
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		reap(t, running)
	}()
	time.Sleep(300 * time.Millisecond)
	if err := Uninstall(h.env, Options{}); err == nil || !strings.Contains(err.Error(), "Close the browser") {
		t.Fatalf("err = %v", err)
	}
}
