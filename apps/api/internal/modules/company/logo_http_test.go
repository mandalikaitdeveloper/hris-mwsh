package company_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/testkit"
)

func TestALogoShowsAfterItsCompletionInBothModes(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	rina := groupAdmin(t, app)

	for name, group := range map[string]bool{"group": true, "company": false} {
		t.Run(name, func(t *testing.T) {
			added := rina.add(t, name, "PT "+name)
			person, logo := rina, logoOf(added.ID)
			if !group {
				person, logo = companyAdmin(t, app, added.ID), ownLogo
			}
			require.Nil(t, added.LogoURL)

			upload := person.startLogo(t, logo, pngType, len(pngOf(t, drawing(1))))
			require.WithinDuration(t, time.Now().Add(5*time.Minute), upload.ExpiresAt, time.Minute)
			require.Equal(t, map[string]string{"Content-Type": pngType}, upload.Headers)
			require.NoError(t, fake.Upload(upload.URL, pngType, pngOf(t, drawing(1))))
			require.Nil(t, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK).LogoURL, "nobody sees it before the check")
			shown := decode[company.CompanyDTO](t, person.completeLogo(t, logo, upload.ID), http.StatusOK)

			// The version stays, so the open form beside the logo can still be saved.
			want := added
			want.LogoURL, want.UpdatedAt = shown.LogoURL, shown.UpdatedAt
			require.Equal(t, want, shown)
			require.Equal(t, uploadKey(t, app.DB, "final_key", upload.ID), logoKey(shown))
			require.Equal(t, shown, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK))
			row := rina.list(t, "?q="+name).Items[0]
			require.Equal(t, shown.LogoURL, row.LogoURL)
			require.Equal(t, []string{uploadKey(t, app.DB, "temporary_key", upload.ID)}, deletedLater(t, app.DB, added.ID))
			require.Equal(t, []string{"company.added", "company.logo_upload_started", "company.logo_changed"}, app.AuditActions(t, added.ID))
			require.Equal(t, 2, app.Count(t, `
				SELECT count(*) FROM audit_logs WHERE company_id = $1 AND action LIKE 'company.logo%'
				  AND details = jsonb_build_object('upload_id', $2::text)`, added.ID, upload.ID.String()))
		})
	}
}

// The rewrite drops the place and the device of a photo, and keeps the clear background of a logo.
func TestTheStoredLogoIsRewritten(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	rina := groupAdmin(t, app)
	logo := logoOf(rina.add(t, "PTA", "PT A").ID)
	photo, mark := jpegOf(t, drawing(1)), pngOf(t, drawing(1))
	secret := []byte("GPS-RAHASIA")
	exif := append([]byte{0xff, 0xe1, 0, byte(2 + 6 + len(secret))}, append([]byte("Exif\x00\x00"), secret...)...)
	photo = slices.Concat(photo[:2], exif, photo[2:])
	mark = slices.Concat(mark[:33], pngChunk("tEXt", slices.Concat([]byte("Place\x00"), secret)), mark[33:], secret)

	jpegLogo := stored(t, fake, rina.setLogo(t, fake, logo, jpegType, photo))
	require.Equal(t, jpegType, http.DetectContentType(jpegLogo))
	require.NotContains(t, string(jpegLogo), string(secret))

	pngLogo := stored(t, fake, rina.setLogo(t, fake, logo, pngType, mark))
	require.Equal(t, pngType, http.DetectContentType(pngLogo))
	require.NotContains(t, string(pngLogo), string(secret))
	img, err := png.Decode(bytes.NewReader(pngLogo))
	require.NoError(t, err)
	_, _, _, left := img.At(0, 0).RGBA()
	_, _, _, right := img.At(7, 7).RGBA()
	require.Zero(t, left)
	require.Equal(t, uint32(0xffff), right)
}

func pngChunk(kind string, data []byte) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	named := append([]byte(kind), data...)
	return binary.BigEndian.AppendUint32(append(out, named...), crc32.ChecksumIEEE(named))
}

// pngHeader is the start of a PNG of this size. Only a check before the full decode can refuse it for its size.
func pngHeader(width, height uint32) []byte {
	size := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, width), height)
	return slices.Concat([]byte("\x89PNG\r\n\x1a\n"), pngChunk("IHDR", append(size, 8, 6, 0, 0, 0)))
}

// AC8: the bytes decide, never the name or the announced type (BR8).
func TestAFileThatIsNoImageIsRefusedAndTheOldLogoStays(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	mine := app.NewCompany(t)
	sari := companyAdmin(t, app, mine)
	old := sari.setLogo(t, fake, ownLogo, pngType, pngOf(t, drawing(1)))

	for name, c := range map[string]struct {
		data    []byte
		message string
	}{
		"text":            {[]byte("ini teks biasa"), "JPEG atau PNG"},
		"html":            {[]byte("<html><script>alert(1)</script></html>"), "JPEG atau PNG"},
		"gif":             {[]byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), "JPEG atau PNG"},
		"half a png":      {pngOf(t, drawing(1))[:60], "JPEG atau PNG"},
		"half a jpeg":     {jpegOf(t, drawing(1))[:200], "JPEG atau PNG"},
		"too many pixels": {pngHeader(4001, 4000), "16 juta piksel"},
		"huge pixels":     {pngHeader(1<<31-1, 1<<31-1), "JPEG atau PNG"}, // the decoder refuses the size itself
		"at the limit":    {pngHeader(4000, 4000), "JPEG atau PNG"},       // enough room, but the rest is missing
	} {
		t.Run(name, func(t *testing.T) {
			upload := sari.sendLogo(t, fake, ownLogo, pngType, c.data)

			found := testkit.RequireError(t, sari.completeLogo(t, ownLogo, upload.ID),
				http.StatusUnprocessableEntity, apierror.CodeValidationFailed)

			require.Equal(t, "file", found.Details[0].Path)
			require.Contains(t, found.Details[0].Message, c.message)
			require.NotContains(t, fake.Keys(), uploadKey(t, app.DB, "final_key", upload.ID))
			require.Equal(t, old, decode[company.CompanyDTO](t, sari.get(t, ownProfile), http.StatusOK))
		})
	}
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'company.logo_changed'`))
}

func TestTheStartRefusesAnotherTypeOrSize(t *testing.T) {
	app := testkit.NewApp(t, testkit.WithFileStorage(filestore.NewFake()))
	sari := companyAdmin(t, app, app.NewCompany(t))
	start := func(contentType string, size any) testkit.Response {
		return sari.do(t, http.MethodPost, ownLogo+"/uploads", body{"content_type": contentType, "size": size})
	}

	testkit.RequireError(t, start(pngType, maxLogo+1), http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge)
	for _, size := range []any{0, -1, 1.5, uint64(1) << 53} {
		found := testkit.RequireError(t, start(pngType, size), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Equal(t, "size", found.Details[0].Path)
	}
	for _, contentType := range []string{"image/svg+xml", "text/html", ""} {
		found := testkit.RequireError(t, start(contentType, 1), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Equal(t, "content_type", found.Details[0].Path)
	}
	require.Zero(t, app.Count(t, `SELECT count(*) FROM file_uploads`))
	require.Zero(t, app.Count(t, `SELECT count(*) FROM audit_logs`))
	require.Equal(t, http.StatusCreated, start(pngType, maxLogo).Status)
}

// AB3: the storage refuses more bytes than announced. A storage that does not is no way around the limit.
func TestMoreBytesThanAnnouncedAreRefused(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	sari := companyAdmin(t, app, app.NewCompany(t))
	image := pngOf(t, drawing(1))
	upload := sari.startLogo(t, ownLogo, pngType, len(image)-1)
	require.Error(t, fake.Upload(upload.URL, pngType, image))
	require.NoError(t, fake.Put(t.Context(), uploadKey(t, app.DB, "temporary_key", upload.ID), pngType, image))

	res := sari.completeLogo(t, ownLogo, upload.ID)

	testkit.RequireError(t, res, http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge)
	require.Nil(t, decode[company.CompanyDTO](t, sari.get(t, ownProfile), http.StatusOK).LogoURL)
}

// AB1: an upload belongs to its Company and to the Account that started it (S09).
func TestAnUploadIsUnknownToEverybodyElse(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	mine, other := app.NewCompany(t), app.NewCompany(t)
	rina := groupAdmin(t, app)
	upload := rina.sendLogo(t, fake, logoOf(other), pngType, pngOf(t, drawing(1)))
	expired := rina.sendLogo(t, fake, logoOf(other), pngType, pngOf(t, drawing(1)))
	_, err := app.Owner.Exec(t.Context(), `
		UPDATE file_uploads SET created_at = now() - interval '6 minutes', expires_at = now() - interval '1 second' WHERE id = $1`, expired.ID)
	require.NoError(t, err)

	for name, res := range map[string]testkit.Response{
		"another Company, own mode":   companyAdmin(t, app, mine).completeLogo(t, ownLogo, upload.ID),
		"another Company, Group mode": rina.completeLogo(t, logoOf(mine), upload.ID),
		"another Account":             companyAdmin(t, app, other).completeLogo(t, ownLogo, upload.ID),
		"an expired one":              rina.completeLogo(t, logoOf(other), expired.ID),
		"an unknown one":              rina.completeLogo(t, logoOf(other), uuid.NewV7()),
		"an unknown Company":          rina.completeLogo(t, logoOf(uuid.NewV7()), upload.ID),
		"start for an unknown one": rina.do(t, http.MethodPost, logoOf(uuid.NewV7())+"/uploads",
			body{"content_type": pngType, "size": 1}),
		"removal for an unknown one": rina.do(t, http.MethodDelete, logoOf(uuid.NewV7()), nil),
	} {
		require.Equal(t, http.StatusNotFound, res.Status, name)
	}
	require.Zero(t, app.Count(t, `SELECT count(*) FROM companies WHERE logo_key IS NOT NULL`))
	require.Equal(t, http.StatusOK, rina.completeLogo(t, logoOf(other), upload.ID).Status)
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM companies WHERE logo_key IS NOT NULL AND id = $1`, other))
}

// S09 in the Company mode: the header names another Company.
func TestACompanyAdminCannotTouchTheLogoOfAnotherCompany(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	mine, other := app.NewCompany(t), app.NewCompany(t)
	shown := companyAdmin(t, app, other).setLogo(t, fake, ownLogo, pngType, pngOf(t, drawing(1)))
	sari := companyAdmin(t, app, mine)
	sari.company = other

	for _, res := range []testkit.Response{
		sari.do(t, http.MethodPost, ownLogo+"/uploads", body{"content_type": pngType, "size": 1}),
		sari.completeLogo(t, ownLogo, uuid.NewV7()),
		sari.do(t, http.MethodDelete, ownLogo, nil),
	} {
		testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	}
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM companies WHERE id = $1 AND logo_key = $2`, other, logoKey(shown)))
}

// AB2: the signed address still works after the completion, but nobody reads its object again (BR8).
func TestAnUploadAddressThatIsUsedAgainChangesNothing(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	sari := companyAdmin(t, app, app.NewCompany(t))
	first, second := pngOf(t, drawing(1)), pngOf(t, drawing(9))
	require.Len(t, second, len(first), "the signature covers the size")
	upload := sari.sendLogo(t, fake, ownLogo, pngType, first)
	shown := decode[company.CompanyDTO](t, sari.completeLogo(t, ownLogo, upload.ID), http.StatusOK)
	before := stored(t, fake, shown)

	require.NoError(t, fake.Upload(upload.URL, pngType, second))
	res := sari.completeLogo(t, ownLogo, upload.ID)

	testkit.RequireError(t, res, http.StatusConflict, apierror.CodeInvalidState)
	require.Equal(t, shown, decode[company.CompanyDTO](t, sari.get(t, ownProfile), http.StatusOK))
	require.Equal(t, before, stored(t, fake, shown))
}

func TestACompletionBeforeTheTransferCanBeRepeated(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	sari := companyAdmin(t, app, app.NewCompany(t))
	image := pngOf(t, drawing(1))
	upload := sari.startLogo(t, ownLogo, pngType, len(image))

	testkit.RequireError(t, sari.completeLogo(t, ownLogo, upload.ID), http.StatusConflict, apierror.CodeInvalidState)

	require.NoError(t, fake.Upload(upload.URL, pngType, image))
	require.Equal(t, http.StatusOK, sari.completeLogo(t, ownLogo, upload.ID).Status)
}

func TestAReplacedAndARemovedLogoAreDeletedLater(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	mine := app.NewCompany(t)
	sari, rina := companyAdmin(t, app, mine), groupAdmin(t, app)
	first := sari.setLogo(t, fake, ownLogo, pngType, pngOf(t, drawing(1)))
	second := sari.setLogo(t, fake, ownLogo, jpegType, jpegOf(t, drawing(2)))
	require.NotEqual(t, logoKey(first), logoKey(second))
	require.Contains(t, deletedLater(t, app.DB, mine), logoKey(first))
	require.NotContains(t, deletedLater(t, app.DB, mine), logoKey(second))

	removed := sari.do(t, http.MethodDelete, ownLogo, nil)
	require.Equal(t, http.StatusNoContent, removed.Status)
	require.Empty(t, removed.Body)
	require.Contains(t, deletedLater(t, app.DB, mine), logoKey(second))
	require.Nil(t, decode[company.CompanyDTO](t, sari.get(t, ownProfile), http.StatusOK).LogoURL)

	// Without a logo nothing changes, so the log gets no entry.
	jobs, actions := deletedLater(t, app.DB, mine), app.AuditActions(t, mine)
	require.Equal(t, "company.logo_removed", actions[len(actions)-1])
	require.Equal(t, http.StatusNoContent, sari.do(t, http.MethodDelete, ownLogo, nil).Status)
	require.Equal(t, http.StatusNoContent, rina.do(t, http.MethodDelete, logoOf(mine), nil).Status)
	require.Equal(t, jobs, deletedLater(t, app.DB, mine))
	require.Equal(t, actions, app.AuditActions(t, mine))

	third := rina.setLogo(t, fake, logoOf(mine), pngType, pngOf(t, drawing(3)))
	require.Equal(t, http.StatusNoContent, rina.do(t, http.MethodDelete, logoOf(mine), nil).Status)
	require.Contains(t, deletedLater(t, app.DB, mine), logoKey(third))
}

func TestAnInactiveCompanyRefusesAChangeOfItsLogo(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	rina := groupAdmin(t, app)
	id := rina.add(t, "PTB", "PT B").ID
	shown := rina.setLogo(t, fake, logoOf(id), pngType, pngOf(t, drawing(1)))
	open := rina.sendLogo(t, fake, logoOf(id), pngType, pngOf(t, drawing(2)))
	require.Equal(t, http.StatusOK, rina.do(t, http.MethodPost, detail(id)+"/deactivate", body{"reason": "other", "version": 1}).Status)
	actions := app.AuditActions(t, id)

	for _, res := range []testkit.Response{
		rina.do(t, http.MethodPost, logoOf(id)+"/uploads", body{"content_type": pngType, "size": 1}),
		rina.completeLogo(t, logoOf(id), open.ID),
		rina.do(t, http.MethodDelete, logoOf(id), nil),
	} {
		testkit.RequireError(t, res, http.StatusConflict, apierror.CodeInvalidState)
	}
	require.Equal(t, shown.LogoURL, decode[company.CompanyDTO](t, rina.get(t, detail(id)), http.StatusOK).LogoURL)
	require.Equal(t, actions, app.AuditActions(t, id))
}

// AC9: without a storage, a Company is saved and shows its initials (BR9).
func TestACompanyIsSavedWhileTheStorageIsOff(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)

	added := rina.add(t, "PTA", "PT A")
	res := rina.do(t, http.MethodPost, logoOf(added.ID)+"/uploads", body{"content_type": pngType, "size": 1})

	testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
	require.Equal(t, added, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK))
	require.Zero(t, app.Count(t, `SELECT count(*) FROM file_uploads`))
	require.Equal(t, []string{"company.added"}, app.AuditActions(t, added.ID))

	// A logo of an earlier storage has no address now. The answers stay open and show the initials.
	_, err := app.Owner.Exec(t.Context(), `UPDATE companies SET logo_key = 'x/y'`)
	require.NoError(t, err)
	require.Nil(t, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK).LogoURL)
	require.Nil(t, rina.list(t, "").Items[0].LogoURL)
}

// AC9 and BR9: a storage that fails in the completion keeps the old logo, and the same upload works later.
func TestAFailedCompletionKeepsTheOldLogoAndCanBeRepeated(t *testing.T) {
	storage := &faultyStorage{Fake: filestore.NewFake()}
	app := testkit.NewApp(t, testkit.WithFileStorage(storage))
	sari := companyAdmin(t, app, app.NewCompany(t))
	old := sari.setLogo(t, storage.Fake, ownLogo, pngType, pngOf(t, drawing(1)))
	upload := sari.sendLogo(t, storage.Fake, ownLogo, pngType, pngOf(t, drawing(2)))

	storage.getDown = true
	testkit.RequireError(t, sari.completeLogo(t, ownLogo, upload.ID), http.StatusServiceUnavailable, apierror.CodeUnavailable)
	storage.getDown, storage.putDown = false, true
	testkit.RequireError(t, sari.completeLogo(t, ownLogo, upload.ID), http.StatusServiceUnavailable, apierror.CodeUnavailable)

	require.Equal(t, old, decode[company.CompanyDTO](t, sari.get(t, ownProfile), http.StatusOK))
	storage.putDown = false
	require.Equal(t, http.StatusOK, sari.completeLogo(t, ownLogo, upload.ID).Status)
}

// The Company closes between the storage and the last transaction. The new object must not stay behind.
func TestAFailedTransactionDeletesTheNewObject(t *testing.T) {
	storage := &faultyStorage{Fake: filestore.NewFake()}
	app := testkit.NewApp(t, testkit.WithFileStorage(storage))
	mine := app.NewCompany(t)
	rina := groupAdmin(t, app)
	old := rina.setLogo(t, storage.Fake, logoOf(mine), pngType, pngOf(t, drawing(1)))
	upload := rina.sendLogo(t, storage.Fake, logoOf(mine), pngType, pngOf(t, drawing(2)))
	storage.afterPut = func() {
		_, err := app.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, mine)
		require.NoError(t, err)
	}

	res := rina.completeLogo(t, logoOf(mine), upload.ID)

	testkit.RequireError(t, res, http.StatusConflict, apierror.CodeInvalidState)
	require.NotContains(t, storage.Keys(), uploadKey(t, app.DB, "final_key", upload.ID))
	require.Contains(t, storage.Keys(), logoKey(old))
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM file_uploads WHERE id = $1 AND completed_at IS NULL`, upload.ID))
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'company.logo_changed'`))
}

// Another completion won, on a storage that let both of them write. Its object is the shown one and stays.
func TestACompletionThatComesSecondDeletesNoObject(t *testing.T) {
	storage := &faultyStorage{Fake: filestore.NewFake()}
	app := testkit.NewApp(t, testkit.WithFileStorage(storage))
	sari := companyAdmin(t, app, app.NewCompany(t))
	upload := sari.sendLogo(t, storage.Fake, ownLogo, pngType, pngOf(t, drawing(1)))
	storage.afterPut = func() {
		_, err := app.Owner.Exec(t.Context(), `UPDATE file_uploads SET completed_at = now()`)
		require.NoError(t, err)
	}

	res := sari.completeLogo(t, ownLogo, upload.ID)

	testkit.RequireError(t, res, http.StatusConflict, apierror.CodeInvalidState)
	require.Contains(t, storage.Keys(), uploadKey(t, app.DB, "final_key", upload.ID))
}

// After an error of the commit nobody knows whether the logo shows, so its object stays for the clean-up.
func TestAFailedCommitKeepsTheNewObject(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	sari := companyAdmin(t, app, app.NewCompany(t))
	upload := sari.sendLogo(t, fake, ownLogo, pngType, pngOf(t, drawing(1)))
	_, err := app.Owner.Exec(t.Context(), `
		CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused at the commit'; END $$;
		CREATE CONSTRAINT TRIGGER refuse AFTER UPDATE ON companies DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION refuse()`)
	require.NoError(t, err)

	res := sari.completeLogo(t, ownLogo, upload.ID)

	testkit.RequireError(t, res, http.StatusInternalServerError, apierror.CodeInternal)
	require.Contains(t, fake.Keys(), uploadKey(t, app.DB, "final_key", upload.ID))
}

func TestTheStartHasALimitPerAccount(t *testing.T) {
	app := testkit.NewApp(t, testkit.WithFileStorage(filestore.NewFake()))
	mine := app.NewCompany(t)
	first, second := companyAdmin(t, app, mine), companyAdmin(t, app, mine)

	for range 20 {
		first.startLogo(t, ownLogo, pngType, 1)
	}

	in := body{"content_type": pngType, "size": 1}
	testkit.RequireError(t, first.do(t, http.MethodPost, ownLogo+"/uploads", in), http.StatusTooManyRequests, apierror.CodeRateLimited)
	second.startLogo(t, ownLogo, pngType, 1)
	require.Equal(t, 21, app.Count(t, `SELECT count(*) FROM file_uploads`))
}

// L1 of the security review: a completion that fails can be repeated, and each one costs a read and a decode.
func TestTheCompletionHasALimitPerAccount(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	mine := app.NewCompany(t)
	first, second := companyAdmin(t, app, mine), companyAdmin(t, app, mine)
	broken := first.sendLogo(t, fake, ownLogo, pngType, []byte("ini teks biasa"))
	good := second.sendLogo(t, fake, ownLogo, pngType, pngOf(t, drawing(1)))

	for range 20 {
		testkit.RequireError(t, first.completeLogo(t, ownLogo, broken.ID), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	}

	testkit.RequireError(t, first.completeLogo(t, ownLogo, broken.ID), http.StatusTooManyRequests, apierror.CodeRateLimited)
	first.startLogo(t, ownLogo, pngType, 1) // the start has a counter of its own
	require.Equal(t, http.StatusOK, second.completeLogo(t, ownLogo, good.ID).Status)
}

func TestTheCompletionIsClosedWithoutTheLimiter(t *testing.T) {
	app := testkit.NewApp(t, testkit.WithRedisDown(), testkit.WithFileStorage(filestore.NewFake()))
	sari := companyAdmin(t, app, app.NewCompany(t))

	res := sari.completeLogo(t, ownLogo, uuid.NewV7())

	testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
}

// L2 of the security review: a noisy photo below 2 MB can become larger than that when it is written again.
func TestALogoThatGrowsAbove2MBIsRefused(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	sari := companyAdmin(t, app, app.NewCompany(t))
	noise := image.NewGray(image.Rect(0, 0, 1900, 1900))
	source := rand.New(rand.NewPCG(1, 2))
	for i := range noise.Pix {
		noise.Pix[i] = uint8(source.Uint32())
	}
	var photo bytes.Buffer
	require.NoError(t, jpeg.Encode(&photo, noise, &jpeg.Options{Quality: 60}))
	require.Less(t, photo.Len(), maxLogo)
	upload := sari.sendLogo(t, fake, ownLogo, jpegType, photo.Bytes())

	res := sari.completeLogo(t, ownLogo, upload.ID)

	found := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Equal(t, "file", found.Details[0].Path)
	require.Contains(t, found.Details[0].Message, "2 MB")
	require.NotContains(t, fake.Keys(), uploadKey(t, app.DB, "final_key", upload.ID))
}

func TestTheStartIsClosedWithoutTheLimiter(t *testing.T) {
	app := testkit.NewApp(t, testkit.WithRedisDown(), testkit.WithFileStorage(filestore.NewFake()))
	sari := companyAdmin(t, app, app.NewCompany(t))

	res := sari.do(t, http.MethodPost, ownLogo+"/uploads", body{"content_type": pngType, "size": 1})

	testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
}

// The keys are random and hold the Company id only, so nothing of the file or the person is in them (S19).
func TestTheKeysHoldTheCompanyAndNothingElse(t *testing.T) {
	fake := filestore.NewFake()
	app := testkit.NewApp(t, testkit.WithFileStorage(fake))
	mine := app.NewCompany(t)
	sari := companyAdmin(t, app, mine)

	shown := sari.setLogo(t, fake, ownLogo, pngType, pngOf(t, drawing(1)))

	folder, name, found := strings.Cut(logoKey(shown), "/")
	require.True(t, found)
	require.Equal(t, mine.String(), folder)
	_, err := uuid.Parse(name)
	require.NoError(t, err)
}
