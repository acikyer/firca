package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/store"
	"github.com/acikyer/firca/host/internal/validate"
)

const pinPage = "https://a.io/p"

func bigPin(index int, fill string) store.Record {
	sel := protocol.Selector{
		CSS: strPtr(strings.Repeat(fill, 500)), XPath: strings.Repeat(fill, 2000), Text: strPtr(strings.Repeat(fill, 80)),
		Tag: strings.Repeat(fill, 40), Name: strings.Repeat(fill, 120), Path: []string{strings.Repeat(fill, 80), strings.Repeat(fill, 80), strings.Repeat(fill, 80), strings.Repeat(fill, 80)},
	}
	items := make([]protocol.ExtraItem, validate.MaxExtraItems)
	for i := range items {
		items[i] = protocol.ExtraItem{Note: strings.Repeat(fill, validate.MaxNote), Selector: sel}
	}
	return store.Record{
		ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", index), Status: protocol.StatusPending,
		Meta:      protocol.RequestMeta{URL: pinPage, Note: strings.Repeat(fill, validate.MaxNote), Selector: sel, ExtraItems: items},
		CreatedAt: int64(1000 + index), LastActivity: 1 << 60,
	}
}

func strPtr(s string) *string { return &s }

func (e *env) seed(records []store.Record) {
	e.t.Helper()
	raw, err := json.Marshal(map[string]any{"version": 1, "requests": records, "rules": []any{}})
	if err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.dir, "store.json"), raw, 0o600); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) pinsPage(cursor string) (protocol.PinsPayload, int) {
	e.t.Helper()
	r := e.call(protocol.TypeListPins, map[string]string{"url": pinPage, "cursor": cursor})
	if r.Type != protocol.TypePins {
		e.t.Fatalf("reply = %s %s", r.Type, r.Payload)
	}
	return decodeInto[protocol.PinsPayload](e.t, r), len(r.Payload)
}

// worstCasePin is a finished pin with every variable-length field at its limit.
func worstCasePin(fill string) store.Record {
	rec := bigPin(1, fill)
	rec.Status = protocol.StatusDone
	rec.Agent = strPtr(strings.Repeat(fill, validate.MaxAgentLen))
	rec.AgentApp = strPtr(strings.Repeat(fill, validate.MaxAgentLen))
	rec.Answer = strPtr(strings.Repeat(fill, 8000))
	return rec
}

func TestWorstCaseSinglePinFitsTheFrame(t *testing.T) {
	for _, fill := range []string{"\u0001", "<", "\U0001F600"} {
		pin := toPin(worstCasePin(fill))
		raw, err := json.Marshal(pin)
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) >= pageBudget {
			t.Fatalf("a single pin of %q needs %d bytes, budget %d", fill, len(raw), pageBudget)
		}
	}
}

func TestListPinsPagesStayUnderTheFrameLimitAndCoverEveryPin(t *testing.T) {
	e := newEnv(t)
	const total = 40
	records := make([]store.Record, total)
	for i := range records {
		records[i] = bigPin(i, "\u0001")
	}
	e.seed(records)
	var seen []string
	cursor, pages := "", 0
	for {
		page, size := e.pinsPage(cursor)
		pages++
		if size > pageBudget {
			t.Fatalf("page %d payload is %d bytes, budget %d", pages, size, pageBudget)
		}
		if len(page.Pins) == 0 {
			t.Fatalf("page %d carries no pin", pages)
		}
		if page.Counts.Pending != total {
			t.Fatalf("page %d counts = %+v, want every pin counted", pages, page.Counts)
		}
		for _, p := range page.Pins {
			seen = append(seen, p.ID)
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if pages < 2 || len(seen) != total {
		t.Fatalf("pages = %d, pins = %d", pages, len(seen))
	}
	for i, id := range seen {
		if id != records[i].ID {
			t.Fatalf("pin %d = %s, want %s", i, id, records[i].ID)
		}
	}
}

func TestListPinsSmallPageHasNoNextCursor(t *testing.T) {
	e := newEnv(t)
	e.create(pinPage)
	e.create(pinPage)
	page, _ := e.pinsPage("")
	if len(page.Pins) != 2 || page.NextCursor != "" {
		t.Fatalf("page = %+v", page)
	}
	if after, _ := e.pinsPage("9999999999999:zzz"); len(after.Pins) != 0 || after.NextCursor != "" {
		t.Fatalf("page past the end = %+v", after)
	}
}

func TestListPinsRejectsMalformedCursor(t *testing.T) {
	e := newEnv(t)
	for _, cursor := range []string{"nocolon", "x:id", "5:"} {
		r := e.call(protocol.TypeListPins, map[string]string{"url": pinPage, "cursor": cursor})
		if code := e.errorCode(r); code != protocol.CodeInvalid {
			t.Fatalf("cursor %q code = %s", cursor, code)
		}
	}
}

func TestCreateRequestMissingFieldsIsInvalid(t *testing.T) {
	cases := map[string]func(p map[string]any){
		"scroll_x": func(p map[string]any) { delete(p["meta"].(map[string]any)["viewport"].(map[string]any), "scroll_x") },
		"position": func(p map[string]any) {
			p["meta"].(map[string]any)["selector"].(map[string]any)["position"] = map[string]any{}
		},
		"empty css":  func(p map[string]any) { p["meta"].(map[string]any)["selector"].(map[string]any)["css"] = "" },
		"empty text": func(p map[string]any) { p["meta"].(map[string]any)["selector"].(map[string]any)["text"] = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			p := payload(pinPage, "n")
			mutate(p)
			if code := e.errorCode(e.call(protocol.TypeCreateRequest, p)); code != protocol.CodeInvalid {
				t.Fatalf("code = %s", code)
			}
		})
	}
}

func TestPageCarriesAtLeastOnePinEvenOverBudget(t *testing.T) {
	records := []store.Record{bigPin(1, "a"), bigPin(2, "a")}
	pins, next, err := pageOfPins("1", protocol.PinsPayload{}, records, nil, 1)
	if err != nil || len(pins) != 1 || next == "" {
		t.Fatalf("pins=%d next=%q err=%v", len(pins), next, err)
	}
	rest, end, err := pageOfPins("1", protocol.PinsPayload{}, records, &position{createdAt: records[0].CreatedAt, id: records[0].ID}, 1)
	if err != nil || len(rest) != 1 || end != "" || rest[0].ID != records[1].ID {
		t.Fatalf("rest=%d end=%q err=%v", len(rest), end, err)
	}
}
