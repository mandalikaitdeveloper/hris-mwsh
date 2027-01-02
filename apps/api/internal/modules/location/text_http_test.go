package location_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

func requireUnreadable(t *testing.T, res testkit.Response, path string) {
	t.Helper()
	body := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Equal(t, []apierror.Detail{{Path: path, Code: "invalid", Message: apierror.UnreadableText}}, body.Details)
}

// H02, FF06: no text of a Location holds a control character. An address has several lines.
func TestATextWithAControlCharacterIsRefusedByItsField(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.admin(t, app, app.NewCompany(t))
		added := d.add(t, newBody("JKT-01"))

		for field, values := range map[string][]string{
			"code":    {"A\nB", "A\x00B"},
			"name":    {"A\x01B", "A\x1bB", "A\rB", "A\tB", "A\nB"},
			"phone":   {"02\x001", "02\n1"},
			"address": {"Jalan\x00Contoh", "Jalan\r\nContoh", "Jalan\x1bContoh"},
		} {
			for _, value := range values {
				bad := with(newBody("JKT-02"), body{field: value})
				requireUnreadable(t, d.do(t, http.MethodPost, "", bad), field)
				requireUnreadable(t, d.do(t, http.MethodPut, "/"+added.ID.String(), with(bad, body{"version": 1})), field)
			}
		}
		require.Len(t, d.list(t, "").Items, 1)

		lines := d.add(t, with(newBody("JKT-02"), body{"address": "Jalan Contoh 1\nBlok B"}))
		require.Equal(t, "Jalan Contoh 1\nBlok B", lines.Address)
		// A zero-width space is not a control character.
		require.Equal(t, "Toko\u200bDua", d.add(t, with(newBody("JKT-03"), body{"name": "Toko\u200bDua"})).Name)

		for _, value := range []string{"a\x00b", "a\nb", "a\xffb"} {
			requireUnreadable(t, d.do(t, http.MethodGet, "?q="+url.QueryEscape(value), nil), "query.q")
		}
	})
}

func TestASearchTextWithAControlCharacterIsRefused(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		a := newSearchApp(t)
		companyID := a.sessions.NewCompany(t)
		session := a.writer(t, m, companyID)

		for _, path := range []string{search("Jalan\x00Contoh"), search("Jalan\nContoh"), regions("gam\x01bir"), regions("gam\x00bir")} {
			requireUnreadable(t, a.get(t, m, companyID, session, path), "query.q")
		}
		require.Zero(t, a.service.count())
	})
}
