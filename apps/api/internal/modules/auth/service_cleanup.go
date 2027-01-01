package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/db"
)

// How long an ended row stays (D11, docs/modules/auth/data.md → Delete strategy).
const (
	endedKeptFor  = 30 * 24 * time.Hour // sessions, access links, trusted devices: support asks about a recent sign-in
	oneUseKeptFor = 24 * time.Hour      // challenges and handoff keys: no later use
	cleanupBatch  = 1000                // rows of one statement, which holds its locks until its commit
)

// CleanupResult counts the rows that one run deleted.
type CleanupResult struct {
	HandoffKeys, Sessions, AccessLinks, TrustedDevices, Challenges int64
}

// Cleanup deletes the ended rows of the sign-in. It is safe to repeat (J03): only the age of a row decides. After an
// error, the result counts the batches that are committed. It writes no audit entry: the end of each row was the event.
func (s *Service) Cleanup(ctx context.Context) (CleanupResult, error) {
	var result CleanupResult
	// Conversions of constants: the compiler refuses one that overflows.
	const (
		ended  = int32(endedKeptFor / time.Minute)
		oneUse = int32(oneUseKeptFor / time.Minute)
		idle   = int32(employeeIdle / time.Minute)
	)
	// The handoff keys go before their sessions (foreign key).
	steps := []struct {
		deleted *int64
		delete  func(context.Context, pgx.Tx) (int64, error)
	}{
		{&result.HandoffKeys, func(ctx context.Context, tx pgx.Tx) (int64, error) {
			return deleteEndedHandoffKeys(ctx, tx,
				store.DeleteEndedHandoffKeysParams{KeptMinutes: oneUse, Batch: cleanupBatch})
		}},
		{&result.Sessions, func(ctx context.Context, tx pgx.Tx) (int64, error) {
			return deleteEndedSessions(ctx, tx, store.DeleteEndedSessionsParams{
				IdleMinutes: idle, KeptMinutes: ended, Batch: cleanupBatch,
			})
		}},
		{&result.AccessLinks, func(ctx context.Context, tx pgx.Tx) (int64, error) {
			return deleteEndedAccessLinks(ctx, tx,
				store.DeleteEndedAccessLinksParams{KeptMinutes: ended, Batch: cleanupBatch})
		}},
		{&result.TrustedDevices, func(ctx context.Context, tx pgx.Tx) (int64, error) {
			return deleteEndedTrustedDevices(ctx, tx,
				store.DeleteEndedTrustedDevicesParams{KeptMinutes: ended, Batch: cleanupBatch})
		}},
		{&result.Challenges, func(ctx context.Context, tx pgx.Tx) (int64, error) {
			return deleteEndedChallenges(ctx, tx,
				store.DeleteEndedChallengesParams{KeptMinutes: oneUse, Batch: cleanupBatch})
		}},
	}
	for _, step := range steps {
		// A full batch can leave more rows.
		for size := int64(cleanupBatch); size == cleanupBatch; {
			err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
				var err error
				size, err = step.delete(ctx, tx)
				return err
			})
			if err != nil {
				return result, err
			}
			*step.deleted += size
		}
	}
	return result, nil
}
