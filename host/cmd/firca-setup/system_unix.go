//go:build !windows

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"

	"github.com/acikyer/firca/host/internal/browsers"
)

const commandTimeout = 10 * time.Second

func userLocale() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}

// pauseIfOwnConsole does nothing: a terminal stays open on its own outside Windows.
func pauseIfOwnConsole(string) {}

func copyToClipboard(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	candidates := [][]string{{"pbcopy"}, {"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	for _, args := range candidates {
		path, err := exec.LookPath(args[0])
		if err != nil {
			continue
		}
		cmd := exec.CommandContext(ctx, path, args[1:]...) //nolint:gosec // fixed clipboard tools found on PATH
		cmd.Stdin = bytes.NewBufferString(text)
		return cmd.Run()
	}
	return errors.New("no clipboard tool found (pbcopy, wl-copy, xclip or xsel)")
}

func openPage(b browsers.Browser, url string) error {
	if goos() == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
		defer cancel()
		return exec.CommandContext(ctx, "open", "-a", b.MacApp, url).Run() //nolint:gosec // app name and URL come from the built-in browser table
	}
	_, err := launchDetached(b.LinuxBinary, url)
	return err
}

// launchDetached starts a program that must outlive this process and returns its PID; a goroutine reaps it.
func launchDetached(exe string, args ...string) (int, error) {
	cmd := exec.Command(exe, args...) //nolint:gosec,forbidigo // a browser must outlive setup, so no context may kill it
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	go func() { _ = cmd.Wait() }() //nolint:errcheck // the browser's exit status is of no interest
	return cmd.Process.Pid, nil
}
