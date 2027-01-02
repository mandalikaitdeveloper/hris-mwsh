package csvfile

import (
	"bytes"
	"fmt"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// MaxLineBytes is the longest line of a file, without its line break. A row of master data is far shorter.
const MaxLineBytes = 64 << 10

// The first bytes of the files that a person picks by mistake. A bitmap starts with "BM", which can start a header
// too; its NUL bytes refuse it.
var signatures = []struct {
	first string
	kind  Kind
}{
	{"PK\x03\x04", Zip}, {"PK\x05\x06", Zip}, {"PK\x07\x08", Zip},
	{"\x89PNG\r\n\x1a\n", Image}, {"\xff\xd8\xff", Image}, {"GIF87a", Image}, {"GIF89a", Image},
}

// decode returns UTF-8 text without a BOM. Input that is no UTF-8 is Windows-1252, the encoding of an older spreadsheet
// export. That encoding accepts almost every byte, so inspect comes first.
func decode(raw []byte) (string, error) {
	if err := inspect(raw); err != nil {
		return "", err
	}
	raw = bytes.TrimPrefix(raw, []byte(byteOrderMark))
	if utf8.Valid(raw) {
		return string(raw), nil
	}
	text, err := charmap.Windows1252.NewDecoder().Bytes(raw)
	if err != nil {
		return "", fmt.Errorf("csvfile: decode: %w", err)
	}
	return string(text), nil
}

// inspect refuses a file that is no text, by its bytes and never by its name (S19).
func inspect(raw []byte) error {
	for _, signature := range signatures {
		if bytes.HasPrefix(raw, []byte(signature.first)) {
			return &Error{Kind: signature.kind}
		}
	}
	number := 0
	for line := range bytes.Lines(raw) {
		number++
		// Only one line break does not count: LF or CR LF. A CR at another place is a byte of the line.
		if cut, ended := bytes.CutSuffix(line, []byte("\n")); ended {
			line = bytes.TrimSuffix(cut, []byte("\r"))
		}
		if len(line) > MaxLineBytes {
			return &Error{Kind: LongLine, Line: number}
		}
		if bytes.IndexByte(line, 0) >= 0 {
			return &Error{Kind: Binary, Line: number}
		}
	}
	return nil
}
