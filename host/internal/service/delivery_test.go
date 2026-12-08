package service

import (
	"strings"
	"testing"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
)

func TestCreateDeliversPromptToChosenAgent(t *testing.T) {
	e := newEnv(t)
	r := e.call(protocol.TypeCreateRequest, payload("https://a.io/p", "Düğmeyi düzelt"))
	got := decodeInto[protocol.RequestCreatedPayload](t, r)
	if got.Status != protocol.StatusStarted || got.Agent == nil || *got.Agent != "t5" || got.AgentApp == nil || *got.AgentApp != "omp" {
		t.Fatalf("payload = %+v", got)
	}
	sent := e.fake.sent()
	if len(sent) != 1 {
		t.Fatalf("sends = %d", len(sent))
	}
	target, text := splitSent(sent[0])
	if target != "t5" || !strings.Contains(text, "Düğmeyi düzelt") || !strings.Contains(text, ".png") || !strings.Contains(text, "(Fırça istek kimliği: "+got.ID+")") {
		t.Fatalf("target %q text %q", target, text)
	}
}

func TestCreateFallsBackToClipboardPromptWhenHerdrIsUnreachable(t *testing.T) {
	e := newEnv(t)
	e.fake.Reachable = false
	got := decodeInto[protocol.RequestCreatedPayload](t, e.call(protocol.TypeCreateRequest, payload("https://a.io/p", "n")))
	if got.Status != protocol.StatusUndelivered || got.Agent != nil || !strings.Contains(got.Prompt, "[Fırça] Chrome'dan") {
		t.Fatalf("payload = %+v", got)
	}
	if !strings.Contains(got.Prompt, "files") {
		t.Fatalf("prompt lacks real file paths: %s", got.Prompt)
	}
	pins := e.pins("https://a.io/p")
	if len(pins.Pins) != 1 || pins.Pins[0].Status != protocol.StatusUndelivered || pins.Counts.Pending != 1 {
		t.Fatalf("pins = %+v", pins)
	}
	if e.fileCount(got.ID) != 3 {
		t.Fatal("files of an undelivered request must stay")
	}
}

func TestCreateRollsBackOnDeliveryFailures(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(e *env, p map[string]any)
		code   string
		nSends int
	}{
		{"blocked", func(e *env, _ map[string]any) { e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "blocked" }) }, protocol.CodeAgentBlocked, 0},
		{"no agent", func(e *env, _ map[string]any) { e.fake.Terminals = nil }, protocol.CodeNoAgent, 0},
		{"explicit missing", func(_ *env, p map[string]any) { p["meta"].(map[string]any)["target_agent"] = "t99" }, protocol.CodeAgentNotFound, 0},
		{"never starts", func(e *env, _ map[string]any) { e.fake.Started = []bool{false, false} }, protocol.CodeAgentNotStarted, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			p := payload("https://a.io/p", "n")
			tc.setup(e, p)
			if code := e.errorCode(e.call(protocol.TypeCreateRequest, p)); code != tc.code {
				t.Fatalf("code = %s, want %s", code, tc.code)
			}
			if n := len(e.pins("https://a.io/p").Pins); n != 0 {
				t.Fatalf("record kept after failure: %d", n)
			}
			if e.fileCount("") != 0 {
				t.Fatal("files kept after failure")
			}
			if n := len(e.fake.sent()); n != tc.nSends {
				t.Fatalf("sends = %d, want %d", n, tc.nSends)
			}
		})
	}
}

func TestListPinsFinishesStartedRequestsAndKeepsTheirFilesUntilSweep(t *testing.T) {
	e := newEnv(t)
	id := e.create("https://a.io/p")
	e.fake.ReadText = "özet satırı"
	if got := e.pins("https://a.io/p"); got.Counts.Started != 1 {
		t.Fatalf("still working agent was touched: %+v", got.Counts)
	}
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Turn = 11 })
	got := e.pins("https://a.io/p")
	if got.Counts != (protocol.Counts{Done: 1}) || got.Pins[0].Answer == nil || *got.Pins[0].Answer != "özet satırı" {
		t.Fatalf("pins = %+v", got)
	}
	if e.fileCount(id) == 0 {
		t.Fatal("files of a finished request must remain until retention sweep")
	}
}

func TestSecondRequestToSameAgentUsesCompactPrompt(t *testing.T) {
	e := newEnv(t)
	e.create("https://a.io/p")
	_, firstPrompt := splitSent(e.fake.sent()[0])
	if !strings.Contains(firstPrompt, "Kapsam ve kesinlik:") {
		t.Fatalf("first prompt should contain full rules:\n%s", firstPrompt)
	}
	e.create("https://a.io/p")
	_, secondPrompt := splitSent(e.fake.sent()[1])
	if strings.Contains(secondPrompt, "Kapsam ve kesinlik:") {
		t.Fatalf("second prompt to same agent should be compact:\n%s", secondPrompt)
	}
	if !strings.Contains(secondPrompt, "[Fırça] Yeni not:") {
		t.Fatalf("second prompt missing compact header:\n%s", secondPrompt)
	}
}

func TestFinishedAgentClosesItsRequestsOnOtherPagesToo(t *testing.T) {
	e := newEnv(t)
	id := e.create("https://a.io/p")
	e.clock.advance(time.Second)
	other := e.create("https://a.io/q")
	e.fake.ReadText = "özet satırı"
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Turn = 11 })
	if got := e.pins("https://a.io/p"); got.Counts != (protocol.Counts{Done: 1}) || *got.Pins[0].Answer != "t5 tamamladı" {
		t.Fatalf("older request: %+v", got)
	}
	if got := e.pins("https://a.io/q"); got.Counts != (protocol.Counts{Done: 1}) || *got.Pins[0].Answer != "özet satırı" {
		t.Fatalf("newest request: %+v", got)
	}
	if e.fileCount(id) == 0 || e.fileCount(other) == 0 {
		t.Fatal("files of finished requests must remain until retention sweep")
	}
}

func TestFinishedRequestWithoutOutputGetsDefaultAnswer(t *testing.T) {
	e := newEnv(t)
	e.create("https://a.io/p")
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "done" })
	got := e.pins("https://a.io/p")
	if a := got.Pins[0].Answer; a == nil || *a != "t5 tamamladı" {
		t.Fatalf("answer = %v", a)
	}
}

func TestStopRequest(t *testing.T) {
	e := newEnv(t)
	id := e.create("https://a.io/p")
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working"; t.Turn = 11 })
	r := e.call(protocol.TypeStopRequest, map[string]string{"id": id})
	if got := decodeInto[protocol.RequestStoppedPayload](t, r); got.Stopped || got.Status != protocol.StatusStarted {
		t.Fatalf("other turn stopped: %+v", got)
	}
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Turn = 10 })
	e.fake.Outcome = "timeout"
	if got := decodeInto[protocol.RequestStoppedPayload](t, e.call(protocol.TypeStopRequest, map[string]string{"id": id})); got.Stopped {
		t.Fatalf("timeout counted as stopped: %+v", got)
	}
	e.fake.Outcome = "stopped"
	e.fake.ReadText = "kesildi"
	got := decodeInto[protocol.RequestStoppedPayload](t, e.call(protocol.TypeStopRequest, map[string]string{"id": id}))
	if !got.Stopped || got.Status != protocol.StatusDone {
		t.Fatalf("stop = %+v", got)
	}
	pins := e.pins("https://a.io/p")
	if a := pins.Pins[0].Answer; a == nil || *a != "kesildi" || e.fileCount(id) == 0 {
		t.Fatalf("answer %v files %d", a, e.fileCount(id))
	}
	again := decodeInto[protocol.RequestStoppedPayload](t, e.call(protocol.TypeStopRequest, map[string]string{"id": id}))
	if again.Stopped || again.Status != protocol.StatusDone {
		t.Fatalf("second stop = %+v", again)
	}
	if code := e.errorCode(e.call(protocol.TypeStopRequest, map[string]string{"id": "missing"})); code != protocol.CodeNotFound {
		t.Fatalf("code = %s", code)
	}
}

func TestStopWithoutSummaryUsesDefaultAnswer(t *testing.T) {
	e := newEnv(t)
	id := e.create("https://a.io/p")
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	e.call(protocol.TypeStopRequest, map[string]string{"id": id})
	if a := e.pins("https://a.io/p").Pins[0].Answer; a == nil || *a != "t5 durduruldu" {
		t.Fatalf("answer = %v", a)
	}
}

func TestListAgentsAndFocus(t *testing.T) {
	e := newEnv(t)
	got := decodeInto[protocol.AgentsPayload](t, e.call(protocol.TypeListAgents, nil))
	if len(got.Agents) != 1 || got.Agents[0].Address != "t5" || got.Focused == nil || *got.Focused != "t5" {
		t.Fatalf("agents = %+v", got)
	}
	if r := e.call(protocol.TypeFocusAgent, map[string]string{"agent": "t5"}); r.Type != protocol.TypeAgentFocused {
		t.Fatalf("focus = %s", r.Type)
	}
	if code := e.errorCode(e.call(protocol.TypeFocusAgent, map[string]string{"agent": "  "})); code != protocol.CodeInvalid {
		t.Fatalf("code = %s", code)
	}
	e.fake.Reachable = false
	if code := e.errorCode(e.call(protocol.TypeListAgents, nil)); code != protocol.CodeConnection {
		t.Fatalf("code = %s", code)
	}
	if code := e.errorCode(e.call(protocol.TypeFocusAgent, map[string]string{"agent": "t5"})); code != protocol.CodeConnection {
		t.Fatalf("code = %s", code)
	}
}

func TestListPinsFillsMissingAgentAppFromLiveListWithoutWritingIt(t *testing.T) {
	e := newEnv(t)
	e.fake.NoApp = true
	id := e.create("https://a.io/p")
	e.fake.NoApp = false
	before := e.fake.AppLists
	pins := e.pins("https://a.io/p").Pins
	if len(pins) != 1 || pins[0].AgentApp == nil || *pins[0].AgentApp != "omp" {
		t.Fatalf("pins = %+v", pins)
	}
	if e.fake.AppLists != before+1 {
		t.Fatalf("herdr-app ls calls = %d, want one per page", e.fake.AppLists-before)
	}
	rec, err := e.st.Get(id)
	if err != nil || rec.AgentApp != nil {
		t.Fatalf("stored record changed: %+v %v", rec, err)
	}
}

func TestListPinsStillAnswersWhenHerdrIsUnreachableForMissingAgentApp(t *testing.T) {
	e := newEnv(t)
	e.fake.NoApp = true
	e.create("https://a.io/p")
	e.fake.Reachable = false
	pins := e.pins("https://a.io/p").Pins
	if len(pins) != 1 || pins[0].AgentApp != nil {
		t.Fatalf("pins = %+v", pins)
	}
}

func TestListPinsSkipsLiveListWhenEveryAgentAppIsKnown(t *testing.T) {
	e := newEnv(t)
	e.create("https://a.io/p")
	before := e.fake.AppLists
	e.pins("https://a.io/p")
	if e.fake.AppLists != before {
		t.Fatalf("herdr-app ls called %d times for pins that need no lookup", e.fake.AppLists-before)
	}
}

func TestPromptNamesAnAttachmentWithoutUsableNameEk(t *testing.T) {
	e := newEnv(t)
	p := payload("https://a.io/p", "n")
	p["attachments"] = []any{map[string]any{"name": "ö", "mime": "text/plain", "data": []byte("hi")}}
	if r := e.call(protocol.TypeCreateRequest, p); r.Type != protocol.TypeRequestCreated {
		t.Fatalf("reply = %s %s", r.Type, r.Payload)
	}
	_, text := splitSent(e.fake.sent()[0])
	if !strings.Contains(text, "- Ek (ek, text/plain): ") {
		t.Fatalf("prompt = %q", text)
	}
}

func TestCreateFallsBackToClipboardWhenDeliveryExceedsTheTimeout(t *testing.T) {
	e := newEnv(t)
	e.svc.deliveryTimeout = 50 * time.Millisecond
	e.fake.BlockSend = true
	start := time.Now()
	got := decodeInto[protocol.RequestCreatedPayload](t, e.call(protocol.TypeCreateRequest, payload("https://a.io/p", "n")))
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("delivery ran %v past the timeout", elapsed)
	}
	if got.Status != protocol.StatusUndelivered || got.Agent != nil || got.Prompt == "" {
		t.Fatalf("payload = %+v", got)
	}
	pins := e.pins("https://a.io/p")
	if len(pins.Pins) != 1 || pins.Pins[0].Status != protocol.StatusUndelivered {
		t.Fatalf("pins = %+v", pins)
	}
}

func TestDeliveryTimeoutLeavesTheExtensionAMargin(t *testing.T) {
	if DeliveryTimeout != 50*time.Second {
		t.Fatalf("DeliveryTimeout = %v", DeliveryTimeout)
	}
}
