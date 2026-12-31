package main

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

// seed makes the invented people in one transaction, or gives the ones that exist their first access again.
func seed(ctx context.Context, owner *pgxpool.Pool, resetAccess bool) error {
	// Before the transaction: a hash takes long, and the lock of the system role would wait for it.
	hashes, err := passwordHashes(ctx)
	if err != nil {
		return err
	}
	return db.InTx(ctx, owner, func(ctx context.Context, tx pgx.Tx) error {
		// The lock of cmd/bootstrap comes first, so no Account appears between the check and the writes (D14).
		if err := lockSystemRole(ctx, tx); err != nil {
			return err
		}
		if err := refuseForeignData(ctx, tx); err != nil {
			return err
		}
		seeded, err := isSeeded(ctx, tx)
		if err != nil {
			return err
		}
		switch {
		case !seeded:
			err = create(ctx, tx, hashes)
		case resetAccess:
			err = reset(ctx, tx, hashes)
		}
		if err != nil {
			return err
		}
		return addKeys(ctx, tx)
	})
}

// passwordHashes gives each person a hash with a salt of its own.
func passwordHashes(ctx context.Context) (map[uuid.UUID]string, error) {
	service := auth.New(auth.Deps{})
	hashes := make(map[uuid.UUID]string, len(seedPeople))
	for _, person := range seedPeople {
		hash, err := service.HashSeedPassword(ctx, firstPassword)
		if err != nil {
			return nil, err
		}
		hashes[person.accountID] = hash
	}
	return hashes, nil
}

func create(ctx context.Context, tx pgx.Tx, hashes map[uuid.UUID]string) error {
	for _, company := range companies {
		if err := insertCompany(ctx, tx, company); err != nil {
			return err
		}
	}
	for _, role := range []struct {
		seedRole
		scope string
	}{{companyRole, "company"}, {groupRole, "group"}} {
		if err := insertRole(ctx, tx, role.seedRole, role.scope); err != nil {
			return err
		}
	}
	var employees []uuid.UUID
	for _, person := range seedPeople {
		if err := insertPerson(ctx, tx, person, hashes[person.accountID]); err != nil {
			return err
		}
		if person.employee != nil {
			employees = append(employees, person.employee.id)
		}
	}
	if err := markSystemRoleHeld(ctx, tx); err != nil {
		return err
	}
	// The audit entries belong to no Company, so the policy of the last one must not apply to them.
	if err := setCompany(ctx, tx, uuid.Nil()); err != nil {
		return err
	}
	for action, ids := range map[string][]uuid.UUID{
		"company.seeded":      {companySatu.id, companyDua.id, companyTiga.id},
		"employee.seeded":     employees,
		"auth.seed_role_made": {companyRole.id, groupRole.id},
		"auth.seed_account":   accountIDs(),
	} {
		if err := record(ctx, tx, action, ids); err != nil {
			return err
		}
	}
	return nil
}

// reset removes what a person can set up to sign in, of the seed people only.
func reset(ctx context.Context, tx pgx.Tx, hashes map[uuid.UUID]string) error {
	if err := deleteAccess(ctx, tx, accountIDs()); err != nil {
		return err
	}
	for id, hash := range hashes {
		if err := setPassword(ctx, tx, id, hash); err != nil {
			return err
		}
	}
	return record(ctx, tx, "auth.seed_access_reset", accountIDs())
}

// addKeys gives the two roles each key of their scope, also one that a later module added.
func addKeys(ctx context.Context, tx pgx.Tx) error {
	var changed []uuid.UUID
	for scope, role := range map[permission.Scope]seedRole{permission.Company: companyRole, permission.Group: groupRole} {
		added, err := insertRoleKeys(ctx, tx, role.id, permission.All(scope))
		if err != nil {
			return err
		}
		if added {
			changed = append(changed, role.id)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	if err := setCompany(ctx, tx, uuid.Nil()); err != nil {
		return err
	}
	return record(ctx, tx, "auth.seed_role_keys", changed)
}

func record(ctx context.Context, tx pgx.Tx, action string, ids []uuid.UUID) error {
	return audit.RecordMany(ctx, tx, audit.Entry{Actor: actor.System(uuid.Nil()), Action: action}, ids)
}

func accountIDs() []uuid.UUID {
	ids := make([]uuid.UUID, len(seedPeople))
	for i, person := range seedPeople {
		ids[i] = person.accountID
	}
	return ids
}
