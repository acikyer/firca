package herdr

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const (
	defaultTimeout = 8 * time.Second
	sendTimeout    = 20 * time.Second
	// waitDelay bounds how long run waits for pipes held by grandchildren after the deadline.
	waitDelay = time.Second
	maxOutput = 4 << 20
)

// Output is the result of one command; a command that could not run reports code 1 and the reason in Stderr.
type Output struct {
	Code   int
	Stdout string
	Stderr string
}

// Runner executes the Herdr commands; tests replace it.
type Runner interface {
	HerdrApp(ctx context.Context, args []string) Output
	HC(ctx context.Context, args []string) Output
}

// ExecRunner runs the real binaries found on PATH.
type ExecRunner struct {
	HerdrAppBin string
	HCBin       string
}

// NewExecRunner uses herdr-app and hc from PATH, else from the folder Herdr's installer links them into.
func NewExecRunner() ExecRunner {
	return ExecRunner{HerdrAppBin: Binary("herdr-app"), HCBin: Binary("hc")}
}

// Binary finds a Herdr command on PATH, else in ~/.local/bin, which a browser's bare PATH lacks on macOS and Linux.
func Binary(name string) string {
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	home, err := os.UserHomeDir()
	if runtime.GOOS == "windows" || err != nil {
		return name
	}
	candidate := filepath.Join(home, ".local", "bin", name)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
		return candidate
	}
	return name
}

// HerdrApp runs herdr-app with the default timeout.
func (r ExecRunner) HerdrApp(ctx context.Context, args []string) Output {
	return run(ctx, r.HerdrAppBin, args, defaultTimeout)
}

// HC runs hc; "send" gets a longer timeout.
func (r ExecRunner) HC(ctx context.Context, args []string) Output {
	return run(ctx, r.HCBin, args, hcTimeout(args))
}

func hcTimeout(args []string) time.Duration {
	if len(args) > 0 && args[0] == "send" {
		return sendTimeout
	}
	return defaultTimeout
}

var errOutputTooLarge = errors.New("command output exceeds 4 MB")

type cappedBuffer struct {
	buf    bytes.Buffer
	cancel context.CancelFunc
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > maxOutput {
		b.cancel()
		return 0, errOutputTooLarge
	}
	return b.buf.Write(p)
}

func run(parent context.Context, bin string, args []string, timeout time.Duration) Output {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	stdout, stderr := &cappedBuffer{cancel: cancel}, &cappedBuffer{cancel: cancel}
	cmd := exec.CommandContext(ctx, bin, args...) // #nosec G204 G702 -- fixed binary names, arguments passed without a shell
	hideWindow(cmd)
	cmd.WaitDelay = waitDelay
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	out := Output{Stdout: stdout.buf.String(), Stderr: stderr.buf.String()}
	if err == nil {
		return out
	}
	out.Code = 1
	var exit *exec.ExitError
	if errors.As(err, &exit) && ctx.Err() == nil {
		out.Code = exit.ExitCode()
	}
	if out.Stderr == "" {
		out.Stderr = err.Error()
	}
	return out
}
