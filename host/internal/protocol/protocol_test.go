package protocol

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/acikyer/firca/host/internal/nativemsg"
)

func TestHandle(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantType string
		wantID   string
	}{
		{"ping", `{"type":"ping","id":"7"}`, TypePong, "7"},
		{"unknown type", `{"type":"nope","id":"8"}`, TypeError, "8"},
		{"missing type", `{"id":"9"}`, TypeError, "9"},
		{"malformed JSON", `{"type":`, TypeError, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Handle([]byte(tc.input), "1.2.3")
			if got.Type != tc.wantType || got.ID != tc.wantID {
				t.Fatalf("got %+v, want type %q id %q", got, tc.wantType, tc.wantID)
			}
		})
	}
}

func TestPongCarriesVersion(t *testing.T) {
	got := Handle([]byte(`{"type":"ping","id":"1"}`), "1.2.3")
	payload, ok := got.Payload.(PongPayload)
	if !ok || payload.Version != "1.2.3" {
		t.Fatalf("payload = %#v", got.Payload)
	}
}

func frames(t *testing.T, msgs ...string) io.Reader {
	t.Helper()
	var buf bytes.Buffer
	for _, m := range msgs {
		if err := nativemsg.Write(&buf, []byte(m)); err != nil {
			t.Fatal(err)
		}
	}
	return &buf
}

func TestServePingPongAndSurvivesBadInput(t *testing.T) {
	in := frames(t, `{"type":"bogus","id":"a"}`, `garbage`, `{"type":"ping","id":"b"}`)
	var out bytes.Buffer
	if err := Serve(in, &out, "dev"); err != nil {
		t.Fatal(err)
	}
	wantTypes := []string{TypeError, TypeError, TypePong}
	for i, want := range wantTypes {
		raw, err := nativemsg.Read(&out)
		if err != nil {
			t.Fatalf("response %d: %v", i, err)
		}
		var resp struct {
			Type    string `json:"type"`
			Payload struct {
				Version string `json:"version"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Type != want {
			t.Fatalf("response %d type = %q, want %q", i, resp.Type, want)
		}
		if want == TypePong && resp.Payload.Version != "dev" {
			t.Fatalf("version = %q", resp.Payload.Version)
		}
	}
	if _, err := nativemsg.Read(&out); !errors.Is(err, io.EOF) {
		t.Fatalf("extra output: %v", err)
	}
}

func TestServeReportsTruncatedInput(t *testing.T) {
	header := make([]byte, 4)
	binary.LittleEndian.PutUint32(header, 10)
	err := Serve(bytes.NewReader(append(header, 'x')), io.Discard, "dev")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error = %v, want unexpected EOF", err)
	}
}

func TestServeSurvivesOversizedType(t *testing.T) {
	huge := fmt.Sprintf(`{"type":%q,"id":"big"}`, strings.Repeat("x", nativemsg.MaxOutgoing))
	var in bytes.Buffer
	header := make([]byte, 4)
	binary.LittleEndian.PutUint32(header, uint32(len(huge))) //nolint:gosec // test payload is small enough
	in.Write(header)
	in.WriteString(huge)
	if _, err := io.Copy(&in, frames(t, `{"type":"ping","id":"after"}`)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Serve(&in, &out, "dev"); err != nil {
		t.Fatal(err)
	}
	want := []struct{ typ, id string }{{TypeError, "big"}, {TypePong, "after"}}
	for i, w := range want {
		raw, err := nativemsg.Read(&out)
		if err != nil {
			t.Fatalf("response %d: %v", i, err)
		}
		var resp Request
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Type != w.typ || resp.ID != w.id {
			t.Fatalf("response %d = %s/%s, want %s/%s", i, resp.Type, resp.ID, w.typ, w.id)
		}
	}
}

func TestTruncatedTypeInErrorMessage(t *testing.T) {
	got := Handle([]byte(fmt.Sprintf(`{"type":%q,"id":"1"}`, strings.Repeat("é", 500))), "dev")
	payload, ok := got.Payload.(ErrorPayload)
	if !ok || len(payload.Message) > 200 {
		t.Fatalf("payload = %#v", got.Payload)
	}
}

func TestEncodeResponseReplacesOversized(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		wantID string
	}{
		{"short id kept", "7", "7"},
		{"long id dropped", strings.Repeat("i", 300), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := Response{Type: TypePong, ID: tc.id, Payload: strings.Repeat("x", nativemsg.MaxOutgoing)}
			out, err := encodeResponse(resp)
			if err != nil {
				t.Fatal(err)
			}
			if len(out) > nativemsg.MaxOutgoing {
				t.Fatalf("output is %d bytes", len(out))
			}
			var got Request
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if got.Type != TypeError || got.ID != tc.wantID {
				t.Fatalf("got %s/%q, want error/%q", got.Type, got.ID, tc.wantID)
			}
		})
	}
}

func TestEncodeResponseKeepsFittingResponse(t *testing.T) {
	out, err := encodeResponse(Response{Type: TypePong, ID: "7", Payload: PongPayload{Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"pong","id":"7","payload":{"version":"1"}}`
	if string(out) != want {
		t.Fatalf("out = %s, want %s", out, want)
	}
}
