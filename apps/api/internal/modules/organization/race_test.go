package organization_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
)

// requireOneSuccess checks that one call won and that each other one got the error.
func requireOneSuccess(t *testing.T, errs []error, want error) {
	t.Helper()
	succeeded := 0
	for _, err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		require.ErrorIs(t, err, want)
	}
	require.Equal(t, 1, succeeded)
}

// requireDenied checks the 403 of a service method.
func requireDenied(t *testing.T, err error) {
	t.Helper()
	refused, ok := errors.AsType[*apierror.ErrorBody](err)
	require.True(t, ok, "%v", err)
	require.Equal(t, apierror.CodePermissionDenied, refused.Code)
}

// rollback ends a holder that a failed test left open. Without it the close of the pool would hang.
func rollback(t *testing.T, tx pgx.Tx) {
	t.Helper()
	_ = tx.Rollback(context.WithoutCancel(t.Context())) // an error after the commit
}
