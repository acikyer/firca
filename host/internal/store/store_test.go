package store

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/validate"
)

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type fixture struct {
	t     *testing.T
	dir   string
	clock *testClock
	store *Store
	logs  *bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	clk := &testClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	logs := &bytes.Buffer{}
	dir := t.TempDir()
	st, err := Open(dir, clk.now, log.New(logs, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{t: t, dir: dir, clock: clk, store: st, logs: logs}
}

func (f *fixture) create() Record {
	f.t.Helper()
	file := protocol.File{Name: "a.png", Mime: "image/png", Data: []byte{1}}
	meta := protocol.RequestMeta{URL: "https://a.io/p"}
	rec, err := f.store.Create(meta, validate.Files{Screenshot: file, Crop: file})
	if err != nil {
		f.t.Fatal(err)
	}
	return rec
}

func (f *fixture) filesDirExists(id string) bool {
	f.t.Helper()
	_, err := os.Stat(filepath.Join(f.dir, "files", id))
	return err == nil
}

func (f *fixture) readData() data {
	f.t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.dir, "store.json"))
	if err != nil {
		f.t.Fatal(err)
	}
	var d data
	if err := json.Unmarshal(raw, &d); err != nil {
		f.t.Fatal(err)
	}
	return d
}

func (f *fixture) writeData(d data) {
	f.t.Helper()
	raw, err := json.Marshal(d)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "store.json"), raw, fileMode); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) setStatus(id string, status protocol.Status) {
	f.t.Helper()
	d := f.readData()
	for i := range d.Requests {
		if d.Requests[i].ID == id {
			d.Requests[i].Status = status
		}
	}
	f.writeData(d)
}

func (f *fixture) pinCount() int {
	f.t.Helper()
	pins, err := f.store.Pins("https://a.io/p")
	if err != nil {
		f.t.Fatal(err)
	}
	return len(pins)
}

func TestCreateRollsBackFilesWhenStoreCannotBeWritten(t *testing.T) {
	f := newFixture(t)
	if err := os.WriteFile(filepath.Join(f.dir, "store.json"), []byte("{broken"), fileMode); err != nil {
		t.Fatal(err)
	}
	file := protocol.File{Name: "a.png", Mime: "image/png", Data: []byte{1}}
	if _, err := f.store.Create(protocol.RequestMeta{}, validate.Files{Screenshot: file, Crop: file}); err == nil {
		t.Fatal("create succeeded on a corrupt store")
	}
	entries, err := os.ReadDir(filepath.Join(f.dir, "files"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("orphan directories left: %d", len(entries))
	}
}

func TestSchemaVersionMismatchIsRejected(t *testing.T) {
	f := newFixture(t)
	f.writeData(data{Version: schemaVersion + 1})
	if _, err := f.store.Pins("https://a.io/p"); err == nil || !strings.Contains(err.Error(), "schema version") {
		t.Fatalf("err = %v", err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "store.json"), []byte("{"), fileMode); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Pins("https://a.io/p"); err == nil {
		t.Fatal("corrupt store accepted")
	}
}

func TestRemoveRefreshesLastActivityOfArchivedRecord(t *testing.T) {
	f := newFixture(t)
	rec := f.create()
	f.clock.advance(23 * time.Hour)
	if err := f.store.Remove(rec.ID); err != nil {
		t.Fatal(err)
	}
	got := f.readData().Requests[0]
	if !got.Archived || got.LastActivity != f.clock.now().UnixMilli() || got.CreatedAt == got.LastActivity {
		t.Fatalf("archived record = %+v", got)
	}
	f.clock.advance(2 * time.Hour)
	if n, err := f.store.Sweep(); err != nil || n != 0 {
		t.Fatalf("archived record swept early: n=%d err=%v", n, err)
	}
	f.clock.advance(Retention - 2*time.Hour + time.Second)
	if n, err := f.store.Sweep(); err != nil || n != 1 {
		t.Fatalf("archived record kept: n=%d err=%v", n, err)
	}
}

func TestSweepNeverRemovesRunningRequests(t *testing.T) {
	f := newFixture(t)
	running, idle := f.create(), f.create()
	f.setStatus(running.ID, protocol.StatusStarted)
	f.clock.advance(Retention + time.Hour)
	n, err := f.store.Sweep()
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if !f.filesDirExists(running.ID) || f.filesDirExists(idle.ID) {
		t.Fatal("wrong files swept")
	}
	if got := f.readData().Requests; len(got) != 1 || got[0].ID != running.ID {
		t.Fatalf("records = %+v", got)
	}
}

func TestSweepKeepsRecordWhoseFilesCannotBeDeleted(t *testing.T) {
	f := newFixture(t)
	held, free := f.create(), f.create()
	release := holdAttachments(t, f.dir, held.ID)
	f.clock.advance(Retention + time.Hour)
	n, err := f.store.Sweep()
	if err == nil || n != 1 {
		t.Fatalf("n=%d err=%v, want one removal and a failure", n, err)
	}
	if f.pinCount() != 1 || !f.filesDirExists(held.ID) {
		t.Fatal("held record dropped while its files remain")
	}
	if got := f.readData().Requests; len(got) != 1 || got[0].ID != held.ID {
		t.Fatalf("records = %+v", got)
	}
	if f.filesDirExists(free.ID) {
		t.Fatal("deletable request kept its files")
	}
	release()
	if n, err := f.store.Sweep(); err != nil || n != 1 {
		t.Fatalf("retry: n=%d err=%v", n, err)
	}
	if f.filesDirExists(held.ID) || f.pinCount() != 0 {
		t.Fatal("retry left data behind")
	}
}

func TestSweepRemovesArchivedRunningRequestAfterRetention(t *testing.T) {
	f := newFixture(t)
	rec := f.create()
	f.setStatus(rec.ID, protocol.StatusStarted)
	if err := f.store.Remove(rec.ID); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(Retention + time.Hour)
	n, err := f.store.Sweep()
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if len(f.readData().Requests) != 0 || f.filesDirExists(rec.ID) {
		t.Fatal("archived started request survived the sweep")
	}
}

func TestRemoveAndClearDoneSurviveFileDeletionFailure(t *testing.T) {
	f := newFixture(t)
	removed, cleared := f.create(), f.create()
	f.setStatus(cleared.ID, protocol.StatusDone)
	releaseRemoved := holdAttachments(t, f.dir, removed.ID)
	releaseCleared := holdAttachments(t, f.dir, cleared.ID)
	defer releaseRemoved()
	defer releaseCleared()
	if err := f.store.Remove(removed.ID); err != nil {
		t.Fatalf("remove: %v", err)
	}
	n, err := f.store.ClearDone("https://a.io/p")
	if err != nil || n != 1 {
		t.Fatalf("clear: n=%d err=%v", n, err)
	}
	if got := strings.Count(f.logs.String(), "attachment cleanup failed"); got != 2 {
		t.Fatalf("logged %d failures: %q", got, f.logs.String())
	}
	if f.pinCount() != 0 {
		t.Fatal("pins still listed")
	}
}

func TestSweepRemovesOldOrphanDirectoriesOnly(t *testing.T) {
	f := newFixture(t)
	old, recent := filepath.Join(f.dir, "files", "old-orphan"), filepath.Join(f.dir, "files", "recent-orphan")
	for _, dir := range []string{old, recent} {
		if err := os.MkdirAll(filepath.Join(dir, "screenshot"), dirMode); err != nil {
			t.Fatal(err)
		}
	}
	stale := f.clock.now().Add(-(Retention + time.Hour))
	if err := os.Chtimes(old, stale, stale); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(recent, f.clock.now(), f.clock.now()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Sweep(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("old orphan kept")
	}
	if _, err := os.Stat(recent); err != nil {
		t.Fatalf("recent orphan removed: %v", err)
	}
}

func TestRunSweeperRemovesExpiredRequests(t *testing.T) {
	f := newFixture(t)
	rec := f.create()
	f.clock.advance(Retention + time.Hour)
	ctx, cancel := contextWithCancel(t)
	done := make(chan struct{})
	go func() {
		f.store.RunSweeper(ctx, 5*time.Millisecond, log.New(f.logs, "", 0))
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for f.pinCount() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("sweeper did not remove the expired request")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if f.filesDirExists(rec.ID) {
		t.Fatal("files kept")
	}
}

func TestPinsAreOrderedByCreationTimeThenID(t *testing.T) {
	f := newFixture(t)
	mk := func(id string, createdAt int64) Record {
		return Record{ID: id, Status: protocol.StatusPending, Meta: protocol.RequestMeta{URL: "https://a.io/p"}, CreatedAt: createdAt}
	}
	f.writeData(data{Version: schemaVersion, Requests: []Record{mk("c", 30), mk("b", 20), mk("z", 10), mk("a", 20)}})
	pins, err := f.store.Pins("https://a.io/p")
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, p := range pins {
		order = append(order, p.ID)
	}
	if got := strings.Join(order, ""); got != "zabc" {
		t.Fatalf("order = %s", got)
	}
}

func TestWriteFilesRemovesEverythingWhenALaterFileFails(t *testing.T) {
	f := newFixture(t)
	ok := protocol.File{Name: "a.png", Mime: "image/png", Data: []byte{1}}
	_, err := f.store.writeFiles("req", []pendingFile{{KindScreenshot, ok}, {"bad\x00kind", ok}})
	if err == nil {
		t.Fatal("write succeeded with an invalid directory name")
	}
	if f.filesDirExists("req") {
		t.Fatal("partial files left behind")
	}
}
