//go:build windows

package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/acikyer/firca/host/internal/browsers"
	"github.com/acikyer/firca/host/internal/setup"
)

const (
	openTimeout = 10 * time.Second
	appPathsKey = `Software\Microsoft\Windows\CurrentVersion\App Paths\`
)

var consoleProcesses = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleProcessList")

func userLocale() string {
	name, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(name) == 0 {
		return ""
	}
	return name[0]
}

// pauseIfOwnConsole keeps a double-click console open; a console shared with a shell, or no console, needs no pause.
func pauseIfOwnConsole(lang string) {
	var mode uint32
	if windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &mode) != nil {
		return
	}
	var pids [2]uint32
	count, _, callErr := consoleProcesses.Call(uintptr(unsafe.Pointer(&pids[0])), 2) //nolint:gosec // GetConsoleProcessList needs a raw pointer to a fixed array
	if count == 0 {
		fmt.Fprintln(os.Stderr, "firca-setup: read console owners:", callErr)
		return
	}
	if count > 1 {
		return
	}
	fmt.Println(setup.PauseText(lang))
	if _, err := bufio.NewReader(os.Stdin).ReadString('\n'); err != nil {
		fmt.Fprintln(os.Stderr, "firca-setup: read Enter:", err)
	}
}

// clip.exe takes BOM-less UTF-16LE; a BOM would be pasted as an invisible U+FEFF.
func copyToClipboard(text string) error {
	data, err := setup.ClipboardUTF16(text)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), openTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "clip.exe")
	cmd.Stdin = bytes.NewReader(data)
	return cmd.Run()
}

func openPage(b browsers.Browser, url string) error {
	exe, err := browserExecutable(b)
	if err != nil {
		return err
	}
	_, err = launchDetached(exe, url)
	return err
}

// launchDetached starts a program that must outlive this process and returns its PID.
func launchDetached(exe string, args ...string) (int, error) {
	cmd := exec.Command(exe, args...) //nolint:gosec,forbidigo // a browser must outlive setup, so no context may kill it; exe comes from App Paths
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	return pid, cmd.Process.Release()
}

// browserExecutable reads the browser's App Paths registration, which Windows itself uses to run it by name.
func browserExecutable(b browsers.Browser) (string, error) {
	if b.WinCommand == "" {
		return "", fmt.Errorf("%s has no Windows launcher", b.Name)
	}
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		key, err := registry.OpenKey(root, appPathsKey+b.WinCommand+".exe", registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		path, _, err := key.GetStringValue("")
		if closeErr := key.Close(); err == nil {
			err = closeErr
		}
		if err == nil && strings.TrimSpace(path) != "" {
			return path, nil
		}
	}
	return "", fmt.Errorf("find %s: no App Paths registration", b.Name)
}
