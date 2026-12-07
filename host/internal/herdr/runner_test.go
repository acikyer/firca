package herdr

import (
	"bytes"
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const helperEnv = "FIRCA_HELPER_MODE"

// TestHelperProcess is the child process of the runner tests; it does nothing in a normal test run.
// kural-muaf(GO_EMPTY_TEST): alt surec test yardimcisi, dogrulama cagiran testlerde yapilir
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

// writeCommand makes an executable stub at path.
func writeCommand(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o700); err != nil { // #nosec G302 -- a test stub must be executable
		t.Fatal(err)
	}
}

func useHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	return home
}

func TestBinaryFallsBackToTheHerdrLinkFolderOutsideWindows(t *testing.T) {
	home := useHome(t)
	t.Setenv("PATH", t.TempDir())
	if got := Binary("hc"); got != "hc" {
		t.Fatalf("missing everywhere = %q", got)
	}
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(filepath.Join(bin, "herdr-app"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "hc"), []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Binary("hc"); got != "hc" {
		t.Fatalf("a file without the execute bit is not a command: %q", got)
	}
	writeCommand(t, filepath.Join(bin, "hc"))
	want := filepath.Join(bin, "hc")
	if runtime.GOOS == "windows" {
		want = "hc"
	}
	if got := Binary("hc"); got != want {
		t.Fatalf("linked hc = %q, want %q", got, want)
	}
	if got := Binary("herdr-app"); got != "herdr-app" {
		t.Fatalf("a folder is not a command: %q", got)
	}
}

func TestBinaryPrefersPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PATH lookup needs an executable extension on Windows")
	}
	home, dir := useHome(t), t.TempDir()
	t.Setenv("PATH", dir)
	onPath := filepath.Join(dir, "hc")
	writeCommand(t, onPath)
	writeCommand(t, filepath.Join(home, ".local", "bin", "hc"))
	if got := Binary("hc"); got != onPath {
		t.Fatalf("got %q, want the PATH copy %q", got, onPath)
	}
}

func TestWindowsFallbackFindsInstalledBinaries(t *testing.T) {
	local := t.TempDir()
	if got := windowsFallback("hc", ""); got != "hc" {
		t.Fatalf("empty localAppData = %q", got)
	}
	if got := windowsFallback("other", local); got != "other" {
		t.Fatalf("unknown command = %q", got)
	}
	if got := windowsFallback("hc", local); got != "hc" {
		t.Fatalf("missing hc = %q", got)
	}
	hcPath := filepath.Join(local, "Programs", "herdr-core", "hc.exe")
	appPath := filepath.Join(local, "Programs", "herdr-app", "herdr-app.exe")
	writeCommand(t, hcPath)
	if err := os.MkdirAll(appPath, 0o750); err != nil {
		t.Fatal(err)
	}
	if got := windowsFallback("hc", local); got != hcPath {
		t.Fatalf("hc = %q, want %q", got, hcPath)
	}
	if got := windowsFallback("herdr-app", local); got != "herdr-app" {
		t.Fatalf("directory should not match: %q", got)
	}
	if err := os.Remove(appPath); err != nil {
		t.Fatal(err)
	}
	writeCommand(t, appPath)
	if got := windowsFallback("herdr-app", local); got != appPath {
		t.Fatalf("herdr-app = %q, want %q", got, appPath)
	}
}

func TestExecRunnerLogsFailureWithoutPromptArguments(t *testing.T) {
	t.Setenv(helperEnv, "exit3")
	var buf bytes.Buffer
	runner := ExecRunner{
		HCBin:  os.Args[0],
		Logger: log.New(&buf, "", 0),
	}
	out := runner.HC(context.Background(), []string{"-test.run=TestHelperProcess", "--", "secret-user-note"})
	if out.Code != 3 {
		t.Fatalf("code = %d, want 3", out.Code)
	}
	logged := buf.String()
	if !strings.Contains(logged, "code=3") || !strings.Contains(logged, "boom") {
		t.Fatalf("log = %q", logged)
	}
	if strings.Contains(logged, "secret-user-note") {
		t.Fatalf("log leaked extra argument: %q", logged)
	}
}

func emit(f *os.File, text string) {
	if _, err := f.WriteString(text); err != nil {
		os.Exit(2)
	}
}
