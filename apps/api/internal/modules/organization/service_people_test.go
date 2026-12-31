package organization_test

import (
	"context"
	"net/http"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// people is what the three reads for the lists of auth answer in one transaction.
type people struct {
	roles      map[uuid.UUID]organization.HeldRole
	groupRoles map[uuid.UUID]organization.HeldGroupRole
	holders    []uuid.UUID
}

// readPeople asks for the rows of one Company in a transaction that shows another one, or the same.
func readPeople(t *testing.T, pool *pgxpool.Pool, shown, asked uuid.UUID, accountIDs ...uuid.UUID) (found people) {
	t.Helper()
	svc := organization.New(organization.Deps{})
	require.NoError(t, db.ListRead(t.Context(), pool, shown, func(ctx context.Context, tx pgx.Tx) (err error) {
		if found.roles, err = svc.CompanyRolesOf(ctx, tx, asked, accountIDs); err != nil {
			return err
		}
		if found.groupRoles, err = svc.GroupRolesOf(ctx, tx, accountIDs); err != nil {
			return err
		}
		found.holders, err = svc.AccountsWithRole(ctx, tx, asked)
		return err
	}))
	return found
}

func holdToo(t *testing.T, kit *testkit.DB, companyID, accountID, roleID uuid.UUID) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(),
		`INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, companyID, accountID, roleID)
	require.NoError(t, err)
}

// T10: the answer is the same as hris_app, with the policies, and as the owner, whom no policy stops. So the filter of
// each query keeps the Companies apart on its own (S09).
func TestTheRolesOfAPageOfAccounts(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := kit.NewCompany(t), kit.NewCompany(t)
	manager, staff := namedRole(t, kit, ptA, "HR", "Manager"), namedRole(t, kit, ptA, "Gudang", "Staff")
	director := namedRole(t, kit, ptB, "Direksi", "Direktur")
	sari, budi := hold(t, kit, ptA, manager), hold(t, kit, ptA, staff)
	holdToo(t, kit, ptB, sari, director)
	onlyB, notAsked, nobody := hold(t, kit, ptB, director), hold(t, kit, ptA, staff), kit.NewAccount(t)

	central := kit.NewGroupRole(t, permission.AccountSetupRead)
	_, err := kit.Owner.Exec(t.Context(), `UPDATE group_roles SET name = 'HR Pusat' WHERE id = $1`, central)
	require.NoError(t, err)
	_, err = kit.Owner.Exec(t.Context(), `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`, budi, central)
	require.NoError(t, err)
	giveSystemRole(t, kit, nobody)
	holdGroup(t, kit, central) // not asked for
	var system organization.HeldGroupRole
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id, name, is_system FROM group_roles WHERE is_system`).
		Scan(&system.ID, &system.Name, &system.System))

	for name, pool := range map[string]*pgxpool.Pool{"with the policies": kit.App, "without the policies": kit.Owner} {
		t.Run(name, func(t *testing.T) {
			found := readPeople(t, pool, ptA, ptA, sari, budi, onlyB, nobody)

			require.Equal(t, map[uuid.UUID]organization.HeldRole{
				sari: {ID: manager, Name: "HR · Manager"}, budi: {ID: staff, Name: "Gudang · Staff"},
			}, found.roles, "an Account without a Jabatan here is missing")
			require.Equal(t, map[uuid.UUID]organization.HeldGroupRole{
				budi: {ID: central, Name: "HR Pusat"}, nobody: system,
			}, found.groupRoles)
			require.ElementsMatch(t, []uuid.UUID{sari, budi, notAsked}, found.holders)

			empty := readPeople(t, pool, ptA, ptA)
			require.Empty(t, empty.roles)
			require.Empty(t, empty.groupRoles)
		})
	}
	t.Run("the policy alone", func(t *testing.T) { // the filter names PT B, so only the policy can hide its rows
		found := readPeople(t, kit.App, ptA, ptB, sari, onlyB)
		require.Empty(t, found.roles)
		require.Empty(t, found.holders)
	})
}

// T09
func TestTheRolesOfAPageTakeOneStatementEach(t *testing.T) {
	kit := testkit.NewDB(t)
	companyID := kit.NewCompany(t)
	role, groupRole := kit.NewCompanyRole(t, companyID), kit.NewGroupRole(t)
	accountIDs := make([]uuid.UUID, 20)
	for i := range accountIDs {
		accountIDs[i] = holdGroup(t, kit, groupRole)
		holdToo(t, kit, companyID, accountIDs[i], role)
	}
	svc := organization.New(organization.Deps{})

	for _, rows := range []int{1, 20} {
		require.NoError(t, db.InCompany(t.Context(), kit.App, companyID, func(ctx context.Context, tx pgx.Tx) error {
			for name, read := range map[string]func(ctx context.Context) (int, error){
				"CompanyRolesOf": func(ctx context.Context) (int, error) {
					found, err := svc.CompanyRolesOf(ctx, tx, companyID, accountIDs[:rows])
					return len(found), err
				},
				"GroupRolesOf": func(ctx context.Context) (int, error) {
					found, err := svc.GroupRolesOf(ctx, tx, accountIDs[:rows])
					return len(found), err
				},
			} {
				statements := testkit.CountStatements(ctx, func(ctx context.Context) {
					found, err := read(ctx)
					require.NoError(t, err)
					require.Equal(t, rows, found, name)
				})
				require.Equal(t, int64(1), statements, name)
			}
			require.Equal(t, int64(1), testkit.CountStatements(ctx, func(ctx context.Context) {
				found, err := svc.AccountsWithRole(ctx, tx, companyID)
				require.NoError(t, err)
				require.Len(t, found, 20)
			}))
			return nil
		}))
	}
}

// AccountsWithRole has no limit of its own, because the usernames bound the Accounts. A longer username needs a new
// decision there, so this test fails then.
func TestTheUsernamesBoundTheAccounts(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Equal(t, 2, kit.Count(t, `
		SELECT count(*) FROM pg_constraint WHERE conrelid = 'accounts'::regclass AND (
			(conname = 'accounts_username_uq' AND pg_get_constraintdef(oid) = 'UNIQUE (username)')
			OR (conname = 'accounts_username_ck' AND pg_get_constraintdef(oid) LIKE '%''^[a-z]{3}$''%'))`))
}

// S1: PostgreSQL refuses the text, and the caller gets a wrong field instead of a failure of the system.
func TestANameWithAZeroByteIsRefusedAsInput(t *testing.T) {
	app := testkit.NewApp(t)
	d := companyMode.desk(t, app, app.NewCompany(t), companyMode.read, companyMode.write)

	res := d.do(t, http.MethodPost, "/divisions", body{"name": "H\x00R"})

	require.Equal(t, apierror.CodeValidationFailed, answer[apierror.ErrorBody](t, res, http.StatusUnprocessableEntity).Code)
	require.Empty(t, d.divisions(t))
}

// The facts of the setup summary of auth. T10: the same with the policies and without them, and the policy alone.
func TestTheSetupStateOfACompany(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB, empty := kit.NewCompany(t), kit.NewCompany(t), kit.NewCompany(t)
	withRight, without := kit.NewCompanyRole(t, ptA, permission.AccountRead, permission.AccountWrite), kit.NewCompanyRole(t, ptA)
	unknown := kit.NewCompanyRole(t, ptA, "gone:read")
	sari := hold(t, kit, ptA, withRight)
	hold(t, kit, ptA, without)
	hold(t, kit, ptA, unknown)
	hold(t, kit, ptB, kit.NewCompanyRole(t, ptB, permission.AccountRead))
	svc := organization.New(organization.Deps{})
	read := func(t *testing.T, pool *pgxpool.Pool, shown, asked uuid.UUID) (state organization.SetupState) {
		t.Helper()
		require.NoError(t, db.ListRead(t.Context(), pool, shown, func(ctx context.Context, tx pgx.Tx) (err error) {
			state, err = svc.SetupState(ctx, tx, asked)
			return err
		}))
		return state
	}

	for name, pool := range map[string]*pgxpool.Pool{"with the policies": kit.App, "without the policies": kit.Owner} {
		t.Run(name, func(t *testing.T) {
			found := read(t, pool, ptA, ptA)
			require.True(t, found.HasRole)
			require.Equal(t, []uuid.UUID{sari}, found.AccountsWithRight, "one row per person, and only a right that the registry knows")
			none := read(t, pool, empty, empty)
			require.False(t, none.HasRole)
			require.Empty(t, none.AccountsWithRight)
		})
	}
	t.Run("the policy alone", func(t *testing.T) { // the filter names PT B, so only the policy can hide its rows
		found := read(t, kit.App, ptA, ptB)
		require.False(t, found.HasRole)
		require.Empty(t, found.AccountsWithRight)
	})
}
