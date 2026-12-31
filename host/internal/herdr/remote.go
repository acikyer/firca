package herdr

import (
	"context"
	"strings"

	"github.com/acikyer/firca/host/internal/protocol"
)

// MachineOf returns the machine part of an address such as "vps/t8", or "" for a local one.
func MachineOf(address string) string {
	machine, _, found := strings.Cut(address, "/")
	if !found {
		return ""
	}
	return machine
}

// Ready reports why an agent cannot take a prompt right now.
func Ready(agent protocol.Agent) error {
	if agent.Status == "blocked" {
		return fail(protocol.CodeAgentBlocked, "the agent is waiting for confirmation in its terminal")
	}
	return nil
}

// Upload copies a local file beside the agent's terminal and returns its path on that machine.
func (c *Client) Upload(ctx context.Context, address, localPath string) (string, error) {
	out := c.Runner.HC(ctx, []string{"put", "--json", address, localPath})
	path, _ := strOf(parseObject(out.Stdout), "path")
	if out.Code != 0 || path == "" {
		return "", fail(protocol.CodeRemoteFiles, "the files could not be copied to the agent's machine")
	}
	return path, nil
}

// DeleteRemote removes uploaded files; missing ones count as removed.
func (c *Client) DeleteRemote(ctx context.Context, machine string, paths []string) bool {
	args := append([]string{"exec", "--on", machine, "--"}, deleteCommand(paths)...)
	return c.Runner.HC(ctx, args).Code == 0
}

// deleteCommand picks the remote delete program by path style: hc returns absolute paths, so only Windows ones lack a leading slash.
func deleteCommand(paths []string) []string {
	if len(paths) == 0 || strings.HasPrefix(paths[0], "/") {
		return append([]string{"rm", "-f", "--"}, paths...)
	}
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = "'" + strings.ReplaceAll(p, "'", "''") + "'"
	}
	script := "foreach ($p in @(" + strings.Join(quoted, ",") + ")) { if (Test-Path -LiteralPath $p) { Remove-Item -LiteralPath $p -Force -ErrorAction Stop } }"
	return []string{"powershell", "-NoProfile", "-NonInteractive", "-Command", script}
}
