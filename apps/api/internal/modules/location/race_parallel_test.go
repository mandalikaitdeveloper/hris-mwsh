package location_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	companies "hris/api/internal/modules/company"
	"hris/api/internal/modules/location"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/geozone"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// raceSetup is one Company and one person who writes and deletes its Locations. The service runs as hris_app, so the
// policies are active.
type raceSetup struct {
	kit       *testkit.DB
	svc       *location.Service
	caller    actor.Actor
	companyID uuid.UUID
}

func newRaceSetup(t *testing.T) raceSetup {
	t.Helper()
	kit := testkit.NewDB(t)
	zones, err := geozone.NewFinder()
	require.NoError(t, err)
	companyID := kit.NewCompany(t)
	return raceSetup{
		kit: kit,
		svc: location.New(location.Deps{
			Pool: kit.App, Companies: companies.New(companies.Deps{Pool: kit.App}), Zones: zones,
		}),
		caller:    companyActor(t, kit, companyID, permission.LocationWrite, permission.LocationDelete),
		companyID: companyID,
	}
}

func raceInput(code, name string) location.LocationInput {
	return location.LocationInput{Code: code, Name: name, Kind: "store", Address: "Jalan Contoh 1", DistrictCode: "31.71.01"}
}

func (s raceSetup) add(t *testing.T) location.LocationDTO {
	t.Helper()
	added, err := s.svc.Add(t.Context(), s.caller, s.companyID, raceInput("JKT-01", "Toko Contoh"))
	require.NoError(t, err)
	return added
}

// hold runs statement in an open transaction of the owner. The returned function commits it and so releases the lock.
func (s raceSetup) hold(t *testing.T, statement string, args ...any) (release func()) {
	t.Helper()
	tx, err := s.kit.Owner.BeginTx(t.Context(), pgx.TxOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }) // an error after the commit
	_, err = tx.Exec(t.Context(), statement, args...)
	require.NoError(t, err)
	return func() {
		t.Helper()
		require.NoError(t, tx.Commit(t.Context()))
	}
}

func (s raceSetup) holdRow(t *testing.T, id uuid.UUID) (release func()) {
	t.Helper()
	return s.hold(t, `SELECT id FROM locations WHERE id = $1 FOR UPDATE`, id)
}

// tenWaiting starts ten calls and holds them until all of them wait, so they overlap for certain (T07).
func (s raceSetup) tenWaiting(t *testing.T, release func(), call func(i int) error) []error {
	t.Helper()
	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = call(i) })
	}
	s.kit.WaitForLockWaiters(t, len(errs))
	release()
	wg.Wait()
	return errs
}

// inOrder makes first and then second wait for the row, so first writes before second (T07).
func (s raceSetup) inOrder(t *testing.T, id uuid.UUID, first, second func() error) (firstErr, secondErr error) {
	t.Helper()
	release := s.holdRow(t, id)
	var wg sync.WaitGroup
	wg.Go(func() { firstErr = first() })
	s.kit.WaitForLockWaiters(t, 1)
	wg.Go(func() { secondErr = second() })
	s.kit.WaitForLockWaiters(t, 2)
	release()
	wg.Wait()
	return firstErr, secondErr
}

func requireOneWinner(t *testing.T, errs []error, refusal error) {
	t.Helper()
	won := 0
	for _, err := range errs {
		if err == nil {
			won++
			continue
		}
		require.ErrorIs(t, err, refusal)
	}
	require.Equal(t, 1, won)
}

func (s raceSetup) requireState(t *testing.T, id uuid.UUID, name, status string, version int32, actions ...string) {
	t.Helper()
	got, err := s.svc.Get(t.Context(), s.caller, s.companyID, id)
	require.NoError(t, err)
	require.Equal(t, name, got.Name)
	require.Equal(t, status, got.Status)
	require.Equal(t, version, got.Version)
	require.Equal(t, actions, s.kit.AuditActions(t, id))
}

func (s raceSetup) change(t *testing.T, id uuid.UUID, name string) func() error {
	t.Helper()
	return func() error {
		_, err := s.svc.Change(t.Context(), s.caller, s.companyID, id,
			location.LocationChange{LocationInput: raceInput("JKT-01", name), Version: 1})
		return err
	}
}

func (s raceSetup) deactivate(t *testing.T, id uuid.UUID) func() error {
	t.Helper()
	return func() error {
		_, err := s.svc.Deactivate(t.Context(), s.caller, s.companyID, id, 1)
		return err
	}
}

func (s raceSetup) remove(t *testing.T, id uuid.UUID) func() error {
	t.Helper()
	return func() error { return s.svc.Delete(t.Context(), s.caller, s.companyID, id, 1) }
}

// AB2, T07: two changes with one version. One wins, the other is stale.
func TestOfTwoChangesAtOneVersionOneWins(t *testing.T) {
	s := newRaceSetup(t)
	added := s.add(t)
	names := []string{"Toko Satu", "Toko Dua"}

	errs := [2]error{}
	errs[0], errs[1] = s.inOrder(t, added.ID, s.change(t, added.ID, names[0]), s.change(t, added.ID, names[1]))

	require.NoError(t, errs[0])
	require.ErrorIs(t, errs[1], location.ErrStaleVersion)
	s.requireState(t, added.ID, names[0], "active", 2, "location.added", "location.changed")
}

// AB2, T07: the change is first. The deactivation holds an old version, and the Location stays active.
func TestAChangeBeforeADeactivationMakesItStale(t *testing.T) {
	s := newRaceSetup(t)
	added := s.add(t)

	changeErr, deactivateErr := s.inOrder(t, added.ID, s.change(t, added.ID, "Toko Baru"), s.deactivate(t, added.ID))

	require.NoError(t, changeErr)
	require.ErrorIs(t, deactivateErr, location.ErrStaleVersion)
	s.requireState(t, added.ID, "Toko Baru", "active", 2, "location.added", "location.changed")
}

// AB2, T07: the deactivation is first. The change finds an inactive Location and writes nothing.
func TestADeactivationBeforeAChangeRefusesTheChange(t *testing.T) {
	s := newRaceSetup(t)
	added := s.add(t)

	deactivateErr, changeErr := s.inOrder(t, added.ID, s.deactivate(t, added.ID), s.change(t, added.ID, "Toko Baru"))

	require.NoError(t, deactivateErr)
	require.ErrorIs(t, changeErr, location.ErrInactive)
	s.requireState(t, added.ID, "Toko Contoh", "inactive", 2, "location.added", "location.deactivated")
}

// AB2, T07: the change is first. The delete holds an old version, and the Location stays.
func TestAChangeBeforeADeleteMakesItStale(t *testing.T) {
	s := newRaceSetup(t)
	added := s.add(t)

	changeErr, deleteErr := s.inOrder(t, added.ID, s.change(t, added.ID, "Toko Baru"), s.remove(t, added.ID))

	require.NoError(t, changeErr)
	require.ErrorIs(t, deleteErr, location.ErrStaleVersion)
	s.requireState(t, added.ID, "Toko Baru", "active", 2, "location.added", "location.changed")
}

// AB2, T07: the delete is first. The change finds no Location.
func TestADeleteBeforeAChangeLeavesNothingToChange(t *testing.T) {
	s := newRaceSetup(t)
	added := s.add(t)

	deleteErr, changeErr := s.inOrder(t, added.ID, s.remove(t, added.ID), s.change(t, added.ID, "Toko Baru"))

	require.NoError(t, deleteErr)
	require.ErrorIs(t, changeErr, location.ErrNotFound)
	require.Zero(t, s.kit.Count(t, `SELECT count(*) FROM locations`))
	require.Equal(t, []string{"location.added", "location.deleted"}, s.kit.AuditActions(t, added.ID))
}

// The held table stops each insert, but no count. So without the lock of the count, all ten would count 499.
func TestTenAddsAtTheLastFreePlaceAddOne(t *testing.T) {
	s := newRaceSetup(t)
	_, err := s.kit.Owner.Exec(t.Context(), `
		INSERT INTO locations (id, company_id, code, name, kind, address, district_code, time_zone)
		SELECT gen_random_uuid(), $1, 'K-' || n, 'Lokasi ' || n, 'other', 'Jalan', '31.71.01', 'Asia/Jakarta'
		FROM generate_series(1, 499) n`, s.companyID)
	require.NoError(t, err)

	errs := s.tenWaiting(t, s.hold(t, `LOCK TABLE locations IN SHARE MODE`), func(i int) error {
		_, err := s.svc.Add(t.Context(), s.caller, s.companyID,
			raceInput(fmt.Sprintf("N-%d", i), fmt.Sprintf("Baru %d", i)))
		return err
	})

	requireOneWinner(t, errs, location.ErrLimitReached)
	require.Equal(t, 500, s.kit.Count(t, `SELECT count(*) FROM locations`))
	require.Equal(t, 1, s.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location.added'`))
}

// BR2, BR3: the loser gets the error of the field, not a 500.
func TestTenAddsOfOneCodeOrNameAddOne(t *testing.T) {
	for name, test := range map[string]struct {
		input func(i int) location.LocationInput
		want  error
	}{
		"one code": {func(i int) location.LocationInput {
			return raceInput([]string{"jkt-01", "JKT-01"}[i%2], fmt.Sprintf("Toko %d", i))
		}, location.ErrCodeTaken},
		"one name": {func(i int) location.LocationInput {
			return raceInput(fmt.Sprintf("JKT-%d", i), []string{"toko contoh", "Toko Contoh"}[i%2])
		}, location.ErrNameTaken},
	} {
		t.Run(name, func(t *testing.T) {
			s := newRaceSetup(t)

			errs := s.tenWaiting(t, s.hold(t, `LOCK TABLE locations IN SHARE MODE`), func(i int) error {
				_, err := s.svc.Add(t.Context(), s.caller, s.companyID, test.input(i))
				return err
			})

			requireOneWinner(t, errs, test.want)
			require.Equal(t, 1, s.kit.Count(t, `SELECT count(*) FROM locations`))
			require.Equal(t, 1, s.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location.added'`))
		})
	}
}
