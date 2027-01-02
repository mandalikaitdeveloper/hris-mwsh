package location_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// T09, D09, N2: the check of an upload costs the same statements for 20 rows and for 500, with rows that match a stored
// Location in both.
func TestTheUploadRunsTheSameStatementsForTwentyAndFiveHundredRows(t *testing.T) {
	for _, m := range []mode{companyMode, groupMode} {
		t.Run(m.name, func(t *testing.T) {
			kit := testkit.NewDB(t)
			ptA := kit.NewCompany(t)
			_, err := kit.Owner.Exec(t.Context(), `UPDATE companies SET code = 'PTA' WHERE id = $1`, ptA)
			require.NoError(t, err)
			_, err = kit.Owner.Exec(t.Context(), `
				INSERT INTO locations (id, company_id, code, name, kind, address, district_code, time_zone)
				SELECT gen_random_uuid(), $1, 'K' || n, 'Lokasi ' || n, 'office', 'Jalan', '34.71.04', 'Asia/Jakarta'
				FROM generate_series(0, 4) n`, ptA)
			require.NoError(t, err)
			svc := countedService(t, location.Deps{Pool: kit.App}, geocode.Config{})
			caller := groupActor(t, kit)
			if m.name == companyMode.name {
				caller = companyActor(t, kit, ptA, permission.LocationImport)
			}
			count := func(rows int) int64 {
				t.Helper()
				lines, header := make([]string, rows), headerOf(m)
				for n := range lines {
					lines[n] = lokasi("K" + strconv.Itoa(n))
					if m.name == groupMode.name {
						lines[n] = "PTA;" + lines[n]
					}
				}
				content := csvOf(header, lines...)
				return testkit.CountStatements(t.Context(), func(ctx context.Context) {
					upload := svc.UploadImport
					if m.name == groupMode.name {
						upload = svc.UploadGroupImport
					}
					found, err := upload(ctx, caller, content)
					require.NoError(t, err)
					require.Zero(t, found.Wrong, "%+v", found.RejectedRows)
					require.Equal(t, int32(5), found.Companies[0].Existing)
				})
			}

			count(20) // each measured upload then replaces one preview of the same person
			twenty := count(20)
			require.Positive(t, twenty)
			require.Equal(t, twenty, count(495))
		})
	}
}
