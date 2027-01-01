package auth_test

import (
	"context"
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// D12, S02: a sent field changes, a missing one stays, and a repeat without a difference writes nothing.
func TestTheNameAndTheEmailOfAPersonChange(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	for name, who := range map[string]caller{"Company mode": peopleHR(t, a, companyID), "Group mode": peopleGroup(t, a)} {
		t.Run(name, func(t *testing.T) {
			budi := namedHolder(t, a, "Budi", companyID, a.NewCompanyRole(t, companyID))
			address := "budi." + usernameOf(t, a, budi) + "@contoh.test"

			first := decoded[personProfile](t, who.change(t, a, budi, fields{"email": " " + address, "version": 1}), http.StatusOK)
			require.Equal(t, "Budi", first.Name)
			require.Equal(t, address, *first.Email)
			require.Equal(t, 2, first.Version)
			second := decoded[personProfile](t, who.change(t, a, budi, fields{"name": "Budi Santoso", "version": 2}), http.StatusOK)
			require.Equal(t, "Budi Santoso", second.Name)
			require.Equal(t, address, *second.Email)
			same := decoded[personProfile](t, who.change(t, a, budi, fields{"name": "Budi Santoso", "email": address, "version": 3}), http.StatusOK)
			require.Equal(t, second, same)
			testkit.RequireError(t, who.change(t, a, budi, fields{"name": "Lain", "version": 2}), http.StatusConflict, apierror.CodeStaleVersion)
			removed := decoded[personProfile](t, who.change(t, a, budi, fields{"email": "", "version": 3}), http.StatusOK)
			require.Nil(t, removed.Email)
			require.Equal(t, first.Username, removed.Username)

			require.Equal(t, []string{"auth.account_changed", "auth.account_changed", "auth.account_changed"}, a.AuditActions(t, budi))
			var company *uuid.UUID
			if who.companyID != uuid.Nil() {
				company = &companyID
			}
			require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{name}'
				AND company_id IS NOT DISTINCT FROM $2`, budi, company))
			require.Zero(t, a.Count(t, `SELECT count(*) FROM audit_logs l WHERE l::text ~* 'budi|contoh'`))
		})
	}
}

func TestTheNameOfAnEmployeeIsNotChangedHere(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	budi := a.NewAccount(t)
	run(t, a.DB, `UPDATE accounts SET display_name = 'Budi' WHERE id = $1`, budi)
	bindEmployee(t, a, budi, companyID)

	for name, who := range map[string]caller{"Company mode": peopleHR(t, a, companyID), "Group mode": peopleGroup(t, a)} {
		version := versionOf(t, a, budi)
		found := testkit.RequireError(t, who.change(t, a, budi, fields{"name": "Lain", "email": "lain@contoh.test", "version": version}),
			http.StatusConflict, apierror.CodeInvalidState)
		require.Equal(t, "name", found.Details[0].Path, name)
		require.Equal(t, version, versionOf(t, a, budi), name)
		address := usernameOf(t, a, who.session.AccountID) + "@contoh.test"
		decoded[personProfile](t, who.change(t, a, budi, fields{"name": "Budi", "email": address, "version": version}), http.StatusOK)
	}
}

type peopleChange struct {
	name string
	call func(t *testing.T, c caller, id uuid.UUID) testkit.Response
}

// companyChanges are the operations of the Company mode on one person at version 1, the ones of the access included.
func companyChanges(a *testkit.App, companyID, roleID uuid.UUID) []peopleChange {
	return []peopleChange{
		{"change", func(t *testing.T, c caller, id uuid.UUID) testkit.Response {
			return c.change(t, a, id, fields{"email": "baru@contoh.test", "version": 1})
		}},
		{"give", func(t *testing.T, c caller, id uuid.UUID) testkit.Response {
			return c.give(t, a, id, companyID, fields{"role_id": roleID, "version": 1})
		}},
		{"take", func(t *testing.T, c caller, id uuid.UUID) testkit.Response { return c.take(t, a, id, companyID, 1, "") }},
		{"issue", func(t *testing.T, c caller, id uuid.UUID) testkit.Response { return c.issue(t, a, id) }},
		{"void", func(t *testing.T, c caller, id uuid.UUID) testkit.Response { return c.void(t, a, id) }},
		{"end sessions", func(t *testing.T, c caller, id uuid.UUID) testkit.Response { return c.end(t, a, id) }},
	}
}

// S14, S09, AB1: the "Rights of a target" for each change in the Company mode.
func TestACompanyActorChangesOnlyAPersonWithinReach(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	role := a.NewCompanyRole(t, ptA)
	sari := peopleHR(t, a, ptA, permission.AccountAccess)

	for name, test := range map[string]struct {
		prepare func(t *testing.T, id uuid.UUID)
		status  int
		code    apierror.Code
	}{
		"a Jabatan elsewhere": {func(t *testing.T, id uuid.UUID) {
			hold(t, a, id, ptA, role)
			hold(t, a, id, ptB, a.NewCompanyRole(t, ptB))
		}, 403, apierror.CodePermissionDenied},
		"a Group role": {func(t *testing.T, id uuid.UUID) {
			hold(t, a, id, ptA, role)
			a.GiveGroupRole(t, id)
		}, 403, apierror.CodePermissionDenied},
		"a right that the actor lacks": {func(t *testing.T, id uuid.UUID) {
			a.GiveCompanyRole(t, id, ptA, permission.OrganizationGrant)
		}, 403, apierror.CodePermissionDenied},
		"the system role": {func(t *testing.T, id uuid.UUID) {
			hold(t, a, id, ptA, role)
			giveSystemRole(t, a, id)
		}, 403, apierror.CodePermissionDenied},
		"a person of another Company": {func(t *testing.T, id uuid.UUID) {
			hold(t, a, id, ptB, a.NewCompanyRole(t, ptB))
		}, 404, apierror.CodeNotFound},
		"nobody's person": {func(*testing.T, uuid.UUID) {}, 404, apierror.CodeNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			id := a.NewAccount(t)
			test.prepare(t, id)
			sessionsAndDevice(t, a, id)
			held, entries := heldIn(t, a, id, ptA), a.Count(t, `SELECT count(*) FROM audit_logs`)
			for _, change := range companyChanges(a, ptA, role) {
				t.Run(change.name, func(t *testing.T) {
					testkit.RequireError(t, change.call(t, sari, id), test.status, test.code)
				})
			}
			require.Equal(t, held, heldIn(t, a, id, ptA))
			require.Equal(t, 1, versionOf(t, a, id))
			require.Equal(t, 2, liveSessions(t, a, id))
			require.Equal(t, entries, a.Count(t, `SELECT count(*) FROM audit_logs`))
		})
	}
	t.Run("the own Account", func(t *testing.T) {
		for _, change := range companyChanges(a, ptA, role) {
			testkit.RequireError(t, change.call(t, sari, sari.session.AccountID), http.StatusForbidden, apierror.CodePermissionDenied)
		}
	})
}

// Abuse: HR of PT A sends a reset link for an Employee of PT B who holds a Jabatan in PT A, and takes over the employee
// app of PT B. The text says nothing about PT B.
func TestHRCannotTakeOverAnEmployeeOfAnotherCompany(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA := a.NewCompany(t)
	victim := newPerson(t, a) // an Employee of PT B
	run(t, a.DB, `UPDATE companies SET name = 'PT Rahasia' WHERE id = $1`, victim.companyID)
	role := a.NewCompanyRole(t, ptA)
	hold(t, a, victim.accountID, ptA, role)
	sari := peopleHR(t, a, ptA, permission.AccountAccess)
	sessionsAndDevice(t, a, victim.accountID)

	for _, change := range companyChanges(a, ptA, role) {
		res := change.call(t, sari, victim.accountID)
		found := testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
		require.Equal(t, "Anda tidak memiliki izin untuk tindakan ini.", found.Message)
	}
	require.Zero(t, openLinks(t, a, victim.accountID))
	require.Equal(t, 2, liveSessions(t, a, victim.accountID))
	requireSignedIn(t, signIn(t, a, victim.username, goodPassword))
	// Sari reads the person, and nothing there tells about the Employee.
	require.False(t, decoded[companyPerson](t, sari.read(t, a, victim.accountID), http.StatusOK).NameFromEmployee)
}

func TestAGroupActorChangesOnlyAPersonWithinTheGroupKeys(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID)
	higher, system, plain := a.NewAccount(t), a.NewAccount(t), a.NewGroupRole(t)
	a.GiveGroupRole(t, higher, permission.GroupRoleGrant)
	giveSystemRole(t, a, system)
	rina := peopleGroup(t, a, permission.OrganizationSetupGrant)

	for name, id := range map[string]uuid.UUID{"more Group keys": higher, "the system role": system, "the own Account": rina.session.AccountID} {
		for change, res := range map[string]testkit.Response{
			"change":          rina.change(t, a, id, fields{"email": "baru@contoh.test", "version": 1}),
			"give":            rina.give(t, a, id, companyID, fields{"role_id": role, "version": 1}),
			"take":            rina.take(t, a, id, companyID, 1, "other"),
			"give Group role": rina.send(t, a, http.MethodPut, rina.path(id, "/group-role"), fields{"group_role_id": plain, "version": 1, "reason": "other"}),
			"take Group role": rina.send(t, a, http.MethodDelete, rina.path(id, "/group-role")+removal(1, "other"), nil),
		} {
			testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
			require.Equal(t, 1, versionOf(t, a, id), "%s, %s", name, change)
		}
	}
	// AB5, BR30 of auth: also a holder of the system role gives and takes it to nobody here.
	other := caller{session: a.System(t)}
	res := other.send(t, a, http.MethodDelete, other.path(system, "/group-role")+removal(1, "other"), nil)
	testkit.RequireError(t, res, http.StatusConflict, apierror.CodeSystemRole)
	require.Equal(t, 2, a.Count(t, `SELECT count(*) FROM account_group_roles h JOIN group_roles r ON r.id = h.role_id AND r.is_system`))
}

// AC10, BR10: another Jabatan in PT A replaces the first one, and one in PT B stands beside it.
func TestAC10AJabatanIsReplacedInItsCompanyAndAddedBesideAnother(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	first, second := namedRole(t, a, ptA, "Gudang", "Staff"), namedRole(t, a, ptA, "HR", "Manager", permission.AccountRead)
	third := namedRole(t, a, ptB, "HR", "Lead")
	budi := namedHolder(t, a, "Budi", ptA, first)
	rina := peopleGroup(t, a, permission.OrganizationSetupGrant)

	testkit.RequireError(t, rina.give(t, a, budi, ptA, fields{"role_id": second, "version": 1}), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	given := decoded[changedRole](t, rina.give(t, a, budi, ptA, fields{"role_id": second, "version": 1, "reason": "duty_added"}), http.StatusOK)
	require.Equal(t, changedRole{ID: second, Name: "HR · Manager", Version: 2}, given)
	require.Equal(t, 3, decoded[changedRole](t, rina.give(t, a, budi, ptB, fields{"role_id": third, "version": 2}), http.StatusOK).Version)
	same := decoded[changedRole](t, rina.give(t, a, budi, ptB, fields{"role_id": third, "version": 3}), http.StatusOK)
	require.Equal(t, 3, same.Version, "the same Jabatan changes nothing")
	require.Equal(t, []uuid.UUID{second}, heldIn(t, a, budi, ptA))
	require.Equal(t, []uuid.UUID{third}, heldIn(t, a, budi, ptB))

	testkit.RequireError(t, rina.take(t, a, budi, ptA, 3, ""), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	testkit.RequireError(t, rina.take(t, a, budi, ptA, 3, "karena"), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	testkit.RequireError(t, rina.take(t, a, budi, ptA, 2, "duty_removed"), http.StatusConflict, apierror.CodeStaleVersion)
	requireDone(t, rina.take(t, a, budi, ptA, 3, "duty_removed"))
	require.Equal(t, 4, versionOf(t, a, budi))
	testkit.RequireError(t, rina.take(t, a, budi, ptA, 4, "duty_removed"), http.StatusNotFound, apierror.CodeNotFound)
	require.Empty(t, heldIn(t, a, budi, ptA))
	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.role_taken' AND entity_id = $1
		AND company_id = $2 AND details->>'reason' = 'duty_removed'`, second, ptA))

	closeCompany(t, a, ptB)
	for _, companyID := range []uuid.UUID{ptB, uuid.NewV7(), uuid.Nil()} {
		testkit.RequireError(t, rina.give(t, a, budi, companyID, fields{"role_id": third, "version": 4}), http.StatusNotFound, apierror.CodeNotFound)
		testkit.RequireError(t, rina.take(t, a, budi, companyID, 4, "other"), http.StatusNotFound, apierror.CodeNotFound)
	}
}

func TestACompanyAdminGivesAndTakesAJabatan(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	staff, strong := namedRole(t, a, companyID, "Gudang", "Staff", permission.AccountRead), a.NewCompanyRole(t, companyID, permission.OrganizationGrant)
	foreignCompany := a.NewCompany(t)
	foreign := a.NewCompanyRole(t, foreignCompany)
	budi := a.NewAccount(t)
	bindEmployee(t, a, budi, companyID) // an Employee without a Jabatan
	sari := peopleHR(t, a, companyID)

	testkit.RequireError(t, sari.give(t, a, budi, companyID, fields{"role_id": strong, "version": 1}), http.StatusForbidden, apierror.CodePermissionDenied)
	for _, unknown := range []uuid.UUID{foreign, uuid.NewV7(), uuid.Nil()} {
		testkit.RequireError(t, sari.give(t, a, budi, companyID, fields{"role_id": unknown, "version": 1}), http.StatusNotFound, apierror.CodeNotFound)
	}
	require.Equal(t, 2, decoded[changedRole](t, sari.give(t, a, budi, companyID, fields{"role_id": staff, "version": 1}), http.StatusOK).Version)
	testkit.RequireError(t, sari.give(t, a, budi, companyID, fields{"role_id": uuid.Nil(), "version": 2}), http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, []uuid.UUID{staff}, heldIn(t, a, budi, companyID), "the nil id takes nothing away")
	requireDone(t, sari.take(t, a, budi, companyID, 2, ""))
	require.Empty(t, heldIn(t, a, budi, companyID))
	testkit.RequireError(t, sari.take(t, a, budi, companyID, 3, ""), http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, 2, a.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND company_id = $2`, staff, companyID))
}

// BR10, BR11, BR19 through HTTP.
func TestAGroupRoleIsGivenReplacedAndTakenFromAPerson(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	first, second := a.NewGroupRole(t, permission.AccountSetupRead), a.NewGroupRole(t)
	run(t, a.DB, `UPDATE group_roles SET name = 'HR Pusat' WHERE id = $1`, first)
	higher := a.NewGroupRole(t, permission.GroupRoleGrant)
	budi, rina := a.NewAccount(t), peopleGroup(t, a)
	give := func(role uuid.UUID, version int, reason string) testkit.Response {
		body := fields{"group_role_id": role, "version": version}
		if reason != "" {
			body["reason"] = reason
		}
		return rina.send(t, a, http.MethodPut, rina.path(budi, "/group-role"), body)
	}
	take := func(version int, reason string) testkit.Response {
		return rina.send(t, a, http.MethodDelete, rina.path(budi, "/group-role")+removal(version, reason), nil)
	}

	testkit.RequireError(t, take(1, "other"), http.StatusNotFound, apierror.CodeNotFound)
	testkit.RequireError(t, give(first, 1, ""), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	testkit.RequireError(t, give(higher, 1, "other"), http.StatusForbidden, apierror.CodePermissionDenied)
	testkit.RequireError(t, give(uuid.Nil(), 1, "other"), http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, changedRole{ID: first, Name: "HR Pusat", Version: 2}, decoded[changedRole](t, give(first, 1, "first_setup"), http.StatusOK))
	testkit.RequireError(t, give(uuid.Nil(), 2, "other"), http.StatusNotFound, apierror.CodeNotFound)
	testkit.RequireError(t, give(second, 1, "other"), http.StatusConflict, apierror.CodeStaleVersion)
	require.Equal(t, 3, decoded[changedRole](t, give(second, 2, "other"), http.StatusOK).Version)
	requireDone(t, take(3, ""))
	require.Zero(t, a.Count(t, `SELECT count(*) FROM account_group_roles WHERE account_id = $1`, budi))
	require.Equal(t, 4, versionOf(t, a, budi))
}

func TestAClosedAccountOnlyLosesAccess(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role, groupRole := a.NewCompanyRole(t, companyID), a.NewGroupRole(t)
	budi := namedHolder(t, a, "Budi", companyID, role)
	holdGroup(t, a, budi, groupRole)
	closeAccount(t, a, budi)
	rina := peopleGroup(t, a)

	require.Equal(t, "closed", decoded[groupPerson](t, rina.read(t, a, budi), http.StatusOK).AccessState)
	for _, res := range []testkit.Response{
		rina.change(t, a, budi, fields{"name": "Lain", "version": 1}),
		rina.give(t, a, budi, companyID, fields{"role_id": a.NewCompanyRole(t, companyID), "version": 1}),
		rina.send(t, a, http.MethodPut, rina.path(budi, "/group-role"), fields{"group_role_id": a.NewGroupRole(t), "version": 1}),
	} {
		testkit.RequireError(t, res, http.StatusConflict, apierror.CodeInvalidState)
	}
	requireDone(t, rina.take(t, a, budi, companyID, 1, ""))
	requireDone(t, rina.send(t, a, http.MethodDelete, rina.path(budi, "/group-role")+removal(2, ""), nil))
}

// T07, D12: ten calls with one version, one winner, for each change.
func TestTenParallelChangesAtOneVersionHaveOneWinner(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	sari := peopleHR(t, a, companyID)
	roles := make([]uuid.UUID, 10)
	for i := range roles {
		roles[i] = a.NewCompanyRole(t, companyID)
	}
	rina, groupRoles := peopleGroup(t, a), make([]uuid.UUID, 10)
	for i := range groupRoles {
		groupRoles[i] = a.NewGroupRole(t)
	}
	for name, call := range map[string]func(id uuid.UUID, i int) testkit.Response{
		"take": func(id uuid.UUID, _ int) testkit.Response { return sari.take(t, a, id, companyID, 1, "") },
		"give Group role": func(id uuid.UUID, i int) testkit.Response {
			return rina.send(t, a, http.MethodPut, rina.path(id, "/group-role"), fields{"group_role_id": groupRoles[i], "version": 1})
		},
		"change": func(id uuid.UUID, i int) testkit.Response {
			return sari.change(t, a, id, fields{"name": "Budi " + string(rune('a'+i)), "version": 1})
		},
		"give": func(id uuid.UUID, i int) testkit.Response {
			return sari.give(t, a, id, companyID, fields{"role_id": roles[i], "version": 1})
		},
	} {
		t.Run(name, func(t *testing.T) {
			budi := namedHolder(t, a, "Budi", companyID, a.NewCompanyRole(t, companyID))
			if name == "take" {
				bindEmployee(t, a, budi, companyID) // without it, the others get 404: the person left the Company
			}

			statuses := statusesOf(10, func(i int) int { return call(budi, i).Status })

			won, held := http.StatusOK, 1
			if name == "take" {
				won, held = http.StatusNoContent, 0
			}
			require.Equal(t, map[int]int{won: 1, http.StatusConflict: 9}, statuses)
			require.Equal(t, 2, versionOf(t, a, budi))
			require.Len(t, heldIn(t, a, budi, companyID), held)
		})
	}
}

// L001, D14: the reach of the target is read after the lock. Another transaction holds the Account and gives it access
// in PT B, while each change of HR in PT A waits.
func TestAChangeThatWaitedReadsTheRightsOfThePersonAgain(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	role := a.NewCompanyRole(t, ptA)
	sari := peopleHR(t, a, ptA, permission.AccountAccess)
	for _, change := range companyChanges(a, ptA, role) {
		t.Run(change.name, func(t *testing.T) {
			budi := namedHolder(t, a, "Budi", ptA, a.NewCompanyRole(t, ptA))
			elsewhere := a.NewCompanyRole(t, ptB)
			holder, err := a.Owner.Begin(t.Context())
			require.NoError(t, err)
			defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
			_, err = holder.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, budi)
			require.NoError(t, err)
			answer := make(chan testkit.Response, 1)
			go func() { answer <- change.call(t, sari, budi) }()
			a.WaitForLockWaiters(t, 1)
			_, err = holder.Exec(t.Context(), `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, ptB, budi, elsewhere)
			require.NoError(t, err)
			require.NoError(t, holder.Commit(t.Context()))

			testkit.RequireError(t, <-answer, http.StatusForbidden, apierror.CodePermissionDenied)
			require.Equal(t, 1, versionOf(t, a, budi))
		})
	}
}

// N4: a give takes the row of the system role before the Account, as the close of an Account does.
func TestAGiveWaitsForTheSystemRoleBeforeTheAccount(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role, budi, sari := a.NewCompanyRole(t, companyID), a.NewAccount(t), peopleHR(t, a, companyID)
	bindEmployee(t, a, budi, companyID)
	rina, groupRole := peopleGroup(t, a), a.NewGroupRole(t)
	for name, call := range map[string]func() testkit.Response{
		"Jabatan": func() testkit.Response {
			return sari.give(t, a, budi, companyID, fields{"role_id": role, "version": 1})
		},
		"Group role": func() testkit.Response {
			return rina.send(t, a, http.MethodPut, rina.path(budi, "/group-role"), fields{"group_role_id": groupRole, "version": versionOf(t, a, budi)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			holder, err := a.Owner.Begin(t.Context())
			require.NoError(t, err)
			defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
			_, err = holder.Exec(t.Context(), `SELECT 1 FROM group_roles WHERE is_system FOR UPDATE`)
			require.NoError(t, err)
			answer := make(chan testkit.Response, 1)
			go func() { answer <- call() }()
			a.WaitForLockWaiters(t, 1)
			// NOWAIT fails when the waiting call already holds the Account.
			_, err = holder.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE NOWAIT`, budi)
			require.NoError(t, err)
			require.NoError(t, holder.Rollback(t.Context()))
			require.Contains(t, []int{http.StatusOK, http.StatusForbidden}, (<-answer).Status)
		})
	}
}
