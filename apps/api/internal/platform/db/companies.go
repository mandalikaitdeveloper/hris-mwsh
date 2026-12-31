package db

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Companies sets one Company after the other in the transaction of InCompanies.
type Companies struct {
	tx  pgx.Tx
	set bool
}

// InCompanies runs fn in one transaction that works in several Companies, one after the other and never two at once.
// fn itself runs without a Company, as in InTx; each step of companies.In sees one Company, as in InCompany.
//
// It is an exception to "one transaction per Company" (ADR 0008) for setup work, where a half result would mislead.
// ADR 0025 names its four callers, and a test keeps the list closed. A step costs two statements, so the caller bounds
// the number of Companies.
func InCompanies(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx, companies *Companies) error) error {
	return InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, tx, &Companies{tx: tx})
	})
}

// In runs one step that sees only the rows of the Company, and then clears the Company. An error of fn ends the whole
// work: return it, because a later step is refused.
func (c *Companies) In(ctx context.Context, companyID uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	if companyID == uuid.Nil() {
		return errors.New("a step across Companies names no Company")
	}
	if c.set {
		return errors.New("a step across Companies started while another Company is set")
	}
	c.set = true
	if err := set(ctx, c.tx, companySetting, companyID.String()); err != nil {
		return err
	}
	if err := fn(ctx, c.tx); err != nil {
		return err
	}
	if err := set(ctx, c.tx, companySetting, ""); err != nil {
		return err
	}
	c.set = false
	return nil
}
