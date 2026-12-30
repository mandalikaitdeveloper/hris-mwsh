package auth

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
)

const (
	actionDeviceTrusted = "auth.device_trusted"
	actionDeviceRemoved = "auth.device_removed"
)

// deviceTrust is what the person asked for at the code step. The label is shown and never decides anything.
type deviceTrust struct {
	asked bool
	label string
}

// check refuses a wanted trust without a name for the list of devices, before any attempt is spent.
func (d deviceTrust) check() error {
	if d.asked && d.label == "" {
		return apierror.ValidationFailed(apierror.Detail{
			Path: "device_label", Code: "required", Message: "Nama perangkat wajib diisi.",
		})
	}
	return nil
}

// trustDevice stores a new trust of the browser and returns its token, which is shown once (BR23).
func trustDevice(ctx context.Context, tx pgx.Tx, caller actor.Actor, label string) (string, error) {
	token, hash := newToken()
	id := uuid.NewV7()
	err := insertTrustedDevice(ctx, tx, store.InsertTrustedDeviceParams{
		ID: id, AccountID: caller.AccountID, TokenHash: hash, Label: label,
		LifetimeMinutes: int32(trustedDeviceLife / time.Minute),
	})
	if err != nil {
		return "", err
	}
	return token, audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionDeviceTrusted, EntityID: id})
}

// TrustedDevices lists the live devices of the own Account.
func (s *Service) TrustedDevices(ctx context.Context, caller actor.Actor) (TrustedDeviceList, error) {
	var result TrustedDeviceList
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		result.Items, err = listTrustedDevices(ctx, tx, caller.AccountID)
		return err
	})
	if err != nil {
		return TrustedDeviceList{}, err
	}
	return result, nil
}

// RemoveTrustedDevice ends the trust of one own device. Errors: errNoDevice, also for the device of another Account.
func (s *Service) RemoveTrustedDevice(ctx context.Context, caller actor.Actor, id uuid.UUID) error {
	caller = ofTheAccount(caller)
	return db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		// The Account row comes before its devices (N2).
		if _, err := lockAccount(ctx, tx, caller.AccountID); err != nil {
			return err
		}
		if err := deleteTrustedDevice(ctx, tx, caller.AccountID, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionDeviceRemoved, EntityID: id})
	})
}
