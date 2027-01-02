package apierror_test

import (
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
)

func TestCheckTextRefusesControlCharactersAndBytesThatAreNoText(t *testing.T) {
	for _, value := range []string{"a\x00b", "a\nb", "a\tb", "a\x7fb", "a\u0085b", "a\xffb"} {
		require.Equal(t, []error{&huma.ErrorDetail{Location: "body.name", Message: apierror.UnreadableText}},
			apierror.CheckText("body.name", value), "%q", value)
	}
	// A zero-width space is not a control character.
	for _, value := range []string{"", "Toko Contoh", "Toko\u200bDua", "café 東京"} {
		require.Empty(t, apierror.CheckText("body.name", value), "%q", value)
	}
}
