package db_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func TestInCompaniesSetsOneCompanyAfterTheOtherInOneTransaction(t *testing.T) {
	kit := testkit.NewDB(t)
	newNotes(t, kit)
	first, second := uuid.NewV7(), uuid.NewV7()
	addNote(t, kit, first, uuid.NewV7())
	addNote(t, kit, first, uuid.NewV7())
	addNote(t, kit, second, uuid.NewV7())
	var transactions []string
	look := func(ctx context.Context, tx pgx.Tx, company string, notes int) {
		set, account := settings(ctx, t, tx)
		require.Equal(t, company, set)
		require.Empty(t, account)
		require.Equal(t, notes, countNotes(ctx, t, tx))
		var id string
		require.NoError(t, tx.QueryRow(ctx, `SELECT pg_current_xact_id()::text`).Scan(&id))
		transactions = append(transactions, id)
	}

	err := db.InCompanies(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx, companies *db.Companies) error {
		look(ctx, tx, "", 0)
		for id, notes := range map[uuid.UUID]int{first: 2, second: 1} {
			require.NoError(t, companies.In(ctx, id, func(ctx context.Context, tx pgx.Tx) error {
				look(ctx, tx, id.String(), notes)
				return nil
			}))
			look(ctx, tx, "", 0)
		}
		return nil
	})

	require.NoError(t, err)
	require.Len(t, transactions, 5)
	for _, id := range transactions {
		require.Equal(t, transactions[0], id)
	}
}

func TestInCompaniesIsAllOrNothing(t *testing.T) {
	kit := testkit.NewDB(t)
	newNotes(t, kit)
	refusal := apierror.NotFound("Perusahaan tidak ditemukan.")

	err := db.InCompanies(t.Context(), kit.App, func(ctx context.Context, _ pgx.Tx, companies *db.Companies) error {
		add := func(id uuid.UUID, result error) error {
			return companies.In(ctx, id, func(ctx context.Context, tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `INSERT INTO notes (id, company_id, account_id) VALUES ($1, $2, $3)`, uuid.NewV7(), id, uuid.NewV7())
				require.NoError(t, err)
				return result
			})
		}
		if err := add(uuid.NewV7(), nil); err != nil {
			return err
		}
		return add(uuid.NewV7(), refusal)
	})

	require.Equal(t, refusal, err)
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM notes`))
}

func TestInCompaniesRefusesTwoCompaniesAtOnce(t *testing.T) {
	kit := testkit.NewDB(t)
	never := func(context.Context, pgx.Tx) error {
		t.Fatal("the step ran")
		return nil
	}

	require.ErrorContains(t, db.InCompanies(t.Context(), kit.App, func(ctx context.Context, _ pgx.Tx, companies *db.Companies) error {
		return companies.In(ctx, uuid.NewV7(), func(ctx context.Context, _ pgx.Tx) error {
			return companies.In(ctx, uuid.NewV7(), never)
		})
	}), "another Company is set")
	// A step that failed leaves its Company set, so no later step may run, also when the caller drops the error.
	require.ErrorContains(t, db.InCompanies(t.Context(), kit.App, func(ctx context.Context, _ pgx.Tx, companies *db.Companies) error {
		require.Error(t, companies.In(ctx, uuid.NewV7(), func(context.Context, pgx.Tx) error { return apierror.StaleVersion() }))
		return companies.In(ctx, uuid.NewV7(), never)
	}), "another Company is set")
	// Without a Company the policies would show the rows of the Group, for example of the audit log.
	require.ErrorContains(t, db.InCompanies(t.Context(), kit.App, func(ctx context.Context, _ pgx.Tx, companies *db.Companies) error {
		return companies.In(ctx, uuid.Nil(), never)
	}), "no Company")
}

// T09: the cost per Company is fixed: the setting, the work, and the end of the setting.
func TestInCompaniesAddsTwoStatementsPerCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	count := func(n int) int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			require.NoError(t, db.InCompanies(ctx, kit.App, func(ctx context.Context, _ pgx.Tx, companies *db.Companies) error {
				for range n {
					if err := companies.In(ctx, uuid.NewV7(), func(context.Context, pgx.Tx) error { return nil }); err != nil {
						return err
					}
				}
				return nil
			}))
		})
	}

	require.Equal(t, int64(2), count(0)) // BEGIN and COMMIT
	require.Equal(t, int64(2+2*20), count(20))
}
