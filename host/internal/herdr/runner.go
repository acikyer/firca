package herdr

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	defaultTimeout = 8 * time.Second
	sendTimeout    = 20 * time.Second
	putTimeout     = 45 * time.Second
	// waitDelay bounds how long run waits for pipes held by grandchildren after the deadline.
	waitDelay      = time.Second
	maxOutput      = 4 << 20
	maxLoggedError = 300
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
	Logger      *log.Logger
}

// NewExecRunner uses herdr-app and hc from PATH, else from Herdr's default install folders.
func NewExecRunner() ExecRunner {
	return ExecRunner{HerdrAppBin: Binary("herdr-app"), HCBin: Binary("hc")}
}

// Binary finds a Herdr command on PATH, else in Herdr's standard install folder when the browser's PATH lacks it.
func Binary(name string) string {
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	if runtime.GOOS == "windows" {
		return windowsFallback(name, os.Getenv("LOCALAPPDATA"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return name
	}
	candidate := filepath.Join(home, ".local", "bin", name)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
		return candidate
	}
	return name
}

func windowsFallback(name, localAppData string) string {
	if localAppData == "" {
		return name
	}
	folder := ""
	switch name {
	case "herdr-app":
		folder = "herdr-app"
	case "hc":
		folder = "herdr-core"
	default:
		return name
	}
	candidate := filepath.Join(localAppData, "Programs", folder, name+".exe")
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() { //nolint:gosec // candidate is a fixed binary under LOCALAPPDATA\Programs
		return candidate
	}
	return name
}

// HerdrApp runs herdr-app with the default timeout.
func (r ExecRunner) HerdrApp(ctx context.Context, args []string) Output {
	out := run(ctx, r.HerdrAppBin, args, defaultTimeout)
	r.logFailure(r.HerdrAppBin, args, out)
	return out
}

// HC runs hc; "send" and "put" get longer timeouts.
func (r ExecRunner) HC(ctx context.Context, args []string) Output {
	out := run(ctx, r.HCBin, args, hcTimeout(args))
	r.logFailure(r.HCBin, args, out)
	return out
}

func (r ExecRunner) logFailure(bin string, args []string, out Output) {
	if r.Logger == nil || out.Code == 0 {
		return
	}
	sub := ""
	if len(args) > 0 {
		sub = " " + args[0]
	}
	r.Logger.Printf("herdr: %s%s failed (code=%d): %s", filepath.Base(bin), sub, out.Code, compactError(out))
}

func compactError(out Output) string {
	msg := strings.TrimSpace(out.Stderr)
	if msg == "" {
		msg = strings.TrimSpace(out.Stdout)
	}
	msg = strings.Join(strings.Fields(msg), " ")
	if len(msg) <= maxLoggedError {
		return msg
	}
	return strings.ToValidUTF8(msg[:maxLoggedError], "") + "..."
}

func hcTimeout(args []string) time.Duration {
	if len(args) == 0 {
		return defaultTimeout
	}
	switch args[0] {
	case "send":
		return sendTimeout
	case "put":
		return putTimeout
	default:
		return defaultTimeout
	}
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
