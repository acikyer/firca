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

func echoHandler(raw []byte) Response {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return ErrorResponse("", CodeInvalid, "bad")
	}
	if req.Type == TypePing {
		return Response{Type: TypePong, ID: req.ID, Payload: PongPayload{Version: "dev"}}
	}
	return ErrorResponse(req.ID, CodeInvalid, "unknown")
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
	if err := Serve(in, &out, echoHandler); err != nil {
		t.Fatal(err)
	}
	wantTypes := []string{TypeError, TypeError, TypePong}
	for i, want := range wantTypes {
		raw, err := nativemsg.Read(&out)
		if err != nil {
			t.Fatalf("response %d: %v", i, err)
		}
		var resp Request
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Type != want {
			t.Fatalf("response %d type = %q, want %q", i, resp.Type, want)
		}
	}
	if _, err := nativemsg.Read(&out); !errors.Is(err, io.EOF) {
		t.Fatalf("extra output: %v", err)
	}
}

func TestServeReportsTruncatedInput(t *testing.T) {
	header := make([]byte, 4)
	binary.LittleEndian.PutUint32(header, 10)
	err := Serve(bytes.NewReader(append(header, 'x')), io.Discard, echoHandler)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error = %v, want unexpected EOF", err)
	}
}

func TestTruncateKeepsRuneBoundary(t *testing.T) {
	got := Truncate(strings.Repeat("é", 500), 63)
	if len(got) > 70 || !strings.HasSuffix(got, "...") {
		t.Fatalf("got %q", got)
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

func TestServeSurvivesOversizedType(t *testing.T) {
	huge := fmt.Sprintf(`{"type":%q,"id":"big"}`, strings.Repeat("x", nativemsg.MaxOutgoing))
	handler := func(raw []byte) Response {
		return Response{Type: TypePong, ID: "big", Payload: string(raw)}
	}
	var in bytes.Buffer
	header := make([]byte, 4)
	binary.LittleEndian.PutUint32(header, uint32(len(huge))) //nolint:gosec // test payload is small enough
	in.Write(header)
	in.WriteString(huge)
	var out bytes.Buffer
	if err := Serve(&in, &out, handler); err != nil {
		t.Fatal(err)
	}
	raw, err := nativemsg.Read(&out)
	if err != nil {
		t.Fatal(err)
	}
	var resp Request
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Type != TypeError || resp.ID != "big" {
		t.Fatalf("resp = %+v err = %v", resp, err)
	}
}
