package csvfile

import "fmt"

// Kind says why a file is refused, so a caller reads no text.
type Kind uint8

// The reasons to refuse a file.
const (
	Zip            Kind = iota + 1 // an archive, also an .xlsx file
	Image                          // a PNG, JPEG, or GIF picture
	Binary                         // a NUL byte
	LongLine                       // a line of more than MaxLineBytes
	BrokenQuote                    // a quote that is not closed, or one inside a cell without quotes
	NoHeader                       // no row at all
	MissingColumn                  // a required column is not in the header
	RepeatedColumn                 // a column is in the header twice
)

var reasons = map[Kind]string{
	Zip: "a zip archive", Image: "an image", Binary: "a NUL byte", LongLine: "a line that is too long",
	BrokenQuote: "a broken quote", NoHeader: "no header", MissingColumn: "a missing column",
	RepeatedColumn: "a repeated column",
}

// Error refuses a whole file. It holds no cell of the file.
type Error struct {
	Kind   Kind
	Line   int    // the line in the file, from 1; 0 when the reason has no line
	Column string // the name that the caller gave, for MissingColumn and RepeatedColumn
}

func (e *Error) Error() string {
	text := "csvfile: " + reasons[e.Kind]
	if e.Column != "" {
		text += fmt.Sprintf(" %q", e.Column)
	}
	if e.Line > 0 {
		text += fmt.Sprintf(" at line %d", e.Line)
	}
	return text
}
