package migrations_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// records is one Employee of a Company with a row in each table of the module.
type records struct {
	staff
	account, role uuid.UUID
}

// newRecords fills each table that the policies protect. The Jabatan holds the key account:access.
func newRecords(t *testing.T, kit *testkit.DB, code, username string) records {
	t.Helper()
	company := newCompany(t, kit, code)
	r := records{staff: newStaff(t, kit, company, "0007"), account: newAccount(t, kit, username)}
	r.role = kit.NewCompanyRole(t, company, "account:access")
	must(t, kit, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`, r.account, company, r.employee)
	must(t, kit, `INSERT INTO employee_roles (id, company_id, employee_id, role_id, valid_from, starts_at)
		VALUES ($1, $2, $3, $4, '2027-01-04', now())`, uuid.NewV7(), company, r.employee, r.role)
	_, err := addTerms(t, kit, r.staff, terms{kind: "permanent", from: "2027-01-04"})
	require.NoError(t, err)
	require.NoError(t, addLocation(t, kit, company, validLocation()))
	must(t, kit, `INSERT INTO employee_locations (id, company_id, employee_id, location_id, is_main, valid_from)
		SELECT $1, $2, $3, id, true, '2027-01-04' FROM locations WHERE company_id = $2`, uuid.NewV7(), company, r.employee)
	must(t, kit, `INSERT INTO employee_number_formats (company_id, prefix, digits) VALUES ($1, 'A', 4)`, company)
	must(t, kit, `INSERT INTO employee_personal (company_id, employee_id, citizenship) VALUES ($1, $2, 'citizen')`, company, r.employee)
	must(t, kit, `INSERT INTO employee_ptkp (company_id, employee_id, year, status) VALUES ($1, $2, 2027, 'TK/0')`, company, r.employee)
	must(t, kit, `INSERT INTO employee_identities (company_id, employee_id, kind, sealed_number, digest) VALUES ($1, $2, 'nik', '\x01', $3)`,
		company, r.employee, hash32())
	must(t, kit, `INSERT INTO banks (code, name) VALUES ('001', 'Bank Contoh') ON CONFLICT DO NOTHING`)
	must(t, kit, `INSERT INTO employee_bank_accounts (company_id, employee_id, bank_code, sealed_number, digest, holder_name)
		VALUES ($1, $2, '001', '\x01', $3, 'Contoh')`, company, r.employee, hash32())
	must(t, kit, `INSERT INTO bank_account_changes (id, company_id, employee_id, bank_code, sealed_number, digest, holder_name, reason, proposed_by)
		VALUES ($1, $2, $3, '001', '\x01', $4, 'Contoh', 'typo', $5)`, uuid.NewV7(), company, r.employee, hash32(), r.account)
	return r
}

var employeeTables = []string{
	"employees", "employee_number_formats", "employee_periods", "employee_terms", "employee_roles", "employee_locations", "employee_personal",
	"employee_ptkp", "employee_identities", "employee_bank_accounts", "bank_account_changes", "employee_transfers",
}

// BR1, S09, D16: no filter stands in these queries, so only the policy hides the other Company.
func TestEachEmployeeTableShowsOneCompanyOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	a, b := newRecords(t, kit, "PTA", "sri"), newRecords(t, kit, "PTB", "bds")
	for _, move := range [][2]records{{a, b}, {b, a}} {
		must(t, kit, `INSERT INTO employee_transfers (id, company_id, employee_id, to_company_id, new_employee_id, start_date, starts_at)
			VALUES ($1, $2, $3, $4, $5, '2027-03-01', now())`, uuid.NewV7(), move[0].company, move[0].employee, move[1].company, move[1].employee)
	}
	for _, table := range employeeTables {
		t.Run(table, func(t *testing.T) {
			companies := func(want ...uuid.UUID) func(ctx context.Context, tx pgx.Tx) error {
				return func(ctx context.Context, tx pgx.Tx) error {
					rows, err := tx.Query(ctx, `SELECT company_id FROM `+pgx.Identifier{table}.Sanitize())
					require.NoError(t, err)
					found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
					require.NoError(t, err)
					require.ElementsMatch(t, want, found)
					return nil
				}
			}
			require.NoError(t, db.InCompany(t.Context(), kit.App, a.company, companies(a.company)))
			require.NoError(t, db.InCompany(t.Context(), kit.App, b.company, companies(b.company)))
			require.NoError(t, db.InTx(t.Context(), kit.App, companies()))
			if table != "employee_roles" {
				require.NoError(t, db.InAccount(t.Context(), kit.App, a.account, companies()))
			}
		})
	}
}

// ADR 0031: the rights of a request are read with only the Account set. The three states of N6.
func TestThePoliciesOfTheJabatanOfAnEmployee(t *testing.T) {
	kit := testkit.NewDB(t)
	a, b := newRecords(t, kit, "PTA", "sri"), newRecords(t, kit, "PTB", "bds")
	idle := kit.NewCompanyRole(t, a.company, "account:write")
	guest := newAccount(t, kit, "ani")
	roles := func(query string, want ...uuid.UUID) func(ctx context.Context, tx pgx.Tx) error {
		return func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, query)
			require.NoError(t, err)
			found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			require.NoError(t, err)
			require.ElementsMatch(t, want, found)
			return nil
		}
	}
	const held, keys = `SELECT role_id FROM employee_roles`, `SELECT role_id FROM company_role_keys`

	for _, r := range []records{a, b} { // only the Account
		require.NoError(t, db.InAccount(t.Context(), kit.App, r.account, roles(held, r.role)))
		require.NoError(t, db.InAccount(t.Context(), kit.App, r.account, roles(keys, r.role)))
	}
	require.NoError(t, db.InAccount(t.Context(), kit.App, guest, roles(held)))
	require.NoError(t, db.InAccount(t.Context(), kit.App, guest, roles(keys)))
	require.NoError(t, db.InCompany(t.Context(), kit.App, a.company, roles(held, a.role))) // only the Company
	require.NoError(t, db.InCompany(t.Context(), kit.App, a.company, roles(keys, a.role, idle)))
	require.NoError(t, db.InTx(t.Context(), kit.App, roles(held))) // nothing
	require.NoError(t, db.InTx(t.Context(), kit.App, roles(keys)))

	// The policy of the Account only reads.
	require.NoError(t, asAccount(t, kit, a.account, affected(0, `UPDATE employee_roles SET updated_at = now()`)(t)))
	require.NoError(t, asAccount(t, kit, a.account, affected(0, `DELETE FROM employee_roles`)(t)))
	requireCode(t, asAccount(t, kit, a.account, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO employee_roles (id, company_id, employee_id, role_id, valid_from, starts_at)
			VALUES ($1, $2, $3, $4, '2030-01-01', now())`, uuid.NewV7(), a.company, a.employee, a.role)
		return err
	}), codeDenied)
}
