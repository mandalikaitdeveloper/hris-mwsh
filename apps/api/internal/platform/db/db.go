// Package db opens the pools and owns every transaction (D03, D16, S22).
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/platform/apierror"
)

const (
	statementTimeout = 10 * time.Second
	idleInTxTimeout  = 15 * time.Second
	listTimeout      = 5 * time.Second
	// acquireTimeout sheds load: a request that finds no free connection answers 503 instead of joining a queue (C09).
	acquireTimeout = 3 * time.Second
	attempts       = 3
)

const (
	companySetting = "app.company_id"
	accountSetting = "app.account_id"
)

// Open makes the pool of a runtime process and refuses a role that can pass the policies.
func Open(ctx context.Context, url string, maxConns int32, options ...func(*pgxpool.Config)) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("database url is not valid") // the cause can quote the password
	}
	config.MaxConns = maxConns
	config.ConnConfig.RuntimeParams["statement_timeout"] = milliseconds(statementTimeout)
	config.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = milliseconds(idleInTxTimeout)
	for _, option := range options {
		option(config)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err := CheckRole(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// rowQuerier is a pool, or the transaction in which a test tries out a role.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// CheckRole fails when the role bypasses row level security or owns a table (ADR 0009). The same holds for every
// role that it is a member of: it can switch to that role or use its rights. So 'MEMBER' counts each membership,
// also one without SET or INHERIT. A role is a member of itself, so this covers the role too.
func CheckRole(ctx context.Context, conn rowQuerier) error {
	var unsafe bool
	err := conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pg_roles r
			WHERE pg_has_role(current_user, r.oid, 'MEMBER')
			  AND (r.rolsuper OR r.rolbypassrls
			       OR EXISTS (SELECT 1 FROM pg_class c WHERE c.relowner = r.oid AND c.relkind IN ('r', 'p'))))`).Scan(&unsafe)
	if err != nil {
		return fmt.Errorf("check database role: %w", err)
	}
	if unsafe {
		return errors.New("the database role bypasses row level security or owns a table; use hris_app")
	}
	return nil
}

// InCompany runs fn in one transaction that sees only the rows of the Company.
func InCompany(ctx context.Context, pool *pgxpool.Pool, companyID uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return run(ctx, pool, pgx.TxOptions{}, companyID, 0, fn)
}

// InTx runs fn in one transaction without a Company. Company tables look empty in it.
func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return run(ctx, pool, pgx.TxOptions{}, uuid.Nil(), 0, fn)
}

// ListRead runs one list read on one snapshot with a short time limit (ADR 0004). A Group list passes the nil UUID.
func ListRead(ctx context.Context, pool *pgxpool.Pool, companyID uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	return run(ctx, pool, options, companyID, listTimeout, fn)
}

// InAccount runs fn in one read-only transaction that sees the rows of one Account in every Company (ADR 0022).
// Only the module auth calls it, for an Account that proved itself: by a live session, at a sign-in by the
// password, or by a working access link.
func InAccount(ctx context.Context, pool *pgxpool.Pool, accountID uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	options := pgx.TxOptions{AccessMode: pgx.ReadOnly}
	return run(ctx, pool, options, uuid.Nil(), 0, func(ctx context.Context, tx pgx.Tx) error {
		if err := set(ctx, tx, accountSetting, accountID.String()); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

// Target names the Account that somebody acts on, and the Company of the actor. A Group actor has no Company.
type Target struct {
	AccountID uuid.UUID
	CompanyID uuid.UUID
}

// InAccountThenCompany is the one transaction of the check of the rights of a target (auth flow, "Rights of a
// target"). The account part sees the rows of the target in every Company. It can also write, so it can lock the
// row of the target first. A sign-in to the HR app uses it too, to lock the row and then to read the own roles
// without a Company. Then the company part sees the rows of the Company only. The two settings are never set
// at the same time, so neither part can widen what the other one reads.
func InAccountThenCompany(ctx context.Context, pool *pgxpool.Pool, target Target, account, company func(ctx context.Context, tx pgx.Tx) error) error {
	return InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := set(ctx, tx, accountSetting, target.AccountID.String()); err != nil {
			return err
		}
		if err := account(ctx, tx); err != nil {
			return err
		}
		if err := set(ctx, tx, accountSetting, ""); err != nil {
			return err
		}
		if target.CompanyID != uuid.Nil() {
			if err := set(ctx, tx, companySetting, target.CompanyID.String()); err != nil {
				return err
			}
		}
		return company(ctx, tx)
	})
}

// set limits the value to the transaction, so a pooled connection never keeps it.
func set(ctx context.Context, tx pgx.Tx, name, value string) error {
	if _, err := tx.Exec(ctx, `SELECT set_config($1, $2, true)`, name, value); err != nil {
		return fmt.Errorf("set %s: %w", name, err)
	}
	return nil
}

// run repeats the whole transaction after a deadlock or a serialization failure: PostgreSQL rolled it back completely.
// So fn holds no effect outside tx (D03) and sets its results again on each call.
func run(ctx context.Context, pool *pgxpool.Pool, options pgx.TxOptions, companyID uuid.UUID, limit time.Duration, fn func(ctx context.Context, tx pgx.Tx) error) error {
	for attempt := 1; ; attempt++ {
		err := once(ctx, pool, options, companyID, limit, fn)
		if attempt == attempts || !isRetryable(err) {
			return err
		}
		slog.WarnContext(ctx, "transaction repeated", "request_id", apierror.RequestID(ctx), "attempt", attempt)
		select {
		case <-time.After(rand.N(time.Duration(attempt) * 50 * time.Millisecond)): //nolint:gosec // jitter needs no secret randomness
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func isRetryable(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (pgErr.Code == "40P01" || pgErr.Code == "40001")
}

func acquire(ctx context.Context, pool *pgxpool.Pool) (*pgxpool.Conn, error) {
	waitCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	conn, err := pool.Acquire(waitCtx)
	if err == nil {
		return conn, nil
	}
	if waitCtx.Err() != nil && ctx.Err() == nil {
		return nil, apierror.Overloaded()
	}
	return nil, fmt.Errorf("acquire connection: %w", err)
}

func once(ctx context.Context, pool *pgxpool.Pool, options pgx.TxOptions, companyID uuid.UUID, limit time.Duration, fn func(ctx context.Context, tx pgx.Tx) error) error {
	conn, err := acquire(ctx, pool)
	if err != nil {
		return err
	}
	defer conn.Release()
	return pgx.BeginTxFunc(ctx, conn, options, func(tx pgx.Tx) error {
		if companyID != uuid.Nil() {
			if err := set(ctx, tx, companySetting, companyID.String()); err != nil {
				return err
			}
		}
		if limit > 0 {
			if err := set(ctx, tx, "statement_timeout", milliseconds(limit)); err != nil {
				return err
			}
		}
		return fn(ctx, tx)
	})
}

// IsConstraint reports whether err is a violation of the named constraint or unique index.
func IsConstraint(err error, name string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.ConstraintName == name
}

func milliseconds(d time.Duration) string { return fmt.Sprint(d.Milliseconds()) }
