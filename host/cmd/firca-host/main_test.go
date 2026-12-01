package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/acikyer/firca/host/internal/install"
	"github.com/acikyer/firca/host/internal/nativemsg"
)

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"version"}, strings.NewReader(""), &out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != version {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	if err := run([]string{"bogus"}, strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseInstallArgsDefaultsToFixedID(t *testing.T) {
	got, err := parseInstallArgs(nil, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got != install.ExtensionID {
		t.Fatalf("id = %q, want %q", got, install.ExtensionID)
	}
}

func TestParseInstallArgsOverride(t *testing.T) {
	got, err := parseInstallArgs([]string{"--extension-id", "abcdefghijklmnopabcdefghijklmnop"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if got != "abcdefghijklmnopabcdefghijklmnop" {
		t.Fatalf("id = %q", got)
	}
}

func TestRunChromeLaunchServesPingPong(t *testing.T) {
	var in bytes.Buffer
	if err := nativemsg.Write(&in, []byte(`{"type":"ping","id":"1"}`)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	args := []string{"chrome-extension://abcdefghijklmnopabcdefghijklmnop/"}
	if err := run(args, &in, &out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	raw, err := nativemsg.Read(&out)
	if err != nil {
		t.Fatal(err)
	}
	var resp struct {
		Type    string `json:"type"`
		ID      string `json:"id"`
		Payload struct {
			Version string `json:"version"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Type != "pong" || resp.ID != "1" || resp.Payload.Version != version {
		t.Fatalf("response = %+v", resp)
	}
}
