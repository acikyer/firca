package setup

import (
	"encoding/binary"
	"errors"
	"unicode/utf16"
)

// ClipboardUTF16 encodes text as the UTF-16LE bytes clip.exe reads, with no byte order mark and no terminator.
func ClipboardUTF16(text string) ([]byte, error) {
	for _, r := range text {
		if r == 0 {
			return nil, errors.New("clipboard text contains a NUL character")
		}
	}
	units := utf16.Encode([]rune(text))
	data := make([]byte, 0, 2*len(units))
	for _, u := range units {
		data = binary.LittleEndian.AppendUint16(data, u)
	}
	return data, nil
}
