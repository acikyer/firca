//go:build !windows

package browsers

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

const xdgTimeout = 3 * time.Second

// DefaultID returns the default browser ID; macOS keeps it in a binary store, so only Linux is detected.
func DefaultID(goos string) (string, error) {
	if goos != "linux" {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), xdgTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "xdg-settings", "get", "default-web-browser").Output()
	if err != nil {
		return "", err
	}
	desktop := strings.TrimSpace(string(out))
	for _, b := range known {
		if b.LinuxDesktop != "" && b.LinuxDesktop == desktop {
			return b.ID, nil
		}
	}
	return "", nil
}
