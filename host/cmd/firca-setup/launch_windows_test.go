//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestLaunchDetachedKeepsTheProgramRunning(t *testing.T) {
	ping := filepath.Join(os.Getenv("SystemRoot"), "System32", "ping.exe")
	pid, err := launchDetached(ping, "-n", "6", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)) //nolint:gosec // PIDs fit in 32 bits
	if err != nil {
		t.Fatalf("the launched program is gone: %v", err)
	}
	defer func() { _ = windows.CloseHandle(handle) }() //nolint:errcheck // closing a test handle
	var code uint32
	if err := windows.GetExitCodeProcess(handle, &code); err != nil {
		t.Fatal(err)
	}
	if code != 259 { // STILL_ACTIVE
		t.Fatalf("launched program exited with code %d right after launch", code)
	}
}
