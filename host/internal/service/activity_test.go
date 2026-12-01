package service

import (
	"testing"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
)

const queuePage = "https://a.io/p"

func (e *env) createLater() string {
	e.clock.advance(time.Second)
	return e.create(queuePage)
}

func (e *env) pinOf(id string) protocol.Pin {
	e.t.Helper()
	for _, p := range e.pins(queuePage).Pins {
		if p.ID == id {
			return p
		}
	}
	e.t.Fatalf("pin %s missing", id)
	return protocol.Pin{}
}

func TestStartedPinActivityFollowsTerminalState(t *testing.T) {
	e := newEnv(t)
	id := e.create(queuePage)
	if got := e.pinOf(id).Activity; got != protocol.ActivityWorking {
		t.Fatalf("working agent: %q", got)
	}
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "blocked" })
	if got := e.pinOf(id).Activity; got != protocol.ActivityBlocked {
		t.Fatalf("blocked agent: %q", got)
	}
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working"; t.Turn = 9 })
	if got := e.pinOf(id).Activity; got != protocol.ActivityQueued {
		t.Fatalf("turn behind target: %q", got)
	}
}

func TestActivityIsNeverStoredNorSetOnFinishedPins(t *testing.T) {
	e := newEnv(t)
	id := e.create(queuePage)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "blocked" })
	_ = e.pinOf(id)
	stored, err := e.st.Get(id)
	if err != nil || stored.Activity != "" {
		t.Fatalf("stored activity %q err %v", stored.Activity, err)
	}
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "done" })
	if got := e.pinOf(id); got.Status != protocol.StatusDone || got.Activity != "" {
		t.Fatalf("done pin = %+v", got)
	}
}

func TestSecondRequestOfAgentWaitsBehindTheFirst(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	if got := e.pinOf(first).Activity; got != protocol.ActivityWorking {
		t.Fatalf("first: %q", got)
	}
	if got := e.pinOf(second).Activity; got != protocol.ActivityQueued {
		t.Fatalf("second: %q", got)
	}
}

func label(id, sentence string) string { return "Fırça özeti " + id[:8] + ": " + sentence }

func (e *env) answerOf(id string) string {
	e.t.Helper()
	p := e.pinOf(id)
	if p.Status != protocol.StatusDone || p.Answer == nil {
		e.t.Fatalf("pin %s not done: %+v", id, p)
	}
	return *p.Answer
}

func TestAgentTurnEndClosesEveryQueuedRequestWithItsOwnSentence(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.ReadText = "● ilk iş\n  " + label(first, "birinci bitti") + "\n● ikinci iş\n  " + label(second, "ikinci bitti")
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "done"; t.Turn = 11 })
	got := e.pins(queuePage)
	if got.Counts != (protocol.Counts{Done: 2}) {
		t.Fatalf("counts = %+v", got.Counts)
	}
	if a, b := e.answerOf(first), e.answerOf(second); a != "birinci bitti" || b != "ikinci bitti" {
		t.Fatalf("answers %q %q", a, b)
	}
	if e.fake.Reads != 1 {
		t.Fatalf("hc read calls = %d, want 1", e.fake.Reads)
	}
}

func TestUnlabeledCloseGivesTailOnlyToTheNewestRequest(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.ReadText = "son satır"
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "done"; t.Turn = 11 })
	if a, b := e.answerOf(first), e.answerOf(second); a != "t5 tamamladı" || b != "son satır" {
		t.Fatalf("answers %q %q", a, b)
	}
}

func TestWorkingAgentClosesLabeledHeadAndPromotesTheNext(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.ReadText = "● iş\n  " + label(first, "birinci bitti")
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	if got := e.pins(queuePage); got.Counts != (protocol.Counts{Done: 1, Started: 1}) {
		t.Fatalf("counts = %+v", got.Counts)
	}
	if a := e.answerOf(first); a != "birinci bitti" {
		t.Fatalf("answer %q", a)
	}
	if got := e.pinOf(second); got.Status != protocol.StatusStarted || got.Activity != protocol.ActivityWorking {
		t.Fatalf("second = %+v", got)
	}
}

func TestWorkingAgentKeepsHeadWithoutItsLabel(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.ReadText = label(second, "başkasının") + "\n" + label(first, "<ne yaptığını anlatan tek cümle>")
	if got := e.pins(queuePage); got.Counts != (protocol.Counts{Started: 2}) {
		t.Fatalf("counts = %+v", got.Counts)
	}
	if e.fake.Reads != 1 {
		t.Fatalf("hc read calls = %d, want 1", e.fake.Reads)
	}
}

func TestWorkingAgentClosesASingleRequestOnItsLabel(t *testing.T) {
	e := newEnv(t)
	id := e.create(queuePage)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	if got := e.pinOf(id); got.Status != protocol.StatusStarted || got.Activity != protocol.ActivityWorking {
		t.Fatalf("before label = %+v", got)
	}
	e.fake.ReadText = "● iş\n  " + label(id, "tek iş bitti")
	if a := e.answerOf(id); a != "tek iş bitti" {
		t.Fatalf("answer %q", a)
	}
}

func TestStopOnlyInterruptsTheHeadRequest(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	r := e.call(protocol.TypeStopRequest, map[string]string{"id": second})
	if got := decodeInto[protocol.RequestStoppedPayload](t, r); got.Stopped || got.Status != protocol.StatusStarted || e.fake.Interrupts != 0 {
		t.Fatalf("queued stop = %+v interrupts %d", got, e.fake.Interrupts)
	}
	r = e.call(protocol.TypeStopRequest, map[string]string{"id": first})
	if got := decodeInto[protocol.RequestStoppedPayload](t, r); !got.Stopped || e.fake.Interrupts != 1 {
		t.Fatalf("head stop = %+v interrupts %d", got, e.fake.Interrupts)
	}
}

func (e *env) removePin(id string) {
	e.t.Helper()
	if r := e.call(protocol.TypeRemovePin, map[string]string{"id": id}); r.Type != protocol.TypePinRemoved {
		e.t.Fatalf("remove reply = %s %s", r.Type, r.Payload)
	}
}

func TestRemovedHeadStaysInTheQueueSoTheNextOneIsQueuedAndNotStoppable(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	e.removePin(first)
	if got := e.pinOf(second); got.Activity != protocol.ActivityQueued {
		t.Fatalf("second activity = %q", got.Activity)
	}
	r := e.call(protocol.TypeStopRequest, map[string]string{"id": second})
	if got := decodeInto[protocol.RequestStoppedPayload](t, r); got.Stopped || e.fake.Interrupts != 0 {
		t.Fatalf("stop = %+v interrupts %d", got, e.fake.Interrupts)
	}
}

func TestRemovedHeadClosesInvisiblyWithItsLabelAndPromotesTheNext(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.removePin(first)
	e.fake.ReadText = "● iş\n  " + label(first, "birinci bitti")
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	got := e.pins(queuePage)
	if len(got.Pins) != 1 || got.Pins[0].ID != second || got.Pins[0].Activity != protocol.ActivityWorking {
		t.Fatalf("pins = %+v", got.Pins)
	}
	stored, err := e.st.StartedRequests()
	if err != nil || len(stored) != 1 || stored[0].ID != second {
		t.Fatalf("started = %+v err %v", stored, err)
	}
}

func TestRemovedHeadClosesWhenTheAgentFinishes(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.removePin(first)
	e.fake.ReadText = "son satır"
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "done"; t.Turn = 11 })
	if got := e.pins(queuePage); got.Counts != (protocol.Counts{Done: 1}) {
		t.Fatalf("counts = %+v", got.Counts)
	}
	if e.answerOf(second) != "son satır" {
		t.Fatal("newest request must get the tail")
	}
	if left, err := e.st.StartedRequests(); err != nil || len(left) != 0 {
		t.Fatalf("started left = %+v err %v", left, err)
	}
}

func TestExpiredRemovedRequestLeavesTheQueue(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	e.removePin(first)
	e.clock.advance(store.Retention + time.Hour)
	if _, err := e.st.Sweep(); err != nil {
		t.Fatal(err)
	}
	if got := e.pinOf(second); got.Activity != protocol.ActivityWorking {
		t.Fatalf("second activity after retention = %q", got.Activity)
	}
}

func (e *env) sendAgain(page string) string {
	e.clock.advance(time.Second)
	return e.create(page)
}

func TestFinishedRemovedHeadDoesNotQueueTheNextRequest(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	e.removePin(first)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "idle"; t.Turn = 11 })
	e.clock.advance(time.Second)
	second := e.create(queuePage)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	if got := e.pinOf(second); got.Activity != protocol.ActivityWorking {
		t.Fatalf("second activity = %q", got.Activity)
	}
	r := e.call(protocol.TypeStopRequest, map[string]string{"id": second})
	if got := decodeInto[protocol.RequestStoppedPayload](t, r); !got.Stopped || e.fake.Interrupts != 1 {
		t.Fatalf("stop = %+v interrupts %d", got, e.fake.Interrupts)
	}
	if left, err := e.st.StartedRequests(); err != nil || len(left) != 0 {
		t.Fatalf("started left = %+v err %v", left, err)
	}
}

func TestFinishedHeadOnAnotherPageDoesNotQueueTheNextRequest(t *testing.T) {
	e := newEnv(t)
	other := "https://a.io/other"
	first := e.create(other)
	e.fake.ReadText = "başka çıktı"
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "idle"; t.Turn = 11 })
	second := e.sendAgain(queuePage)
	_ = first
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	if got := e.pinOf(second); got.Activity != protocol.ActivityWorking {
		t.Fatalf("second activity = %q", got.Activity)
	}
	r := e.call(protocol.TypeStopRequest, map[string]string{"id": second})
	if got := decodeInto[protocol.RequestStoppedPayload](t, r); !got.Stopped {
		t.Fatalf("stop = %+v", got)
	}
	if got := e.pins(other); got.Counts != (protocol.Counts{Done: 1}) || *got.Pins[0].Answer != "t5 tamamladı" {
		t.Fatalf("old page = %+v", got)
	}
}

func TestPassedTurnWhileAgentWorksNeverTakesTheScreenAsAnswer(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "idle"; t.Turn = 11 })
	second := e.createLater()
	e.fake.ReadText = "● B işi: login formunu düzenliyorum\n⎿  Edit form.tsx"
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	if got := e.pinOf(second); got.Activity != protocol.ActivityWorking {
		t.Fatalf("second = %+v", got)
	}
	if a := e.answerOf(first); a != "t5 tamamladı" {
		t.Fatalf("first answer = %q", a)
	}
	for _, lines := range e.fake.ReadLines {
		if lines == "18" {
			t.Fatalf("tail was read while the agent works: %v", e.fake.ReadLines)
		}
	}
}

func TestPassedTurnWhileAgentWorksStillUsesItsLabeledSentence(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "idle"; t.Turn = 11 })
	e.createLater()
	e.fake.ReadText = "● iş\n  " + label(first, "birinci bitti") + "\n● B işi"
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	e.pins(queuePage)
	if a := e.answerOf(first); a != "birinci bitti" {
		t.Fatalf("answer = %q", a)
	}
}

func TestFinishedAgentStillGivesTheTailToTheNewestOfTheGroup(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	second := e.createLater()
	e.fake.ReadText = "son satır"
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "done"; t.Turn = 11 })
	e.pins(queuePage)
	if a, b := e.answerOf(first), e.answerOf(second); a != "t5 tamamladı" || b != "son satır" {
		t.Fatalf("answers %q %q", a, b)
	}
}

func TestPassedTurnAndWorkingHeadShareOneDeepRead(t *testing.T) {
	e := newEnv(t)
	e.create(queuePage)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "idle"; t.Turn = 11 })
	head := e.createLater()
	e.createLater()
	e.fake.ReadText = "● iş\n  " + label(head, "ikinci bitti")
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	got := e.pins(queuePage)
	if got.Counts != (protocol.Counts{Done: 2, Started: 1}) {
		t.Fatalf("counts = %+v", got.Counts)
	}
	if e.fake.Reads != 1 || e.fake.ReadLines[0] != "400" {
		t.Fatalf("reads = %d %v, want one 400-line read", e.fake.Reads, e.fake.ReadLines)
	}
}

func TestRequestOfTheCurrentTurnIsNotClosedByTurnRule(t *testing.T) {
	e := newEnv(t)
	first := e.create(queuePage)
	e.fake.setTerminal(0, func(t *fakeTerminal) { t.Status = "working" })
	if got := e.pinOf(first); got.Status != protocol.StatusStarted || got.Activity != protocol.ActivityWorking {
		t.Fatalf("pin = %+v", got)
	}
}
