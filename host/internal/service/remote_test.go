package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
)

func newRemoteEnv(t *testing.T) (*env, map[string]any) {
	t.Helper()
	e := newEnv(t)
	e.fake.Terminals = append(e.fake.Terminals, fakeTerminal{Address: "vps/t8", Status: "idle", Turn: 10, Folder: "/srv/app"})
	p := payload("https://a.io/p", "n")
	p["meta"].(map[string]any)["target_agent"] = "vps/t8"
	return e, p
}

func TestRemoteDeliveryUploadsFilesAndSendsTheirRemotePaths(t *testing.T) {
	e, p := newRemoteEnv(t)
	got := decodeInto[protocol.RequestCreatedPayload](t, e.call(protocol.TypeCreateRequest, p))
	if got.Status != protocol.StatusStarted || got.Agent == nil || *got.Agent != "vps/t8" || len(e.fake.Puts) != 3 {
		t.Fatalf("payload = %+v, puts = %v", got, e.fake.Puts)
	}
	target, text := splitSent(e.fake.sent()[0])
	if target != "vps/t8" || strings.Count(text, "/uzak/") != 3 || strings.Contains(text, e.dir) {
		t.Fatalf("target %q text %q", target, text)
	}
}

func TestLocalDeliveryUploadsNothing(t *testing.T) {
	e := newEnv(t)
	e.create("https://a.io/p")
	if len(e.fake.Puts) != 0 {
		t.Fatalf("puts = %v", e.fake.Puts)
	}
}

func TestFailedUploadSendsNothing(t *testing.T) {
	e, p := newRemoteEnv(t)
	e.fake.FailPut = true
	if code := e.errorCode(e.call(protocol.TypeCreateRequest, p)); code != protocol.CodeRemoteFiles {
		t.Fatalf("code = %s", code)
	}
	if len(e.fake.sent()) != 0 || len(e.pins("https://a.io/p").Pins) != 0 {
		t.Fatal("a failed upload must not send or keep the request")
	}
}

func TestBlockedRemoteAgentGetsNoFiles(t *testing.T) {
	e, p := newRemoteEnv(t)
	e.fake.setTerminal(1, func(t *fakeTerminal) { t.Status = "blocked" })
	if code := e.errorCode(e.call(protocol.TypeCreateRequest, p)); code != protocol.CodeAgentBlocked || len(e.fake.Puts) != 0 {
		t.Fatalf("code = %s, puts = %v", code, e.fake.Puts)
	}
}

func TestCleanRemoteWaitsForRetentionAndRetries(t *testing.T) {
	e, p := newRemoteEnv(t)
	got := decodeInto[protocol.RequestCreatedPayload](t, e.call(protocol.TypeCreateRequest, p))
	clean := func(wantExecs int, when string) {
		t.Helper()
		if err := e.svc.CleanRemote(context.Background()); err != nil {
			t.Fatal(err)
		}
		if len(e.fake.Execs) != wantExecs {
			t.Fatalf("%s: execs = %v", when, e.fake.Execs)
		}
	}
	e.clock.advance(store.Retention + time.Hour)
	clean(0, "running request")
	if err := e.st.Finish(got.ID, "ok"); err != nil {
		t.Fatal(err)
	}
	clean(0, "just finished")
	e.clock.advance(store.Retention + time.Hour)
	if _, err := e.st.Sweep(); err != nil {
		t.Fatal(err)
	}
	e.fake.FailExec = true
	clean(0, "machine unreachable")
	e.fake.FailExec = false
	clean(1, "expired")
	if args := strings.Join(e.fake.Execs[0], " "); !strings.HasPrefix(args, "exec --on vps -- rm -f -- /uzak/") || strings.Count(args, "/uzak/") != 3 {
		t.Fatalf("args = %s", args)
	}
	clean(1, "already deleted")
}
