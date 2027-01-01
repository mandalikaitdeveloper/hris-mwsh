package company_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/testkit"
)

type page = pagination.CursorPage[company.CompanySummaryDTO]

func (c client) list(t *testing.T, query string) page {
	t.Helper()
	return decode[page](t, c.get(t, companies+query), http.StatusOK)
}

func names(items []company.CompanySummaryDTO) []string {
	found := make([]string, len(items))
	for i, item := range items {
		found[i] = item.Name
	}
	return found
}

func TestTheListPagesByNameWithEqualNames(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	// The names sort the other way than the ids, so the order cannot come from the ids.
	for i := range 7 {
		rina.add(t, fmt.Sprintf("K%d", i), fmt.Sprintf("PT %d", (6-i)/3))
	}

	all := rina.list(t, "")
	require.Equal(t, []string{"PT 0", "PT 0", "PT 0", "PT 1", "PT 1", "PT 1", "PT 2"}, names(all.Items))
	require.Nil(t, all.NextCursor)
	require.Equal(t, all, rina.list(t, "?sort=name"))

	var paged []company.CompanySummaryDTO
	query := "?limit=2"
	for range 4 {
		got := rina.list(t, query)
		paged = append(paged, got.Items...)
		if got.NextCursor == nil {
			break
		}
		query = "?limit=2&cursor=" + url.QueryEscape(*got.NextCursor)
	}
	require.Equal(t, all.Items, paged)
}

func TestTheListShows20CompaniesByDefault(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	for i := range 21 {
		rina.add(t, fmt.Sprintf("K%d", i), "PT Contoh")
	}

	first := rina.list(t, "")
	require.Len(t, first.Items, 20)
	require.NotNil(t, first.NextCursor)
}

func TestTheListFiltersByStatusAndByTheStartOfNameOrCode(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	closed := rina.add(t, "XYZ", "PT Alfa")
	rina.add(t, "ALF", "PT Beta")
	rina.add(t, "B%", "100% Contoh")
	require.Equal(t, http.StatusOK, rina.do(t, http.MethodPost, detail(closed.ID)+"/deactivate", body{"reason": "other", "version": 1}).Status)

	for query, want := range map[string][]string{
		"":                      {"100% Contoh", "PT Alfa", "PT Beta"},
		"?status=active":        {"100% Contoh", "PT Beta"},
		"?status=inactive":      {"PT Alfa"},
		"?q=alf":                {"PT Beta"}, // the start of a code, not the middle of a name
		"?q=pt":                 {"PT Alfa", "PT Beta"},
		"?q=%20pt%20a":          {"PT Alfa"},
		"?q=%25":                {}, // a percent sign is text, not a pattern
		"?q=100%25":             {"100% Contoh"},
		"?q=pt&status=inactive": {"PT Alfa"},
		"?q=pt&limit=1":         {"PT Alfa"},
	} {
		require.Equal(t, want, names(rina.list(t, query).Items), query)
	}
}
