package apierror

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
)

// UnreadableText is the message of a text that CheckText refuses.
const UnreadableText = "berisi karakter yang tidak dapat disimpan"

// CheckText is for a Resolve. It refuses a control character and bytes that are no text, at location: the path of a
// body field, or for example query.q. PostgreSQL cannot store NUL, and its own refusal names no field. A field with
// several lines passes its text without the line feeds.
func CheckText(location, value string) []error {
	if !utf8.ValidString(value) || strings.ContainsFunc(value, unicode.IsControl) {
		return []error{&huma.ErrorDetail{Location: location, Message: UnreadableText}}
	}
	return nil
}
