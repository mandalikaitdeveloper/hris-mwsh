package company_test

import (
	"context"
	"net/netip"
	"slices"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/jobs"
	"hris/api/internal/platform/testkit"
)

type logoFixture struct {
	kit  *testkit.DB
	fake *filestore.Fake
	svc  *company.Service
	act  actor.Actor
	id   uuid.UUID
}

func newLogoFixture(t *testing.T) logoFixture {
	t.Helper()
	kit, fake := testkit.NewDB(t), filestore.NewFake()
	inserter, err := jobs.NewInserter(kit.App)
	require.NoError(t, err)
	files := filestore.New(filestore.Deps{Pool: kit.App, Storage: fake, Jobs: inserter})
	return logoFixture{
		kit: kit, fake: fake, act: newActor(t, kit), id: kit.NewCompany(t),
		svc: company.New(company.Deps{Pool: kit.App, Limiter: newLimiter(t), Files: files}),
	}
}

// send starts an upload and does the PUT of the browser.
func (f logoFixture) send(t *testing.T, shade uint8) uuid.UUID {
	t.Helper()
	data := pngOf(t, drawing(shade))
	upload, err := f.svc.StartLogo(t.Context(), f.act, netip.MustParseAddr("203.0.113.7"), f.id,
		company.CompanyLogoUploadInput{ContentType: pngType, Size: int64(len(data))})
	require.NoError(t, err)
	require.NoError(t, f.fake.Upload(upload.URL, pngType, data))
	return upload.ID
}

func (f logoFixture) shownKey(t *testing.T) string {
	t.Helper()
	var key string
	require.NoError(t, f.kit.Owner.QueryRow(t.Context(), `SELECT logo_key FROM companies WHERE id = $1`, f.id).Scan(&key))
	return key
}

func TestTenCompletionsOfOneUploadShowTheLogoOnce(t *testing.T) {
	f := newLogoFixture(t)
	upload := f.send(t, 1)

	completed := tenAtOnce(t, func(int) error {
		_, err := f.svc.CompleteLogo(t.Context(), f.act, netip.MustParseAddr("203.0.113.7"), f.id, upload)
		return err
	}, filestore.ErrUploadCompleted)

	require.Equal(t, 1, completed)
	require.Contains(t, f.fake.Keys(), f.shownKey(t), "a refused completion deletes no shown object")
	require.Equal(t, []string{"company.logo_upload_started", "company.logo_changed"}, f.kit.AuditActions(t, f.id))
	require.Len(t, deletedLater(t, f.kit, f.id), 1, "the temporary object, once")
}

// The held row makes the overlap certain: all ten completions reach the last transaction before one can end.
func TestTenLogosAtOnceLeaveNoLostObject(t *testing.T) {
	f := newLogoFixture(t)
	uploads := make([]uuid.UUID, 10)
	for i := range uploads {
		uploads[i] = f.send(t, uint8(i))
	}
	holder, err := f.kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM companies WHERE id = $1 FOR UPDATE`, f.id)
	require.NoError(t, err)
	wait := startTen(func(i int) error {
		_, err := f.svc.CompleteLogo(t.Context(), f.act, netip.MustParseAddr("203.0.113.7"), f.id, uploads[i])
		return err
	})
	f.kit.WaitForLockWaiters(t, 10)

	require.NoError(t, holder.Commit(t.Context()))

	require.Equal(t, 10, successes(t, wait))
	left := slices.DeleteFunc(f.fake.Keys(), func(key string) bool { return slices.Contains(deletedLater(t, f.kit, f.id), key) })
	require.Equal(t, []string{f.shownKey(t)}, left, "each other object has its delete job")
}

func TestTenRemovalsRemoveTheLogoOnce(t *testing.T) {
	f := newLogoFixture(t)
	_, err := f.svc.CompleteLogo(t.Context(), f.act, netip.MustParseAddr("203.0.113.7"), f.id, f.send(t, 1))
	require.NoError(t, err)
	key := f.shownKey(t)

	removed := tenAtOnce(t, func(int) error { return f.svc.RemoveLogo(t.Context(), f.act, f.id) })

	require.Equal(t, 10, removed)
	require.Len(t, slices.DeleteFunc(deletedLater(t, f.kit, f.id), func(k string) bool { return k != key }), 1)
	require.Equal(t, 1, f.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'company.logo_removed' AND changed = '{logo}'`))
}

// Each call is another Account of one office. A file above the limit is counted and needs no row.
func TestTheStartHasALimitPerClientAddress(t *testing.T) {
	f := newLogoFixture(t)
	call := func(address string) error {
		_, err := f.svc.StartLogo(t.Context(), actor.Actor{AccountID: uuid.NewV7()}, netip.MustParseAddr(address), f.id,
			company.CompanyLogoUploadInput{ContentType: pngType, Size: maxLogo + 1})
		return err
	}

	for range 60 {
		require.ErrorIs(t, call("203.0.113.7"), company.ErrLogoTooLarge)
	}

	require.ErrorContains(t, call("203.0.113.7"), "rate_limited")
	require.ErrorIs(t, call("203.0.113.8"), company.ErrLogoTooLarge)
}

// The counter comes first, so an unknown upload is enough.
func TestTheCompletionHasALimitPerClientAddress(t *testing.T) {
	f := newLogoFixture(t)
	call := func(address string) error {
		_, err := f.svc.CompleteLogo(t.Context(), actor.Actor{AccountID: uuid.NewV7()}, netip.MustParseAddr(address), f.id, uuid.NewV7())
		return err
	}

	for range 60 {
		require.ErrorIs(t, call("203.0.113.7"), filestore.ErrUploadNotFound)
	}

	require.ErrorContains(t, call("203.0.113.7"), "rate_limited")
	require.ErrorIs(t, call("203.0.113.8"), filestore.ErrUploadNotFound)
}

// The session answer holds the logo of each Company of the person.
func TestLogoURLsNameEachCompanyWithALogoWithoutAQuery(t *testing.T) {
	f := newLogoFixture(t)
	f.kit.NewCompany(t) // without a logo
	_, err := f.svc.CompleteLogo(t.Context(), f.act, netip.MustParseAddr("203.0.113.7"), f.id, f.send(t, 1))
	require.NoError(t, err)
	want := map[uuid.UUID]string{f.id: "fake://get/" + f.shownKey(t)}

	var all, named []company.Company
	var one company.Company
	require.NoError(t, db.InTx(t.Context(), f.kit.App, func(ctx context.Context, tx pgx.Tx) (err error) {
		if all, err = f.svc.ListActive(ctx, tx); err != nil {
			return err
		}
		if named, err = f.svc.ListActiveOf(ctx, tx, []uuid.UUID{f.id}); err != nil {
			return err
		}
		one, err = f.svc.Get(ctx, tx, f.id)
		return err
	}))

	require.Len(t, all, 2)
	statements := testkit.CountStatements(t.Context(), func(ctx context.Context) {
		require.Equal(t, want, f.svc.LogoURLs(ctx, all))
		require.Equal(t, want, f.svc.LogoURLs(ctx, named))
		require.Equal(t, want, f.svc.LogoURLs(ctx, []company.Company{one}))
		require.Empty(t, f.svc.LogoURLs(ctx, nil))
	})
	require.Zero(t, statements)
}
