package location_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
)

// failOnce makes the function fail_once() that raises a deadlock at its nth call. A sequence keeps the number of
// calls, also after the rollback.
func (i importer) failOnce(t *testing.T, nth string) {
	t.Helper()
	_, err := i.kit.Owner.Exec(t.Context(), `
		CREATE SEQUENCE fail_calls;
		CREATE FUNCTION fail_once() RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER AS $$
		BEGIN
			IF nextval('fail_calls') = `+nth+` THEN RAISE EXCEPTION USING ERRCODE = '40P01'; END IF;
			RETURN true;
		END $$`)
	require.NoError(t, err)
}

// D03: db repeats a transaction after a deadlock. The repeat counts the wrong rows of the file once.
func TestARepeatedUploadTransactionCountsTheWrongRowsOnce(t *testing.T) {
	i := replacer(t, groupMode)
	i.failOnce(t, "1")
	_, err := i.kit.Owner.Exec(t.Context(), `
		CREATE FUNCTION fail_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM fail_once(); RETURN NEW; END $$;
		CREATE TRIGGER fail_insert BEFORE INSERT ON import_runs FOR EACH ROW EXECUTE FUNCTION fail_insert()`)
	require.NoError(t, err)

	found := i.preview(t, csvOf(groupHeader, "PTA;A;Lokasi A;Jalan;Kebun;55271;Gedongtengen;;;;;;"))

	require.Equal(t, 2, i.count(t, `SELECT last_value::int FROM fail_calls`), "the transaction ran again")
	require.Equal(t, int32(1), found.Wrong)
	require.Zero(t, found.WrongOnUpdate)
}

// D03: the repeat of the read of one Company adds its run and its rows once.
func TestARepeatedReadTransactionAddsTheRunOnce(t *testing.T) {
	i := replacer(t, groupMode)
	id := i.preview(t, csvOf(groupHeader, "PTA;A;Lokasi A;Jalan;Kebun;55271;Gedongtengen;;;;;;")).ID
	// The read of a Company looks for the run, reads it, and then reads its rows: the third call fails.
	i.failOnce(t, "3")
	_, err := i.kit.Owner.Exec(t.Context(),
		`CREATE POLICY fail_read ON import_runs AS RESTRICTIVE FOR SELECT USING (fail_once())`)
	require.NoError(t, err)

	found := answer[location.LocationImportDTO](t, i.get(t, "/"+id), http.StatusOK)

	require.Equal(t, 6, i.count(t, `SELECT last_value::int FROM fail_calls`), "the transaction ran again")
	require.Len(t, found.Companies, 1)
	require.Len(t, found.RejectedRows, 1)
}
