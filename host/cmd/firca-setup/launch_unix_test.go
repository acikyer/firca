//go:build !windows

package main

import (
	"syscall"
	"testing"
	"time"
)

func TestLaunchDetachedKeepsTheProgramRunning(t *testing.T) {
	pid, err := launchDetached("sleep", "5")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	if err := syscall.Kill(pid, 0); err != nil {
		t.Fatalf("the launched program is gone: %v", err)
	}
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
}
