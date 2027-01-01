package migrations_test

import (
	"context"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func TestADivisionStaysInItsCompanyAndHasAUniqueNameAmongItsSiblings(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	add := func(company uuid.UUID, parent any, name string) (uuid.UUID, error) {
		id := uuid.NewV7()
		return id, run(t, kit, `INSERT INTO divisions (id, company_id, parent_id, name) VALUES ($1, $2, $3, $4)`, id, company, parent, name)
	}
	top, err := add(ptA, nil, "Direksi")
	require.NoError(t, err)
	foreign, err := add(ptB, nil, "Direksi") // AC2: the same name in PT B works
	require.NoError(t, err)
	child, err := add(ptA, top, "Direksi")
	require.NoError(t, err, "the same name below another parent")

	// BR2: also for two Divisions without a parent.
	_, err = add(ptA, nil, "DIREKSI")
	requireViolation(t, err, "divisions_company_id_parent_id_name_uq")
	_, err = add(ptA, top, "direksi")
	requireViolation(t, err, "divisions_company_id_parent_id_name_uq")
	// BR1
	_, err = add(ptA, foreign, "Lain")
	requireViolation(t, err, "divisions_company_id_parent_id_fk")
	requireViolation(t, run(t, kit, `UPDATE divisions SET parent_id = id WHERE id = $1`, child), "divisions_parent_id_ck")
	// BR15
	requireViolation(t, run(t, kit, `DELETE FROM divisions WHERE id = $1`, top), "divisions_company_id_parent_id_fk")
	_, err = add(ptA, nil, strings.Repeat("a", 101))
	requireViolation(t, err, "divisions_name_ck")
}

func TestThePositionsAreOneRankedList(t *testing.T) {
	kit := testkit.NewDB(t)
	const insert = `INSERT INTO positions (id, name, rank) VALUES ($1, $2, $3)`
	first, second := uuid.NewV7(), uuid.NewV7()
	must(t, kit, insert, first, "Direktur", 1)
	must(t, kit, insert, second, "Manager", 2)

	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "MANAGER", 3), "positions_name_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "Staff", 2), "positions_rank_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "Staff", 0), "positions_rank_ck")
	// One statement swaps two ranks.
	must(t, kit, `UPDATE positions SET rank = 3 - rank`)
	require.Equal(t, 2, kit.Count(t, `SELECT rank FROM positions WHERE id = $1`, first))
}

func TestAnAccountHasOneJabatanPerCompanyAndOneGroupRole(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	account := newAccount(t, kit, "sri")
	staff, lead, foreign := kit.NewCompanyRole(t, ptA), kit.NewCompanyRole(t, ptA), kit.NewCompanyRole(t, ptB)
	setup, audit := newGroupRole(t, kit, "Pengaturan"), newGroupRole(t, kit, "Audit")
	const company = `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`
	const group = `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`
	must(t, kit, company, ptA, account, staff)
	must(t, kit, company, ptB, account, foreign)
	must(t, kit, group, account, setup)

	// BR10
	requireViolation(t, run(t, kit, company, ptA, account, lead), "account_company_roles_pk")
	requireViolation(t, run(t, kit, group, account, audit), "account_group_roles_pk")
	// S09: the Jabatan of another Company, and the Group role of a Company.
	second := newAccount(t, kit, "bds")
	requireViolation(t, run(t, kit, company, ptA, second, foreign), "account_company_roles_company_id_role_id_fk")
	requireViolation(t, run(t, kit, company, ptA, second, setup), "account_company_roles_company_id_role_id_fk")
	requireViolation(t, run(t, kit, group, second, staff), "account_group_roles_role_id_fk")
	requireViolation(t, run(t, kit, `INSERT INTO company_role_keys (company_id, role_id, key) VALUES ($1, $2, 'account:read')`,
		ptA, foreign), "company_role_keys_company_id_role_id_fk")
	// BR15
	requireViolation(t, run(t, kit, `DELETE FROM company_roles WHERE id = $1`, staff), "account_company_roles_company_id_role_id_fk")
	requireViolation(t, run(t, kit, `DELETE FROM group_roles WHERE id = $1`, setup), "account_group_roles_role_id_fk")
}

func TestAJabatanIsOneDivisionWithOnePosition(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	division, position := kit.NewDivision(t, ptA), kit.NewPosition(t)
	const insert = `INSERT INTO company_roles (id, company_id, division_id, position_id) VALUES ($1, $2, $3, $4)`
	must(t, kit, insert, uuid.NewV7(), ptA, division, position)

	// BR4
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), ptA, division, position), "company_roles_company_id_division_id_position_id_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), ptB, division, position), "company_roles_company_id_division_id_fk")
	// BR15
	requireViolation(t, run(t, kit, `DELETE FROM positions WHERE id = $1`, position), "company_roles_position_id_fk")
	requireViolation(t, run(t, kit, `DELETE FROM divisions WHERE id = $1`, division), "company_roles_company_id_division_id_fk")
}

func TestAGroupRoleNameIsUniqueAndOnlyOneRoleIsTheSystemRole(t *testing.T) {
	kit := testkit.NewDB(t)
	newGroupRole(t, kit, "HR Pusat")
	const insert = `INSERT INTO group_roles (id, name, is_system) VALUES ($1, $2, $3)`

	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "hr pusat", false), "group_roles_name_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "Kedua", true), "group_roles_is_system_uq")

	var name string
	var heldAt *string
	require.NoError(t, kit.Owner.QueryRow(t.Context(),
		`SELECT name, first_held_at::text FROM group_roles WHERE is_system`).Scan(&name, &heldAt))
	assert.Equal(t, "Administrator Sistem", name)
	assert.Nil(t, heldAt)
}

// AC38 of auth, AB5: the database refuses every change of the system role but the one that cmd/bootstrap makes.
func TestTheSystemRoleCannotBeChangedDeletedOrGivenKeys(t *testing.T) {
	kit := testkit.NewDB(t)
	system, normal := systemRole(t, kit), newGroupRole(t, kit, "Audit")
	must(t, kit, `INSERT INTO group_role_keys (role_id, key) VALUES ($1, 'account_setup:access')`, normal)

	refused := map[string]string{
		"rename":                  `UPDATE group_roles SET name = 'Lain' WHERE id = $1`,
		"not system":              `UPDATE group_roles SET is_system = false WHERE id = $1`,
		"only updated_at":         `UPDATE group_roles SET updated_at = now() WHERE id = $1`,
		"only version":            `UPDATE group_roles SET version = version + 1 WHERE id = $1`,
		"held with another field": `UPDATE group_roles SET first_held_at = now(), name = 'Lain' WHERE id = $1`,
		"delete":                  `DELETE FROM group_roles WHERE id = $1`,
	}
	for name, statement := range refused {
		t.Run(name, func(t *testing.T) {
			requireViolation(t, run(t, kit, statement, system), "group_roles_system_protected")
		})
	}
	requireViolation(t, run(t, kit, `INSERT INTO group_role_keys (role_id, key) VALUES ($1, 'account_setup:access')`, system),
		"group_role_keys_system_protected")
	requireViolation(t, run(t, kit, `UPDATE group_role_keys SET role_id = $1 WHERE role_id = $2`, system, normal),
		"group_role_keys_system_protected")

	// The one allowed change.
	must(t, kit, `UPDATE group_roles SET first_held_at = now(), updated_at = now() WHERE id = $1`, system)
	for _, statement := range []string{
		`UPDATE group_roles SET first_held_at = NULL WHERE id = $1`,
		`UPDATE group_roles SET first_held_at = now() + interval '1 day' WHERE id = $1`,
	} {
		requireViolation(t, run(t, kit, statement, system), "group_roles_system_protected")
	}

	// Another role stays free.
	must(t, kit, `UPDATE group_roles SET name = 'Audit Dua' WHERE id = $1`, normal)
	must(t, kit, `DELETE FROM group_role_keys WHERE role_id = $1`, normal)
	must(t, kit, `DELETE FROM group_roles WHERE id = $1`, normal)
}

// AB5: hris_app writes the holders of Group roles, but it neither gives nor takes the system role.
func TestTheApplicationNeitherGivesNorTakesTheSystemRole(t *testing.T) {
	kit := testkit.NewDB(t)
	system, normal := systemRole(t, kit), newGroupRole(t, kit, "Audit")
	rudi, dewi, budi := newAccount(t, kit, "ruh"), newAccount(t, kit, "dea"), newAccount(t, kit, "bus")
	const give = `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`
	must(t, kit, give, rudi, system)
	app := func(statement string, args ...any) error {
		_, err := kit.App.Exec(t.Context(), statement, args...)
		return err
	}

	require.NoError(t, app(give, dewi, normal))
	requireViolation(t, app(give, budi, system), "account_group_roles_system_protected")
	requireViolation(t, app(`UPDATE account_group_roles SET role_id = $2 WHERE account_id = $1`, dewi, system),
		"account_group_roles_system_protected")
	requireViolation(t, app(`UPDATE account_group_roles SET role_id = $2 WHERE account_id = $1`, rudi, normal),
		"account_group_roles_system_protected")
	requireViolation(t, app(`DELETE FROM account_group_roles WHERE account_id = $1`, rudi), "account_group_roles_system_protected")
	require.NoError(t, app(`DELETE FROM account_group_roles WHERE account_id = $1`, dewi))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM account_group_roles`))
}

// ADR 0025: the keys show in the own Company, or to the Account that holds the Jabatan. The Account policy only reads.
func TestThePoliciesOfTheCompanyRoleKeys(t *testing.T) {
	kit := testkit.NewDB(t)
	f := newTenants(t, kit)
	key := func(company, role uuid.UUID, key string) string {
		return company.String() + " " + role.String() + " " + key
	}
	inA, inB, idle := key(f.ptA, f.roleA, "account:access"), key(f.ptB, f.roleB, "account:access"), key(f.ptA, f.idleA, "account:write")
	read := func(ctx context.Context, tx pgx.Tx) []string {
		rows, err := tx.Query(ctx, `SELECT company_id::text || ' ' || role_id::text || ' ' || key FROM company_role_keys`)
		require.NoError(t, err)
		found, err := pgx.CollectRows(rows, pgx.RowTo[string])
		require.NoError(t, err)
		return found
	}
	see := func(want ...string) func(ctx context.Context, tx pgx.Tx) error {
		return func(ctx context.Context, tx pgx.Tx) error {
			require.ElementsMatch(t, want, read(ctx, tx))
			return nil
		}
	}

	require.NoError(t, db.InAccount(t.Context(), kit.App, f.sari, see(inA, inB)))
	require.NoError(t, db.InAccount(t.Context(), kit.App, f.budi, see(inA)))
	require.NoError(t, db.InAccount(t.Context(), kit.App, uuid.NewV7(), see()))
	require.NoError(t, db.InCompany(t.Context(), kit.App, f.ptA, see(inA, idle)))
	require.NoError(t, db.InTx(t.Context(), kit.App, see()))

	const insert = `INSERT INTO company_role_keys (company_id, role_id, key) VALUES ($1, $2, 'account:read')`
	requireCode(t, asAccount(t, kit, f.sari, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, insert, f.ptA, f.roleA)
		return err
	}), codeDenied)
	require.NoError(t, asAccount(t, kit, f.sari, affected(0, `DELETE FROM company_role_keys WHERE role_id = $1`, f.roleA)(t)))
	requireCode(t, db.InCompany(t.Context(), kit.App, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, insert, f.ptB, f.roleB)
		return err
	}), codeDenied)
}

// S09: each new Company table hides the rows of another Company, and everything without one.
func TestTheNewCompanyTablesShowOneCompanyOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	f := newTenants(t, kit)
	for _, company := range []uuid.UUID{f.ptA, f.ptB} {
		must(t, kit, `INSERT INTO file_uploads (id, company_id, account_id, purpose, temporary_key, final_key, content_type, size_bytes, expires_at)
			VALUES ($1, $2, $3, 'company_logo', $4, $4 || 'f', 'image/png', 1, now() + interval '5 minutes')`,
			uuid.NewV7(), company, f.sari, company.String())
	}
	for _, table := range []string{"divisions", "company_roles", "file_uploads"} {
		name := pgx.Identifier{table}.Sanitize()
		seen := func(ctx context.Context, tx pgx.Tx) (own, all int) {
			require.NoError(t, tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE company_id = $1), count(*) FROM `+name, f.ptA).Scan(&own, &all))
			return own, all
		}
		require.NoError(t, db.InCompany(t.Context(), kit.App, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
			own, all := seen(ctx, tx)
			assert.Positive(t, own, table)
			assert.Equal(t, own, all, table)
			return nil
		}))
		require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
			_, all := seen(ctx, tx)
			assert.Zero(t, all, table)
			return nil
		}))
	}
}

func TestTheCompanyProfileAndTheNameOfTheGroup(t *testing.T) {
	kit := testkit.NewDB(t)
	newCompany(t, kit, "PTA")
	// AC2 of company
	requireViolation(t, run(t, kit, `INSERT INTO companies (id, code, name) VALUES ($1, 'pta', 'Lain')`, uuid.NewV7()), "companies_code_uq")
	requireViolation(t, run(t, kit, `UPDATE companies SET address = $1`, strings.Repeat("a", 501)), "companies_address_ck")
	requireViolation(t, run(t, kit, `UPDATE companies SET phone = ''`), "companies_phone_ck")
	requireViolation(t, run(t, kit, `UPDATE companies SET email = $1`, strings.Repeat("a", 255)), "companies_email_ck")

	must(t, kit, `INSERT INTO group_profile (name) VALUES ('Grup Contoh')`)
	requireViolation(t, run(t, kit, `INSERT INTO group_profile (name) VALUES ('Kedua')`), "group_profile_pk")
	requireViolation(t, run(t, kit, `INSERT INTO group_profile (id, name) VALUES (false, 'Kedua')`), "group_profile_id_ck")
	requireViolation(t, run(t, kit, `UPDATE group_profile SET name = ''`), "group_profile_name_ck")

	requireCode(t, run(t, kit, `INSERT INTO accounts (id, username) VALUES ($1, 'sri')`, uuid.NewV7()), "23502") // the name is required
}
