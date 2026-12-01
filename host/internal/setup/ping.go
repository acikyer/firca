package setup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/acikyer/firca/host/internal/install"
	"github.com/acikyer/firca/host/internal/nativemsg"
	"github.com/acikyer/firca/host/internal/protocol"
)

const pingTimeout = 10 * time.Second

// PingHost starts the installed host as the browser would, sends one ping and returns the reported version.
func PingHost(hostPath string) (string, error) {
	var in bytes.Buffer
	if err := nativemsg.Write(&in, []byte(`{"type":"ping","id":"setup"}`)); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, hostPath, "chrome-extension://"+install.ExtensionID+"/") //nolint:gosec // the path is the host this setup just wrote
	cmd.Stdin = &in
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("run host: %w %s", err, stderr.String())
	}
	raw, err := nativemsg.Read(&out)
	if err != nil {
		return "", fmt.Errorf("read host reply: %w", err)
	}
	var resp struct {
		Type    string               `json:"type"`
		Payload protocol.PongPayload `json:"payload"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("decode host reply: %w", err)
	}
	if resp.Type != protocol.TypePong {
		return "", errors.New("unexpected reply type " + resp.Type)
	}
	return resp.Payload.Version, nil
}
