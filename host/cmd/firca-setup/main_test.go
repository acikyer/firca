package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/acikyer/firca/host/internal/setup"
)

func TestRunRejectsUnknownCommandAndMisplacedPurge(t *testing.T) {
	var out bytes.Buffer
	env := setup.Env{Out: &out}
	if err := run([]string{"bogus"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("err = %v", err)
	}
	if err := run([]string{"install", "--purge"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "--purge") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunVersionPrintsBuildVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"version"}, setup.Env{Out: &out}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != version {
		t.Fatalf("out = %q", out.String())
	}
}

func TestUninstallRejectsBrowserFlag(t *testing.T) {
	err := run([]string{"uninstall", "--browser", "chrome"}, setup.Env{Out: &bytes.Buffer{}}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "uninstall removes every browser registration") {
		t.Fatalf("err = %v", err)
	}
}
