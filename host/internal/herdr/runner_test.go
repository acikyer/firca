package herdr

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const helperEnv = "FIRCA_HELPER_MODE"

// TestHelperProcess is the child process of the runner tests; it does nothing in a normal test run.
func TestHelperProcess(t *testing.T) {
	mode := os.Getenv(helperEnv)
	if mode == "" {
		return
	}
	switch mode {
	case "exit3":
		emit(os.Stdout, "partial")
		emit(os.Stderr, "boom")
		os.Exit(3)
	case "echo":
		emit(os.Stdout, strings.Join(os.Args[3:], "|"))
		os.Exit(0)
	case "flood":
		chunk := make([]byte, 64<<10)
		for range 80 {
			if _, err := os.Stdout.Write(chunk); err != nil {
				os.Exit(0)
			}
		}
		os.Exit(0)
	case "holder":
		child := exec.Command(os.Args[0], "-test.run=TestHelperProcess") // #nosec G204 G702 -- re-runs the test binary
		child.Env = append(os.Environ(), helperEnv+"=sleep")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
		emit(os.Stdout, strconv.Itoa(child.Process.Pid))
		time.Sleep(time.Minute)
	case "sleep":
		time.Sleep(3 * time.Second)
	}
	os.Exit(0)
}

func runHelper(t *testing.T, mode string, timeout time.Duration, extra ...string) Output {
	t.Helper()
	t.Setenv(helperEnv, mode)
	args := append([]string{"-test.run=TestHelperProcess", "--"}, extra...)
	return run(context.Background(), os.Args[0], args, timeout)
}

func TestRunReportsExitCodeAndOutput(t *testing.T) {
	out := runHelper(t, "exit3", 10*time.Second)
	if out.Code != 3 || out.Stdout != "partial" || out.Stderr != "boom" {
		t.Fatalf("output = %+v", out)
	}
}

func TestRunPassesArgumentsWithoutShell(t *testing.T) {
	out := runHelper(t, "echo", 10*time.Second, "a b", "c;d")
	if out.Code != 0 || !strings.HasSuffix(out.Stdout, "a b|c;d") {
		t.Fatalf("output = %+v", out)
	}
}

func TestRunCapsOutputAtFourMegabytes(t *testing.T) {
	out := runHelper(t, "flood", 20*time.Second)
	if out.Code == 0 || len(out.Stdout) > maxOutput || out.Stderr == "" {
		t.Fatalf("code %d stdout %d stderr %q", out.Code, len(out.Stdout), out.Stderr)
	}
}

// killGrandchild stops the helper grandchild so it cannot keep the test binary locked on Windows.
func killGrandchild(t *testing.T, pid int) {
	t.Helper()
	proc, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if err := proc.Kill(); err != nil {
		return
	}
	// Wait blocks until exit on Windows and fails fast for non-children on Unix, where the probe below polls.
	if _, err := proc.Wait(); err != nil {
		t.Logf("wait for grandchild %d: %v", pid, err)
	}
	for range 100 {
		if proc.Signal(syscall.Signal(0)) != nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("grandchild %d did not exit", pid)
}

func TestRunReturnsAfterTimeoutEvenWhenGrandchildHoldsThePipe(t *testing.T) {
	started := time.Now()
	out := runHelper(t, "holder", time.Second)
	elapsed := time.Since(started)
	pid, err := strconv.Atoi(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatalf("holder did not report the grandchild pid: %+v", out)
	}
	t.Cleanup(func() { killGrandchild(t, pid) })
	if elapsed > 4*time.Second {
		t.Fatalf("run took %v", elapsed)
	}
	if out.Code == 0 {
		t.Fatalf("timed out command reported success: %+v", out)
	}
}

func TestRunReportsMissingBinary(t *testing.T) {
	out := run(context.Background(), "definitely-missing-firca-binary", nil, time.Second)
	if out.Code != 1 || out.Stderr == "" {
		t.Fatalf("output = %+v", out)
	}
}

func TestRunStopsWhenParentContextEnds(t *testing.T) {
	t.Setenv(helperEnv, "sleep")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	started := time.Now()
	out := run(ctx, os.Args[0], []string{"-test.run=TestHelperProcess", "--"}, 20*time.Second)
	if elapsed := time.Since(started); elapsed > 2*time.Second || out.Code == 0 {
		t.Fatalf("run ignored the parent context: elapsed %v, output %+v", elapsed, out)
	}
}

func TestHCTimeoutIsLongerOnlyForSend(t *testing.T) {
	if hcTimeout([]string{"send", "--json"}) != sendTimeout || hcTimeout([]string{"ls"}) != defaultTimeout || hcTimeout(nil) != defaultTimeout {
		t.Fatal("unexpected hc timeouts")
	}
	if sendTimeout != 20*time.Second || defaultTimeout != 8*time.Second {
		t.Fatal("timeouts differ from the legacy values")
	}
}

func emit(f *os.File, text string) {
	if _, err := f.WriteString(text); err != nil {
		os.Exit(2)
	}
}
