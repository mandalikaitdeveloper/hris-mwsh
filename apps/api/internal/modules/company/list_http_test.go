package company_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/testkit"
)

type page = pagination.NumberedPage[company.CompanySummaryDTO]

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

func codes(items []company.CompanySummaryDTO) []string {
	found := make([]string, len(items))
	for i, item := range items {
		found[i] = item.Code
	}
	return found
}

// D05, AC6, AC9: each sort key pages in both directions, and equal values keep one order.
func TestTheListPagesByNumberInTheSortOrder(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	// The names sort the other way than the ids, so the order cannot come from the ids.
	for i := range 6 {
		added := rina.add(t, fmt.Sprintf("K%d", i), fmt.Sprintf("PT %d", (5-i)/2))
		if i%2 == 0 {
			require.Equal(t, http.StatusOK, rina.do(t, http.MethodPost, detail(added.ID)+"/deactivate", body{"reason": "other", "version": 1}).Status)
		}
	}
	byName := []string{"K4", "K5", "K2", "K3", "K0", "K1"}
	byStatus := []string{"K1", "K3", "K5", "K0", "K2", "K4"}
	byCode := []string{"K0", "K1", "K2", "K3", "K4", "K5"}

	for sort, want := range map[string][]string{
		"": byName, "name": byName, "-name": reversed(byName), "code": byCode, "-code": reversed(byCode),
		"status": byStatus, "-status": reversed(byStatus),
	} {
		t.Run(sort, func(t *testing.T) {
			var found []string
			for number := 1; number <= 3; number++ {
				query := fmt.Sprintf("?limit=2&page=%d", number)
				if sort != "" {
					query += "&sort=" + sort
				}
				got := rina.list(t, query)
				require.Equal(t, []int{6, number, 2}, []int{got.Total, got.Page, got.Limit})
				found = append(found, codes(got.Items)...)
			}
			require.Equal(t, want, found)
		})
	}
}

func reversed(list []string) []string {
	out := slices.Clone(list)
	slices.Reverse(out)
	return out
}

func TestTheListShows20CompaniesByDefaultAndTheTrueTotal(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	for i := range 21 {
		rina.add(t, fmt.Sprintf("K%d", i), "PT Contoh")
	}

	first := rina.list(t, "")
	require.Len(t, first.Items, 20)
	require.Equal(t, []int{21, 1, 20}, []int{first.Total, first.Page, first.Limit})
	require.Len(t, rina.list(t, "?page=2").Items, 1)
	// AC10: a page after the last one has the true total.
	require.Equal(t, page{Items: []company.CompanySummaryDTO{}, Total: 21, Page: 3, Limit: 20}, rina.list(t, "?page=3"))
}

func TestAWrongListQueryIsRefused(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	for _, query := range []string{"?page=0", "?page=1001", "?limit=101", "?limit=0", "?sort=address", "?sort=name;DROP", "?cursor=x"} {
		testkit.RequireError(t, rina.get(t, companies+query), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	}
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
