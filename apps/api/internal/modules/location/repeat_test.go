package location_test

import (
	"testing"

	"hris/api/internal/modules/location"
)

// T07: ten people deactivate, then ten activate, one Location at one version. Each step changes it once.
func TestTenStatusStepsChangeTheLocationOnce(t *testing.T) {
	s := newRaceSetup(t)
	added := s.add(t)

	errs := s.tenWaiting(t, s.holdRow(t, added.ID), func(int) error {
		_, err := s.svc.Deactivate(t.Context(), s.caller, s.companyID, added.ID, 1)
		return err
	})

	requireOneWinner(t, errs, location.ErrInactive)
	s.requireState(t, added.ID, "Toko Contoh", "inactive", 2, "location.added", "location.deactivated")

	errs = s.tenWaiting(t, s.holdRow(t, added.ID), func(int) error {
		_, err := s.svc.Activate(t.Context(), s.caller, s.companyID, added.ID, 2)
		return err
	})

	requireOneWinner(t, errs, location.ErrActive)
	s.requireState(t, added.ID, "Toko Contoh", "active", 3, "location.added", "location.deactivated", "location.activated")
}
