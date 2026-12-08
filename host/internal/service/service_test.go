package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/acikyer/firca/host/internal/herdr"
	"github.com/acikyer/firca/host/internal/nativemsg"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type env struct {
	t     *testing.T
	dir   string
	clock *clock
	fake  *fakeRunner
	st    *store.Store
	svc   *Service
}

func newEnv(t *testing.T) *env {
	t.Helper()
	fake := newFakeRunner()
	c := &clock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	dir := t.TempDir()
	st, err := store.Open(dir, c.now, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, dir: dir, clock: c, fake: fake, st: st, svc: New(st, herdr.NewClient(fake), "dev")}
}

type reply struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Payload json.RawMessage `json:"payload"`
}

func (e *env) call(typ string, payload any) reply {
	e.t.Helper()
	body, err := json.Marshal(map[string]any{"type": typ, "id": "1", "payload": payload})
	if err != nil {
		e.t.Fatal(err)
	}
	var in, out bytes.Buffer
	if err := nativemsg.Write(&in, body); err != nil {
		e.t.Fatal(err)
	}
	if err := protocol.Serve(&in, &out, e.svc.Handle); err != nil {
		e.t.Fatal(err)
	}
	raw, err := nativemsg.Read(&out)
	if err != nil {
		e.t.Fatal(err)
	}
	var r reply
	if err := json.Unmarshal(raw, &r); err != nil {
		e.t.Fatal(err)
	}
	return r
}

func (e *env) errorCode(r reply) string {
	e.t.Helper()
	if r.Type != protocol.TypeError {
		e.t.Fatalf("type = %s, want error", r.Type)
	}
	var p protocol.ErrorPayload
	if err := json.Unmarshal(r.Payload, &p); err != nil {
		e.t.Fatal(err)
	}
	return p.Code
}

func payload(url, note string) map[string]any {
	pos := map[string]any{
		"x": 1, "y": 1, "width": 10, "height": 10, "visible_x": 1, "visible_y": 1, "ratio_x": 0.5, "ratio_y": 0.5,
		"page_width": 1000, "page_height": 2000, "viewport_width": 1000, "viewport_height": 800, "device_pixel_ratio": 1,
	}
	png := map[string]any{"name": "s.png", "mime": "image/png", "data": []byte{1, 2, 3}}
	return map[string]any{
		"meta": map[string]any{
			"url": url, "title": "T", "note": note,
			"selector": map[string]any{"xpath": "/html", "tag": "html", "name": "html", "path": []string{"html"}, "position": pos},
			"viewport": map[string]any{"width": 1000, "height": 800, "device_pixel_ratio": 1, "scroll_x": 0, "scroll_y": 0},
		},
		"screenshot": png, "crop": png,
		"attachments": []any{map[string]any{"name": "n.txt", "mime": "text/plain", "data": []byte("hi")}},
	}
}

func decodeInto[T any](t *testing.T, r reply) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.Payload, &v); err != nil {
		t.Fatalf("payload %s: %v", r.Payload, err)
	}
	return v
}

func (e *env) create(url string) string {
	e.t.Helper()
	r := e.call(protocol.TypeCreateRequest, payload(url, "do it"))
	if r.Type != protocol.TypeRequestCreated {
		e.t.Fatalf("create reply = %s %s", r.Type, r.Payload)
	}
	created := decodeInto[protocol.RequestCreatedPayload](e.t, r)
	if created.Status != protocol.StatusStarted {
		e.t.Fatalf("status = %s", created.Status)
	}
	return created.ID
}

func (e *env) pins(url string) protocol.PinsPayload {
	e.t.Helper()
	return decodeInto[protocol.PinsPayload](e.t, e.call(protocol.TypeListPins, map[string]string{"url": url}))
}

func (e *env) setStatus(id string, status protocol.Status) {
	e.t.Helper()
	path := filepath.Join(e.dir, "store.json")
	raw, err := os.ReadFile(path) //nolint:gosec // path is built from a test temp dir
	if err != nil {
		e.t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		e.t.Fatal(err)
	}
	for _, r := range doc["requests"].([]any) {
		if rec := r.(map[string]any); rec["id"] == id {
			rec["status"] = string(status)
		}
	}
	if raw, err = json.Marshal(doc); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) fileCount(id string) int {
	e.t.Helper()
	n := 0
	err := filepath.WalkDir(filepath.Join(e.dir, "files", id), func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		e.t.Fatal(err)
	}
	return n
}

func TestCreateThenListPins(t *testing.T) {
	e := newEnv(t)
	id := e.create("https://a.io/p?x=1#top")
	e.create("https://a.io/other")
	got := e.pins("https://a.io/p?y=2")
	if len(got.Pins) != 1 || got.Pins[0].ID != id || got.Pins[0].Status != protocol.StatusStarted {
		t.Fatalf("pins = %+v", got)
	}
	if got.Counts != (protocol.Counts{Started: 1}) {
		t.Fatalf("counts = %+v", got.Counts)
	}
	if n := e.fileCount(id); n != 3 {
		t.Fatalf("files on disk = %d, want 3", n)
	}
	if empty := e.pins("https://a.io/none"); empty.Pins == nil || len(empty.Pins) != 0 {
		t.Fatalf("empty pins = %#v", empty.Pins)
	}
}

func TestPinsKeepCreationOrder(t *testing.T) {
	e := newEnv(t)
	first := e.create("https://a.io/p")
	e.clock.advance(time.Second)
	second := e.create("https://a.io/p")
	got := e.pins("https://a.io/p")
	if got.Pins[0].ID != first || got.Pins[1].ID != second {
		t.Fatalf("order = %s, %s", got.Pins[0].ID, got.Pins[1].ID)
	}
}

func TestRemovePinArchivesAndDeletesFiles(t *testing.T) {
	e := newEnv(t)
	id := e.create("https://a.io/p")
	r := e.call(protocol.TypeRemovePin, map[string]string{"id": id})
	if r.Type != protocol.TypePinRemoved {
		t.Fatalf("reply = %s %s", r.Type, r.Payload)
	}
	if len(e.pins("https://a.io/p").Pins) != 0 {
		t.Fatal("pin still listed")
	}
	if n := e.fileCount(id); n != 0 {
		t.Fatalf("files left = %d", n)
	}
	if code := e.errorCode(e.call(protocol.TypeRemovePin, map[string]string{"id": "missing"})); code != protocol.CodeNotFound {
		t.Fatalf("code = %s", code)
	}
}

func TestClearDoneOnlyArchivesDonePinsOfThePage(t *testing.T) {
	e := newEnv(t)
	doneID := e.create("https://a.io/p")
	pendingID := e.create("https://a.io/p")
	otherID := e.create("https://a.io/q")
	for _, id := range []string{doneID, otherID} {
		e.setStatus(id, protocol.StatusDone)
	}
	r := e.call(protocol.TypeClearDone, map[string]string{"url": "https://a.io/p#x"})
	if got := decodeInto[protocol.DoneClearedPayload](t, r); got.Cleared != 1 {
		t.Fatalf("cleared = %d", got.Cleared)
	}
	pins := e.pins("https://a.io/p")
	if len(pins.Pins) != 1 || pins.Pins[0].ID != pendingID {
		t.Fatalf("pins = %+v", pins)
	}
	if len(e.pins("https://a.io/q").Pins) != 1 {
		t.Fatal("other page lost its done pin")
	}
	if e.fileCount(doneID) != 0 || e.fileCount(otherID) == 0 {
		t.Fatal("wrong files deleted")
	}
}

func TestCountsSeparateStates(t *testing.T) {
	e := newEnv(t)
	e.create("https://a.io/p")
	done := e.create("https://a.io/p")
	pending := e.create("https://a.io/p")
	e.setStatus(pending, protocol.StatusPending)
	e.setStatus(done, protocol.StatusDone)
	if got := e.pins("https://a.io/p").Counts; got != (protocol.Counts{Pending: 1, Started: 1, Done: 1}) {
		t.Fatalf("counts = %+v", got)
	}
}

func TestRules(t *testing.T) {
	e := newEnv(t)
	save := func(in map[string]string) protocol.SiteRule {
		r := e.call(protocol.TypeSaveRule, in)
		if r.Type != protocol.TypeRuleSaved {
			t.Fatalf("reply = %s %s", r.Type, r.Payload)
		}
		return decodeInto[protocol.RuleSavedPayload](t, r).Rule
	}
	first := save(map[string]string{"pattern": "https://a.io/*", "agent": "x"})
	e.clock.advance(time.Second)
	second := save(map[string]string{"pattern": "https://b.io/*", "space": "s"})
	e.clock.advance(time.Second)
	again := save(map[string]string{"pattern": "https://a.io/*", "folder": "/work"})
	if again.ID != first.ID || again.Agent != nil || again.Folder == nil || *again.Folder != "/work" {
		t.Fatalf("update = %+v (first %+v)", again, first)
	}
	rules := decodeInto[protocol.RulesPayload](t, e.call(protocol.TypeListRules, nil)).Rules
	if len(rules) != 2 || rules[0].ID != first.ID || rules[1].ID != second.ID {
		t.Fatalf("rules = %+v", rules)
	}
	if code := e.errorCode(e.call(protocol.TypeSaveRule, map[string]string{"pattern": "p"})); code != protocol.CodeInvalid {
		t.Fatalf("code = %s", code)
	}
	if r := e.call(protocol.TypeDeleteRule, map[string]string{"id": first.ID}); r.Type != protocol.TypeRuleDeleted {
		t.Fatalf("delete = %s", r.Type)
	}
	if code := e.errorCode(e.call(protocol.TypeDeleteRule, map[string]string{"id": first.ID})); code != protocol.CodeNotFound {
		t.Fatalf("code = %s", code)
	}
}

func TestSweepRemovesRecordsAfterRetentionOfInactivity(t *testing.T) {
	e := newEnv(t)
	old := e.create("https://a.io/p")
	e.setStatus(old, protocol.StatusDone)
	e.clock.advance(store.Retention - time.Hour)
	fresh := e.create("https://a.io/p")
	e.clock.advance(time.Hour + time.Second)
	n, err := e.st.Sweep()
	if err != nil || n != 1 {
		t.Fatalf("swept %d, err %v", n, err)
	}
	pins := e.pins("https://a.io/p")
	if len(pins.Pins) != 1 || pins.Pins[0].ID != fresh {
		t.Fatalf("pins = %+v", pins)
	}
	if e.fileCount(old) != 0 || e.fileCount(fresh) == 0 {
		t.Fatal("wrong files swept")
	}
}

func TestSweepKeepsRecordAtExactlyTheLimit(t *testing.T) {
	e := newEnv(t)
	e.setStatus(e.create("https://a.io/p"), protocol.StatusDone)
	e.clock.advance(store.Retention)
	if n, err := e.st.Sweep(); err != nil || n != 0 {
		t.Fatalf("swept %d, err %v", n, err)
	}
}

func TestBoundaryViolationsAreRejected(t *testing.T) {
	e := newEnv(t)
	long := make([]byte, 2001)
	for i := range long {
		long[i] = 'a'
	}
	if code := e.errorCode(e.call(protocol.TypeCreateRequest, payload("https://a.io/", string(long)))); code != protocol.CodeInvalid {
		t.Fatalf("note code = %s", code)
	}
	big := payload("https://a.io/", "n")
	big["screenshot"] = map[string]any{"name": "s", "mime": "image/png", "data": make([]byte, 8<<20+1)}
	body, err := json.Marshal(map[string]any{"type": protocol.TypeCreateRequest, "id": "1", "payload": big})
	if err != nil {
		t.Fatal(err)
	}
	resp := e.svc.Handle(body)
	if code := resp.Payload.(protocol.ErrorPayload).Code; code != protocol.CodeTooLarge {
		t.Fatalf("size code = %s", code)
	}
	if code := e.errorCode(e.call(protocol.TypeListPins, map[string]string{"url": "ftp://x"})); code != protocol.CodeInvalid {
		t.Fatalf("url code = %s", code)
	}
	if code := e.errorCode(e.call(protocol.TypeListPins, "not an object")); code != protocol.CodeInvalid {
		t.Fatalf("payload code = %s", code)
	}
	if n := len(e.pins("https://a.io/").Pins); n != 0 {
		t.Fatalf("rejected requests were stored: %d", n)
	}
}

func TestConcurrentWritersFromSeparateProcessesLoseNothing(t *testing.T) {
	e := newEnv(t)
	const writers, each = 4, 6
	var wg sync.WaitGroup
	errs := make(chan error, writers*each)
	for w := 0; w < writers; w++ {
		st, err := store.Open(e.dir, e.clock.now, nil)
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc := New(st, herdr.NewClient(newFakeRunner()), "dev")
			for i := 0; i < each; i++ {
				body, err := json.Marshal(map[string]any{"type": protocol.TypeCreateRequest, "id": "x", "payload": payload("https://a.io/p", "n")})
				if err != nil {
					errs <- err
					return
				}
				if r := svc.Handle(body); r.Type != protocol.TypeRequestCreated {
					errs <- fmt.Errorf("reply %+v", r)
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if n := len(e.pins("https://a.io/p").Pins); n != writers*each {
		t.Fatalf("records = %d, want %d", n, writers*each)
	}
}

func TestPingAndUnknownType(t *testing.T) {
	e := newEnv(t)
	if r := e.call(protocol.TypePing, nil); r.Type != protocol.TypePong {
		t.Fatalf("ping = %s", r.Type)
	}
	if code := e.errorCode(e.call("nope", nil)); code != protocol.CodeInvalid {
		t.Fatalf("code = %s", code)
	}
	if r := e.svc.Handle([]byte("{")); r.Type != protocol.TypeError {
		t.Fatalf("garbage = %s", r.Type)
	}
}
