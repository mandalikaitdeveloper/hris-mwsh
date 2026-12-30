package testkit

import (
	"context"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
)

type counterKey struct{}

// CountStatements returns the number of statements that fn sends through the App pool with its context (T09).
func CountStatements(ctx context.Context, fn func(ctx context.Context)) int64 {
	var count atomic.Int64
	fn(context.WithValue(ctx, counterKey{}, &count))
	return count.Load()
}

// statementCounter counts per context, so parallel tests do not see each other.
type statementCounter struct{}

func (statementCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	if count, ok := ctx.Value(counterKey{}).(*atomic.Int64); ok {
		count.Add(1)
	}
	return ctx
}

func (statementCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}
