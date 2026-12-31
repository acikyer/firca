package herdr

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
)

func ptr[T any](v T) *T { return &v }

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var herr *Error
	if !errors.As(err, &herr) || herr.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
}

func TestListAgentsPrefersHerdrAppAndFallsBackToHC(t *testing.T) {
	f := newFake()
	f.Agents = append(f.Agents,
		fakeAgent{Address: "poco/t8", App: "omp", Status: "idle", Space: "poco/sp1", SpaceName: "Uzak", Machine: "poco", Folder: "/root"})
	got := f.client().ListAgents(context.Background())
	if !got.Reachable || len(got.Agents) != 2 || got.Focused == nil || *got.Focused != "t5" {
		t.Fatalf("listing = %+v", got)
	}
	if a := got.Agents[0]; a.Address != "t5" || !a.Focused || !a.Local || a.Space != "sp1" {
		t.Fatalf("first agent = %+v", a)
	}
	if a := got.Agents[1]; a.Local || a.Machine == nil || *a.Machine != "poco" {
		t.Fatalf("remote agent = %+v", a)
	}

	f.AppOpen = false
	fallback := f.client().ListAgents(context.Background())
	if !fallback.Reachable || len(fallback.Agents) != 2 {
		t.Fatalf("fallback = %+v", fallback)
	}
	if a := fallback.Agents[1]; a.Local || a.Machine == nil || *a.Machine != "poco" || a.SpaceName != "Uzak / 1" {
		t.Fatalf("fallback remote = %+v", a)
	}

	f.Reachable = false
	if f.client().ListAgents(context.Background()).Reachable {
		t.Fatal("unreachable Herdr reported as reachable")
	}
}

func TestListAgentsSkipsTerminalsHCReportsAsNotLive(t *testing.T) {
	f := newFake()
	f.Agents = append(f.Agents, fakeAgent{Address: "t6", App: "omp", Status: "idle", Space: "sp1", State: "gone"})
	for _, appOpen := range []bool{true, false} {
		f.AppOpen = appOpen
		got := f.client().ListAgents(context.Background())
		if len(got.Agents) != 1 || got.Agents[0].Address != "t5" {
			t.Fatalf("appOpen=%v agents = %+v", appOpen, got.Agents)
		}
	}
}

func TestListAgentsFillsAppNameAndFolderFromHC(t *testing.T) {
	f := newFake()
	f.setAgent(0, func(a *fakeAgent) { a.NoApp = true; a.NoName = true; a.Name = "kayitli"; a.Cwd = `/work/hc-folder` })
	got := f.client().ListAgents(context.Background()).Agents
	if len(got) != 1 || got[0].App == nil || *got[0].App != "omp" || got[0].Name == nil || *got[0].Name != "kayitli" {
		t.Fatalf("agent = %+v", got)
	}
	if got[0].Folder != `/work/hc-folder` {
		t.Fatalf("hc cwd must override the space folder, got %q", got[0].Folder)
	}
}

func TestListAgentsHCOnlyKeepsLiveAgentsWithStatus(t *testing.T) {
	f := newFake()
	f.AppOpen = false
	f.Agents = append(f.Agents,
		fakeAgent{Address: "t6", App: "omp", Status: "idle", State: "gone"},
		fakeAgent{Address: "t7", App: "omp", Status: ""})
	got := f.client().ListAgents(context.Background()).Agents
	if len(got) != 1 || got[0].Address != "t5" || got[0].Folder == "" {
		t.Fatalf("agents = %+v", got)
	}
}

func agentsForSelection(root string) []protocol.Agent {
	return []protocol.Agent{
		{Address: "t4", App: ptr("antigravity"), Status: "idle", Name: ptr("onizleme"), Space: "sp2", SpaceName: "tv-signage", Folder: filepath.Join(root, "Projeler", "tv-signage"), Local: true},
		{Address: "t5", App: ptr("omp"), Status: "idle", Space: "sp1", SpaceName: "Yonetim", Folder: filepath.Join(root, "Proje", "firca"), Focused: true, Local: true},
		{Address: "poco/t8", App: ptr("omp"), Status: "idle", Space: "poco/sp1", SpaceName: "Uzak", Folder: "/root/proje", Machine: ptr("poco")},
	}
}

func TestSelectFolderRuleNormalizesCaseAndTrailingSeparator(t *testing.T) {
	root := t.TempDir()
	agents := agentsForSelection(root)
	folder := strings.ToUpper(filepath.Join(root, "Projeler")) + string(filepath.Separator)
	rules := []protocol.SiteRule{{Pattern: "http://localhost:5173/*", Folder: &folder}}
	got, err := Select(SelectOptions{URL: "http://localhost:5173/", Agents: agents, Rules: rules})
	if err != nil || got.Address != "t4" {
		t.Fatalf("got %q err %v, want t4", got.Address, err)
	}
	sibling := filepath.Join(root, "Proj")
	rules[0].Folder = &sibling
	got, err = Select(SelectOptions{URL: "http://localhost:5173/", Agents: agents, Rules: rules})
	if err != nil || got.Address != "t5" {
		t.Fatalf("a folder prefix must not match a sibling directory: got %q err %v", got.Address, err)
	}
}

func TestSelectFolderRuleWithWindowsPaths(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("backslash separators only apply on Windows")
	}
	agents := agentsForSelection(`D:\`)
	agents[0].Folder = `D:\Projeler\tv-signage`
	folder := `d:\projeler\`
	rules := []protocol.SiteRule{{Pattern: "http://localhost:5173/*", Folder: &folder}}
	got, err := Select(SelectOptions{URL: "http://localhost:5173/", Agents: agents, Rules: rules})
	if err != nil || got.Address != "t4" {
		t.Fatalf("got %q err %v, want t4", got.Address, err)
	}
}

func TestSelect(t *testing.T) {
	root := t.TempDir()
	agents := agentsForSelection(root)
	rule := func(pattern string, mutate func(r *protocol.SiteRule)) protocol.SiteRule {
		r := protocol.SiteRule{Pattern: pattern}
		mutate(&r)
		return r
	}
	tests := []struct {
		name     string
		opts     SelectOptions
		wantAddr string
		wantCode string
	}{
		{"explicit address", SelectOptions{Target: "t4", Agents: agents}, "t4", ""},
		{"explicit name", SelectOptions{Target: "onizleme", Agents: agents}, "t4", ""},
		{"explicit remote", SelectOptions{Target: "poco/t8", Agents: agents}, "poco/t8", ""},
		{"explicit missing", SelectOptions{Target: "t99", Agents: agents}, "", protocol.CodeAgentNotFound},
		{"auto keyword uses focus", SelectOptions{Target: "otomatik", URL: "https://x.io/", Agents: agents}, "t5", ""},
		{"no local agent", SelectOptions{Agents: agents[2:]}, "", protocol.CodeNoAgent},
		{"space rule", SelectOptions{URL: "http://localhost:5173/ekran", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://localhost:5173/*", func(r *protocol.SiteRule) { r.Space = ptr("TV-Signage") })}}, "t4", ""},
		{"space rule by id", SelectOptions{URL: "http://localhost:5173/ekran", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://localhost:5173/*", func(r *protocol.SiteRule) { r.Space = ptr("SP2") })}}, "t4", ""},
		{"folder rule with subfolder", SelectOptions{URL: "http://localhost:5173/", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://localhost:5173/*", func(r *protocol.SiteRule) { r.Folder = ptr(filepath.Join(root, "Projeler")) })}}, "t4", ""},
		{"agent rule", SelectOptions{URL: "http://a.io/x", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Agent = ptr("onizleme") })}}, "t4", ""},
		{"first matching rule wins", SelectOptions{URL: "http://a.io/x", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Agent = ptr("t5") }),
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Agent = ptr("t4") })}}, "t5", ""},
		{"rule pinned to a remote agent", SelectOptions{URL: "http://a.io/x", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Agent = ptr("poco/t8") })}}, "poco/t8", ""},
		{"remote rule stays on its machine", SelectOptions{URL: "http://a.io/x", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Agent, r.Space = ptr("poco/t9"), ptr("Uzak") })}}, "poco/t8", ""},
		{"remote rule never falls back to a local agent", SelectOptions{URL: "http://a.io/x", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Agent, r.Space = ptr("poco/t9"), ptr("Yonetim") })}}, "", protocol.CodeAgentNotFound},
		{"local rule never reaches a remote space", SelectOptions{URL: "http://a.io/x", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Space = ptr("Uzak") })}}, "t5", ""},
		{"unmatched pattern falls back to preferred", SelectOptions{URL: "https://baska.test/", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://localhost:5173/*", func(r *protocol.SiteRule) { r.Space = ptr("tv-signage") })}}, "t5", ""},
		{"rule target not running falls through", SelectOptions{URL: "http://a.io/x", Agents: agents, Rules: []protocol.SiteRule{
			rule("http://a.io/*", func(r *protocol.SiteRule) { r.Space = ptr("nope") })}}, "t5", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Select(tc.opts)
			if tc.wantCode != "" {
				wantCode(t, err, tc.wantCode)
				return
			}
			if err != nil || got.Address != tc.wantAddr {
				t.Fatalf("got %q err %v, want %q", got.Address, err, tc.wantAddr)
			}
		})
	}
}

func TestPreferredOrder(t *testing.T) {
	blocked := protocol.Agent{Address: "a", Status: "blocked", Local: true}
	working := protocol.Agent{Address: "b", Status: "working", Local: true}
	done := protocol.Agent{Address: "c", Status: "done", Local: true}
	if got := preferred([]protocol.Agent{blocked, working, done}); got.Address != "c" {
		t.Fatalf("idle/done first, got %s", got.Address)
	}
	if got := preferred([]protocol.Agent{blocked, working}); got.Address != "b" {
		t.Fatalf("not blocked second, got %s", got.Address)
	}
	if got := preferred([]protocol.Agent{blocked}); got.Address != "a" {
		t.Fatalf("first as last resort, got %s", got.Address)
	}
}

func TestPatternMatches(t *testing.T) {
	tests := []struct {
		pattern, text string
		want          bool
	}{
		{"https://e.com/app/*", "https://e.com/app/page", true},
		{"https://e.com/app/*", "https://e.com/other", false},
		{"https://e.com/*/end", "https://e.com/a/end", true},
		{"https://e.com/*/end", "https://e.com/a/endx", false},
		{"exact", "exact", true},
		{"exact", "exactly", false},
		{"a*b*c", "a--b--c", true},
		{"a*b*c", "a--c", false},
		{"", "x", false},
		{strings.Repeat("a", 501), "a", false},
	}
	for _, tc := range tests {
		if got := PatternMatches(tc.pattern, tc.text); got != tc.want {
			t.Errorf("PatternMatches(%q, %q) = %v, want %v", tc.pattern, tc.text, got, tc.want)
		}
	}
}

func idleAgent(f *fakeHerdr) protocol.Agent {
	return f.client().ListAgents(context.Background()).Agents[0]
}

func TestDeliverStartedFirstTry(t *testing.T) {
	f := newFake()
	turn, err := f.client().Deliver(context.Background(), idleAgent(f), "hello")
	if err != nil || turn == nil || *turn != 10 || len(f.Sent) != 1 {
		t.Fatalf("turn %v err %v sent %d", turn, err, len(f.Sent))
	}
}

func TestDeliverBlockedAgentIsRefusedWithoutSending(t *testing.T) {
	f := newFake()
	agent := idleAgent(f)
	agent.Status = "blocked"
	_, err := f.client().Deliver(context.Background(), agent, "x")
	wantCode(t, err, protocol.CodeAgentBlocked)
	if len(f.Sent) != 0 {
		t.Fatal("prompt sent to a blocked agent")
	}
}

func TestDeliverRetriesOnceWhenSameTurnStaysIdle(t *testing.T) {
	f := newFake()
	f.Started = []bool{false, true}
	if _, err := f.client().Deliver(context.Background(), idleAgent(f), "x"); err != nil {
		t.Fatal(err)
	}
	if len(f.Sent) != 2 {
		t.Fatalf("sends = %d, want 2", len(f.Sent))
	}
}

func TestDeliverAcceptsAgentThatStartedAfterTheDelay(t *testing.T) {
	f := newFake()
	f.Started = []bool{false}
	c := f.client()
	c.Sleep = func(_ context.Context, _ time.Duration) { f.setAgent(0, func(a *fakeAgent) { a.Status = "working" }) }
	if _, err := c.Deliver(context.Background(), idleAgent(f), "x"); err != nil || len(f.Sent) != 1 {
		t.Fatalf("err %v sends %d", err, len(f.Sent))
	}
}

func TestDeliverAcceptsTurnAdvance(t *testing.T) {
	f := newFake()
	f.Started = []bool{false}
	c := f.client()
	c.Sleep = func(_ context.Context, _ time.Duration) { f.setAgent(0, func(a *fakeAgent) { a.Turn = 11 }) }
	if _, err := c.Deliver(context.Background(), idleAgent(f), "x"); err != nil || len(f.Sent) != 1 {
		t.Fatalf("err %v sends %d", err, len(f.Sent))
	}
}

func TestDeliverReportsAgentThatNeverStarts(t *testing.T) {
	f := newFake()
	f.Started = []bool{false, false}
	_, err := f.client().Deliver(context.Background(), idleAgent(f), "x")
	wantCode(t, err, protocol.CodeAgentNotStarted)
	if len(f.Sent) != 2 {
		t.Fatalf("sends = %d, want 2", len(f.Sent))
	}
}

func TestDeliverMapsSendFailures(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		code string
	}{
		{"exit 9", Output{Code: 9}, protocol.CodeAgentBlocked},
		{"blocked text", Output{Code: 1, Stderr: "agent is BLOCKED"}, protocol.CodeAgentBlocked},
		{"exit 3", Output{Code: 3}, protocol.CodeAgentNotFound},
		{"not_found text", Output{Code: 1, Stderr: "not_found"}, protocol.CodeAgentNotFound},
		{"other", Output{Code: 1, Stderr: "boom"}, protocol.CodeConnection},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake()
			f.SendError = &tc.out
			_, err := f.client().Deliver(context.Background(), idleAgent(f), "x")
			wantCode(t, err, tc.code)
		})
	}
}

func TestSummary(t *testing.T) {
	f := newFake()
	f.ReadText = "\x1b[32mgreen\x1b[0m line\r\n────\n\n> \n❯\none\ntwo\nthree\nfour\nfive\nsix\n\x1b]0;title\x07tail"
	got := f.client().Summary(context.Background(), "t5", testLabel)
	if got != "three\nfour\nfive\nsix\ntail" {
		t.Fatalf("summary = %q", got)
	}
	f.ReadText = strings.Repeat("x", 600)
	if got := f.client().Summary(context.Background(), "t5", testLabel); len(got) != 420 {
		t.Fatalf("length = %d", len(got))
	}
	f.ReadText = "keep\n│ >\u00a0 │\n─\v─\n\u3000\ufeff\nlast"
	if got := f.client().Summary(context.Background(), "t5", testLabel); got != "keep\nlast" {
		t.Fatalf("unicode whitespace lines must be dropped: %q", got)
	}
	f.ReadText = "───\n  \n"
	if got := f.client().Summary(context.Background(), "t5", testLabel); got != "" {
		t.Fatalf("decoration-only summary = %q", got)
	}
}

func TestStop(t *testing.T) {
	f := newFake()
	c := f.client()
	ctx := context.Background()
	f.setAgent(0, func(a *fakeAgent) { a.Status = "working"; a.Turn = 11 })
	if r, err := c.Stop(ctx, "t5", testLabel, ptr(10)); err != nil || r.Stopped || len(f.Interrupted) != 0 {
		t.Fatalf("other turn: %+v %v", r, err)
	}
	f.setAgent(0, func(a *fakeAgent) { a.Turn = 10 })
	f.Interrupt = "timeout"
	if r, err := c.Stop(ctx, "t5", testLabel, ptr(10)); err != nil || r.Stopped {
		t.Fatalf("timeout: %+v %v", r, err)
	}
	f.Interrupt = "stopped"
	f.ReadText = "kesildi"
	if r, err := c.Stop(ctx, "t5", testLabel, ptr(10)); err != nil || !r.Stopped || r.Summary != "kesildi" {
		t.Fatalf("stop: %+v %v", r, err)
	}
	f.setAgent(0, func(a *fakeAgent) { a.Status = "idle" })
	if r, err := c.Stop(ctx, "t5", testLabel, ptr(10)); err != nil || r.Stopped {
		t.Fatalf("idle agent: %+v %v", r, err)
	}
	f.Agents = append(f.Agents, fakeAgent{Address: "poco/t8", App: "omp", Status: "working", Turn: 3, Machine: "poco"})
	if r, err := c.Stop(ctx, "poco/t8", testLabel, ptr(3)); err != nil || !r.Stopped {
		t.Fatalf("remote stop: %+v %v", r, err)
	}
	_, err := c.Stop(ctx, "t99", testLabel, nil)
	wantCode(t, err, protocol.CodeAgentNotFound)
	f.Reachable = false
	_, err = c.Stop(ctx, "t5", testLabel, nil)
	wantCode(t, err, protocol.CodeConnection)
}

func TestStopMapsInterruptFailures(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		code string
	}{
		{"exit 3", Output{Code: 3}, protocol.CodeAgentNotFound},
		{"not_found text", Output{Code: 1, Stderr: "Error: NOT_FOUND"}, protocol.CodeAgentNotFound},
		{"other failure", Output{Code: 1, Stderr: "boom"}, protocol.CodeConnection},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake()
			f.setAgent(0, func(a *fakeAgent) { a.Status = "working" })
			f.InterruptError = &tc.out
			_, err := f.client().Stop(context.Background(), "t5", testLabel, ptr(10))
			wantCode(t, err, tc.code)
		})
	}
}

func TestFocusFallsBackToPaneFocus(t *testing.T) {
	f := newFake()
	if !f.client().Focus(context.Background(), "t5") || len(f.FocusCalls) != 2 || f.FocusCalls[1][1] != "agent.focus" {
		t.Fatalf("calls = %v", f.FocusCalls)
	}
	f = newFake()
	f.FocusFails = map[string]bool{"agent.focus": true}
	if !f.client().Focus(context.Background(), "t5") || f.FocusCalls[2][1] != "pane.focus" {
		t.Fatalf("calls = %v", f.FocusCalls)
	}
	f.FocusFails["pane.focus"] = true
	if f.client().Focus(context.Background(), "t5") {
		t.Fatal("focus reported success")
	}
}

func TestFinished(t *testing.T) {
	st := func(s string) *string { return &s }
	tests := []struct {
		name string
		term Terminal
		turn *int
		want bool
	}{
		{"done", Terminal{State: "live", Status: st("done")}, ptr(1), true},
		{"idle after turn advance", Terminal{State: "live", Status: st("idle"), Turn: ptr(2)}, ptr(1), true},
		{"idle same turn", Terminal{State: "live", Status: st("idle"), Turn: ptr(1)}, ptr(1), false},
		{"working", Terminal{State: "live", Status: st("working"), Turn: ptr(2)}, ptr(1), false},
		{"not live", Terminal{State: "gone", Status: st("done")}, ptr(1), false},
	}
	for _, tc := range tests {
		if got := Finished(tc.term, tc.turn); got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}
}
