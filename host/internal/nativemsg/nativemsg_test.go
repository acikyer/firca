package nativemsg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func frame(payload string) []byte {
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(len(payload))) //nolint:gosec // test payloads are tiny
	return append(out, payload...)
}

func TestRead(t *testing.T) {
	huge := make([]byte, 4)
	binary.LittleEndian.PutUint32(huge, MaxIncoming+1)
	tests := []struct {
		name    string
		input   []byte
		want    string
		wantErr error
	}{
		{"valid", frame(`{"a":1}`), `{"a":1}`, nil},
		{"empty payload", frame(""), "", nil},
		{"clean eof", nil, "", io.EOF},
		{"short header", []byte{1, 0}, "", io.ErrUnexpectedEOF},
		{"short payload", append(frame("abcdef")[:6], 0), "", io.ErrUnexpectedEOF},
		{"over limit", huge, "", ErrTooLarge},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Read(bytes.NewReader(tc.input))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if string(got) != tc.want {
				t.Fatalf("payload = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadSequentialFrames(t *testing.T) {
	r := bytes.NewReader(append(frame("one"), frame("two")...))
	for _, want := range []string{"one", "two"} {
		got, err := Read(r)
		if err != nil || string(got) != want {
			t.Fatalf("got %q, %v; want %q", got, err, want)
		}
	}
	if _, err := Read(r); !errors.Is(err, io.EOF) {
		t.Fatalf("error = %v, want io.EOF", err)
	}
}

func TestWrite(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), frame("hello")) {
		t.Fatalf("frame = %v", buf.Bytes())
	}
	if err := Write(io.Discard, make([]byte, MaxOutgoing+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("error = %v, want ErrTooLarge", err)
	}
	if err := Write(io.Discard, make([]byte, MaxOutgoing)); err != nil {
		t.Fatalf("limit-sized frame rejected: %v", err)
	}
}
