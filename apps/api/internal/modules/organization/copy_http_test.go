package organization_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const copyPath = "/hr/group/organization/copy"

// copyCase is AC14: PT A has Direksi, HR below it, and Gudang. PT B has a Direksi of its own.
type copyCase struct {
	app                *testkit.App
	ptA, ptB           uuid.UUID
	manager, direktur  uuid.UUID
	ownDivision, ownAt uuid.UUID // Direksi of PT B, and its Jabatan "Direktur" with other rights
}

func newCopyCase(t *testing.T) copyCase {
	t.Helper()
	app := testkit.NewApp(t)
	c := copyCase{app: app, ptA: app.NewCompany(t), ptB: app.NewCompany(t)}
	c.direktur, c.manager = newPosition(t, app.DB, "Direktur"), newPosition(t, app.DB, "Manager")
	a, b := c.setup(t, c.ptA), c.setup(t, c.ptB)
	direksi := a.addDivision(t, "Direksi", nil)
	hr := a.addDivision(t, "HR", &direksi.ID)
	a.addDivision(t, "Gudang", nil)
	c.withKeys(t, c.ptA, a.addRole(t, direksi.ID, c.direktur).ID, permission.CompanyRead)
	c.withKeys(t, c.ptA, a.addRole(t, hr.ID, c.manager).ID, permission.AccountRead, permission.AccountWrite, unknownKey)
	c.ownDivision = b.addDivision(t, "DIREKSI", nil).ID
	c.ownAt = b.addRole(t, c.ownDivision, c.direktur).ID
	c.withKeys(t, c.ptB, c.ownAt, permission.OrganizationRead)
	return c
}

func (c copyCase) setup(t *testing.T, companyID uuid.UUID) desk {
	t.Helper()
	return groupMode.desk(t, c.app, companyID, groupMode.read, groupMode.write)
}

func (c copyCase) withKeys(t *testing.T, companyID, roleID uuid.UUID, keys ...permission.Key) {
	t.Helper()
	for _, key := range keys {
		_, err := c.app.Owner.Exec(t.Context(),
			`INSERT INTO company_role_keys (company_id, role_id, key) VALUES ($1, $2, $3)`, companyID, roleID, string(key))
		require.NoError(t, err)
	}
}

func (c copyCase) rina(t *testing.T, keys ...permission.Key) caller {
	t.Helper()
	return caller{app: c.app, token: c.app.Group(t, keys...).Token}
}

func (c copyCase) preview(t *testing.T, who caller) organization.CopyPreviewDTO {
	t.Helper()
	res := who.do(t, http.MethodPost, copyPath+"/preview", body{"source_company_id": c.ptA, "target_company_id": c.ptB})
	return answer[organization.CopyPreviewDTO](t, res, http.StatusOK)
}

func (c copyCase) copyBody(fingerprint string) body {
	return body{"source_company_id": c.ptA, "target_company_id": c.ptB, "fingerprint": fingerprint, "include_keys": false}
}

func (c copyCase) count(t *testing.T, table string) int {
	t.Helper()
	return c.app.Count(t, `SELECT count(*) FROM `+table+` WHERE company_id = $1`, c.ptB)
}

// AC14
func TestACopyAddsWhatIsMissingAndNeverChangesWhatExists(t *testing.T) {
	c := newCopyCase(t)
	rina := c.rina(t, groupMode.write)
	preview := c.preview(t, rina)
	direksi, hr := "Direksi", "HR"
	require.Equal(t, organization.CopyPreviewDTO{
		NewDivisions: []organization.CopyDivisionDTO{{Name: "Gudang"}, {Name: hr, ParentName: &direksi}},
		NewRoles: []organization.CopyRoleDTO{{DivisionName: hr, PositionName: "Manager",
			Rights: []organization.CopyRightsDTO{{Module: "Pengguna", Labels: []string{"Lihat", "Kelola"}}}}},
		Skipped: organization.CopySkippedDTO{
			Divisions: []organization.CopyDivisionDTO{{Name: direksi}},
			Roles: []organization.CopyRoleDTO{{DivisionName: direksi, PositionName: "Direktur",
				Rights: []organization.CopyRightsDTO{{Module: "Profil Perusahaan", Labels: []string{"Lihat"}}}}},
		},
		Fingerprint: preview.Fingerprint,
	}, preview)
	require.Equal(t, 1, c.count(t, "divisions"), "a preview writes nothing")

	res := rina.do(t, http.MethodPost, copyPath, c.copyBody(preview.Fingerprint))
	require.Equal(t, organization.CopyResultDTO{DivisionsAdded: 2, RolesAdded: 1, DivisionsSkipped: 1, RolesSkipped: 1},
		answer[organization.CopyResultDTO](t, res, http.StatusOK))

	require.Equal(t, 3, c.count(t, "divisions"))
	require.Equal(t, 1, c.app.Count(t, `SELECT count(*) FROM divisions WHERE id = $1 AND name = 'DIREKSI' AND version = 1`, c.ownDivision))
	require.Equal(t, 1, c.app.Count(t, `SELECT count(*) FROM divisions WHERE company_id = $1 AND name = 'HR' AND parent_id = $2`, c.ptB, c.ownDivision))
	require.Equal(t, []string{"organization:read"}, storedKeys(t, c.app.DB, c.ownAt))
	require.Equal(t, 1, c.count(t, "company_role_keys"), "the rights go along only on request")
	require.Equal(t, 1, c.app.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.structure_copied'
		AND entity_id = $1 AND company_id = $1 AND details = jsonb_build_object('source_company_id', $2::text,
			'divisions', 2, 'roles', 1, 'roles_with_keys', 0)`, c.ptB, c.ptA.String()))

	// Again: everything exists, so nothing is written.
	again := answer[organization.CopyResultDTO](t, rina.do(t, http.MethodPost, copyPath, c.copyBody(preview.Fingerprint)), http.StatusOK)
	require.Equal(t, organization.CopyResultDTO{DivisionsSkipped: 3, RolesSkipped: 2}, again)
	require.Equal(t, 1, c.app.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.structure_copied'`))
}

// BR14, BR18, S14
func TestTheRightsGoAlongOnlyWithTheRightToGiveAndAReason(t *testing.T) {
	c := newCopyCase(t)
	writer, giver := c.rina(t, groupMode.write), c.rina(t, groupMode.write, groupMode.grant)
	in := c.copyBody(c.preview(t, writer).Fingerprint)
	in["include_keys"] = true

	refused := testkit.RequireError(t, giver.do(t, http.MethodPost, copyPath, in), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Equal(t, "reason", refused.Details[0].Path)
	in["reason"] = "first_setup"
	testkit.RequireError(t, writer.do(t, http.MethodPost, copyPath, in), http.StatusForbidden, apierror.CodePermissionDenied)
	require.Equal(t, 1, c.count(t, "divisions"), "all or nothing")

	require.Equal(t, http.StatusOK, giver.do(t, http.MethodPost, copyPath, in).Status)
	require.Equal(t, 1, c.app.Count(t, `
		SELECT count(*) FROM company_roles r WHERE r.company_id = $1 AND r.position_id = $2
		AND ARRAY(SELECT key FROM company_role_keys k WHERE k.role_id = r.id ORDER BY key) = '{account:read,account:write}'`, c.ptB, c.manager),
		"without the unknown key")
	require.Equal(t, []string{"organization:read"}, storedKeys(t, c.app.DB, c.ownAt), "an existing Jabatan keeps its rights")
	require.Equal(t, 1, c.app.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.structure_copied'
		AND details->>'reason' = 'first_setup' AND details->>'roles_with_keys' = '1'`))
}

// AB3: a copy is no way to a right for the own Jabatan.
func TestACopyNeverGivesTheOwnJabatanARight(t *testing.T) {
	c := newCopyCase(t)
	sari := c.app.HR(t, c.ptB, permission.All(permission.Company)...)
	in := c.copyBody(c.preview(t, c.rina(t, groupMode.write)).Fingerprint)
	in["include_keys"], in["reason"] = true, "other"
	testkit.RequireError(t, caller{app: c.app, token: sari.Token}.do(t, http.MethodPost, copyPath, in),
		http.StatusForbidden, apierror.CodePermissionDenied)

	// A Group admin who holds the Jabatan "Direktur" of PT B: it exists there, so the copy skips it.
	rina := c.app.Group(t, groupMode.write, groupMode.grant)
	_, err := c.app.Owner.Exec(t.Context(),
		`INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, c.ptB, rina.AccountID, c.ownAt)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, caller{app: c.app, token: rina.Token}.do(t, http.MethodPost, copyPath, in).Status)
	require.Equal(t, []string{"organization:read"}, storedKeys(t, c.app.DB, c.ownAt))
}

func TestAChangedSourceAsksForANewCheck(t *testing.T) {
	for name, change := range map[string]string{
		"a right":    `DELETE FROM company_role_keys WHERE company_id = $1 AND key = 'account:write'`,
		"a name":     `UPDATE divisions SET name = 'SDM' WHERE company_id = $1 AND name = 'HR'`,
		"a move":     `UPDATE divisions SET parent_id = NULL WHERE company_id = $1 AND name = 'HR'`,
		"a Jabatan":  `DELETE FROM company_role_keys WHERE company_id = $1 AND key = 'company:read'`,
		"a Division": `INSERT INTO divisions (id, company_id, name) VALUES (gen_random_uuid(), $1, 'Baru')`,
	} {
		t.Run(name, func(t *testing.T) {
			c := newCopyCase(t)
			rina := c.rina(t, groupMode.write)
			fingerprint := c.preview(t, rina).Fingerprint
			_, err := c.app.Owner.Exec(t.Context(), change, c.ptA)
			require.NoError(t, err)

			testkit.RequireError(t, rina.do(t, http.MethodPost, copyPath, c.copyBody(fingerprint)), http.StatusConflict, apierror.CodeStaleVersion)
			require.Equal(t, 1, c.count(t, "divisions"))
			require.NotEqual(t, fingerprint, c.preview(t, rina).Fingerprint)
		})
	}
}

func TestACopyNeedsTwoActiveCompanies(t *testing.T) {
	c := newCopyCase(t)
	rina := c.rina(t, groupMode.write)
	inactive := c.app.NewCompany(t)
	deactivate(t, c.app.DB, inactive)
	print64 := strings.Repeat("a", 64)
	call := func(path string, source, target uuid.UUID) testkit.Response {
		in := body{"source_company_id": source, "target_company_id": target}
		if path == copyPath {
			in["fingerprint"], in["include_keys"] = print64, false
		}
		return rina.do(t, http.MethodPost, path, in)
	}
	for _, path := range []string{copyPath, copyPath + "/preview"} {
		for _, other := range []uuid.UUID{inactive, uuid.NewV7(), uuid.Nil()} {
			testkit.RequireError(t, call(path, other, c.ptB), http.StatusNotFound, apierror.CodeNotFound)
			testkit.RequireError(t, call(path, c.ptA, other), http.StatusNotFound, apierror.CodeNotFound)
		}
		refused := testkit.RequireError(t, call(path, c.ptA, c.ptA), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Equal(t, "target_company_id", refused.Details[0].Path)
	}
}

func TestACopyAboveTheLimitWritesNothing(t *testing.T) {
	c := newCopyCase(t)
	rina := c.rina(t, groupMode.write)
	_, err := c.app.Owner.Exec(t.Context(), `
		INSERT INTO divisions (id, company_id, name) SELECT gen_random_uuid(), $1, 'Isi ' || n FROM generate_series(1, 498) n`, c.ptB)
	require.NoError(t, err)

	res := rina.do(t, http.MethodPost, copyPath, c.copyBody(c.preview(t, rina).Fingerprint))
	testkit.RequireError(t, res, http.StatusConflict, apierror.CodeLimitReached)
	require.Equal(t, 499, c.count(t, "divisions"))
}

// The held lock makes the overlap certain: both copies wait, and the second one then sees the rows of the first one.
func TestTwoCopiesAtOnceLeaveOneStructure(t *testing.T) {
	c := newCopyCase(t)
	kit := c.app.DB
	svc, who := newService(kit), groupActor(t, kit)
	preview, err := svc.PreviewCopy(t.Context(), who, organization.CopyCompanies{SourceCompanyID: c.ptA, TargetCompanyID: c.ptB})
	require.NoError(t, err)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer rollback(t, holder)
	_, err = holder.Exec(t.Context(),
		`SELECT pg_advisory_xact_lock(hashtextextended('organization.structure:' || $1::uuid::text, 0))`, c.ptB)
	require.NoError(t, err)

	results, errs := make([]organization.CopyResultDTO, 2), make([]error, 2)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			results[i], errs[i] = svc.CopyStructure(t.Context(), who, organization.CopyInput{
				CopyCompanies: organization.CopyCompanies{SourceCompanyID: c.ptA, TargetCompanyID: c.ptB}, Fingerprint: preview.Fingerprint,
			})
		})
	}
	kit.WaitForLockWaiters(t, 2)
	require.NoError(t, holder.Commit(t.Context()))
	wg.Wait()

	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	require.Equal(t, 2, results[0].DivisionsAdded+results[1].DivisionsAdded)
	require.Equal(t, 1, results[0].RolesAdded+results[1].RolesAdded)
	require.Equal(t, 3, c.count(t, "divisions"))
	require.Equal(t, 2, c.count(t, "company_roles"))
}

// L001: the actor loses the right to give while the copy waits for the structure.
func TestACopyThatWaitedChecksTheActorAgain(t *testing.T) {
	c := newCopyCase(t)
	kit := c.app.DB
	svc, who := newService(kit), groupActor(t, kit, permission.OrganizationSetupGrant)
	pair := organization.CopyCompanies{SourceCompanyID: c.ptA, TargetCompanyID: c.ptB}
	preview, err := svc.PreviewCopy(t.Context(), who, pair)
	require.NoError(t, err)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer rollback(t, holder)
	_, err = holder.Exec(t.Context(),
		`SELECT pg_advisory_xact_lock(hashtextextended('organization.structure:' || $1::uuid::text, 0))`, c.ptB)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() {
		_, err := svc.CopyStructure(t.Context(), who, organization.CopyInput{
			CopyCompanies: pair, Fingerprint: preview.Fingerprint, IncludeKeys: true, Reason: organization.ReasonOther,
		})
		done <- err
	}()
	kit.WaitForLockWaiters(t, 1)
	_, err = holder.Exec(t.Context(), `DELETE FROM account_group_roles WHERE account_id = $1`, who.AccountID)
	require.NoError(t, err)
	require.NoError(t, holder.Commit(t.Context()))

	requireDenied(t, <-done)
	require.Equal(t, 1, c.count(t, "divisions"))
}

// D09: the statements do not grow with the rows.
func TestACopyRunsTheSameStatementsForOneAndTwentyJabatan(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, who := newService(kit), groupActor(t, kit, permission.OrganizationSetupGrant)
	source := kit.NewCompany(t)
	kit.NewCompanyRole(t, source, permission.AccountRead)
	count := func(want int) int64 {
		pair := organization.CopyCompanies{SourceCompanyID: source, TargetCompanyID: kit.NewCompany(t)}
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			preview, err := svc.PreviewCopy(ctx, who, pair)
			require.NoError(t, err)
			result, err := svc.CopyStructure(ctx, who, organization.CopyInput{
				CopyCompanies: pair, Fingerprint: preview.Fingerprint, IncludeKeys: true, Reason: organization.ReasonOther,
			})
			require.NoError(t, err)
			require.Equal(t, want, result.RolesAdded)
		})
	}
	one := count(1)
	for range 19 {
		kit.NewCompanyRole(t, source, permission.AccountRead)
	}
	require.Positive(t, one)
	require.Equal(t, one, count(20))
}
