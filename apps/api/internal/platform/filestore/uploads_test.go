package filestore_test

import (
	"context"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/jobs"
	"hris/api/internal/platform/testkit"
)

type fixture struct {
	kit     *testkit.DB
	fake    *filestore.Fake
	files   *filestore.Files
	company uuid.UUID
	account uuid.UUID
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	kit := testkit.NewDB(t)
	inserter, err := jobs.NewInserter(kit.App)
	require.NoError(t, err)
	fake := filestore.NewFake()
	return fixture{
		kit: kit, fake: fake,
		files:   filestore.New(filestore.Deps{Pool: kit.App, Storage: fake, Jobs: inserter}),
		company: kit.NewCompany(t), account: kit.NewAccount(t),
	}
}

func (f fixture) inCompany(t *testing.T, company uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	t.Helper()
	return db.InCompany(t.Context(), f.kit.App, company, fn)
}

// start prepares and stores one upload, as the start operation of a module does.
func (f fixture) start(t *testing.T) filestore.Upload {
	t.Helper()
	upload, _, err := f.files.Prepare(t.Context(), filestore.NewUpload{
		CompanyID: f.company, AccountID: f.account, Purpose: filestore.PurposeCompanyLogo, ContentType: "image/png", Size: 4,
	})
	require.NoError(t, err)
	require.NoError(t, f.inCompany(t, f.company, func(ctx context.Context, tx pgx.Tx) error {
		return f.files.Save(ctx, tx, upload)
	}))
	return upload
}

func (f fixture) find(t *testing.T, company, account, id uuid.UUID) (filestore.Upload, error) {
	t.Helper()
	var found filestore.Upload
	err := f.inCompany(t, company, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		found, err = f.files.Find(ctx, tx, filestore.UploadRef{
			ID: id, CompanyID: company, AccountID: account, Purpose: filestore.PurposeCompanyLogo,
		})
		return err
	})
	return found, err
}

func (f fixture) complete(t *testing.T, upload filestore.Upload) error {
	t.Helper()
	return f.inCompany(t, f.company, func(ctx context.Context, tx pgx.Tx) error {
		return f.files.Complete(ctx, tx, upload)
	})
}

func TestAnUploadGetsRandomKeysBelowItsCompanyAndASignedPut(t *testing.T) {
	f := newFixture(t)

	upload, signed, err := f.files.Prepare(t.Context(), filestore.NewUpload{
		CompanyID: f.company, AccountID: f.account, Purpose: filestore.PurposeCompanyLogo, ContentType: "image/png", Size: 4,
	})
	require.NoError(t, err)

	require.Regexp(t, "^"+f.company.String()+"/uploads/[0-9a-f-]{36}$", upload.TemporaryKey)
	require.Regexp(t, "^"+f.company.String()+"/[0-9a-f-]{36}$", upload.FinalKey)
	require.NoError(t, f.fake.Upload(signed.URL, "image/png", []byte("1234")))
	require.Equal(t, []string{upload.TemporaryKey}, f.fake.Keys())
	require.Zero(t, f.kit.Count(t, `SELECT count(*) FROM file_uploads`), "Prepare writes nothing")
}

func TestWithoutStorageAStartStoresNothing(t *testing.T) {
	f := newFixture(t)
	off := filestore.New(filestore.Deps{Pool: f.kit.App})

	_, _, err := off.Prepare(t.Context(), filestore.NewUpload{
		CompanyID: f.company, AccountID: f.account, Purpose: filestore.PurposeCompanyLogo, ContentType: "image/png", Size: 4,
	})

	require.ErrorIs(t, err, filestore.ErrUnavailable)
}

func TestFindGivesTheOwnUploadOfTheCompanyOnly(t *testing.T) {
	f := newFixture(t)
	upload := f.start(t)

	found, err := f.find(t, f.company, f.account, upload.ID)
	require.NoError(t, err)
	require.Equal(t, upload, found)

	for name, ref := range map[string][3]uuid.UUID{
		"unknown":         {f.company, f.account, uuid.NewV7()},
		"another account": {f.company, f.kit.NewAccount(t), upload.ID},
		"another company": {f.kit.NewCompany(t), f.account, upload.ID},
	} {
		_, err := f.find(t, ref[0], ref[1], ref[2])
		require.ErrorIs(t, err, filestore.ErrUploadNotFound, name)
	}

	_, err = f.kit.Owner.Exec(t.Context(),
		`UPDATE file_uploads SET created_at = now() - interval '10 minutes', expires_at = now() - interval '1 second'`)
	require.NoError(t, err)
	_, err = f.find(t, f.company, f.account, upload.ID)
	require.ErrorIs(t, err, filestore.ErrUploadNotFound, "expired")
}

// The policy alone keeps another Company out, also when a query names the right company_id (T10, D16).
func TestThePolicyHidesTheUploadFromAnotherCompany(t *testing.T) {
	f := newFixture(t)
	upload := f.start(t)

	err := f.inCompany(t, f.kit.NewCompany(t), func(ctx context.Context, tx pgx.Tx) error {
		_, err := f.files.Find(ctx, tx, filestore.UploadRef{
			ID: upload.ID, CompanyID: f.company, AccountID: f.account, Purpose: filestore.PurposeCompanyLogo,
		})
		return err
	})

	require.ErrorIs(t, err, filestore.ErrUploadNotFound)
}

func TestOfTenCompletionsAtOnceOneSucceeds(t *testing.T) {
	f := newFixture(t)
	upload := f.start(t)

	results := make(chan error, 10)
	var group sync.WaitGroup
	for range 10 {
		group.Go(func() {
			results <- db.InCompany(t.Context(), f.kit.App, f.company, func(ctx context.Context, tx pgx.Tx) error {
				return f.files.Complete(ctx, tx, upload)
			})
		})
	}
	group.Wait()
	close(results)

	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
			continue
		}
		require.ErrorIs(t, err, filestore.ErrUploadCompleted)
	}
	require.Equal(t, 1, succeeded)
	_, err := f.find(t, f.company, f.account, upload.ID)
	require.ErrorIs(t, err, filestore.ErrUploadCompleted)
}

func TestACompletionOfARemovedRowIsNotFound(t *testing.T) {
	f := newFixture(t)
	upload := f.start(t)
	upload.ID = uuid.NewV7()

	require.ErrorIs(t, f.complete(t, upload), filestore.ErrUploadNotFound)
}

// The SDK signs no content length for a size of 0 or less, so such a transfer would have no limit (S19, S06).
func TestPrepareRefusesASizeOfZeroOrLess(t *testing.T) {
	fake := filestore.NewFake()
	files := filestore.New(filestore.Deps{Storage: fake})

	for _, size := range []int64{0, -1} {
		upload, signed, err := files.Prepare(t.Context(), filestore.NewUpload{
			CompanyID: uuid.New(), AccountID: uuid.New(), Purpose: filestore.PurposeCompanyLogo, ContentType: "image/png", Size: size,
		})

		require.Error(t, err, size)
		require.Zero(t, upload, size)
		require.Zero(t, signed, "no address is signed")
	}
}
