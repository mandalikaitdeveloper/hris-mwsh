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
		if err := addStructure(ctx, tx); err != nil {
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
	if err := insertGroupRole(ctx, tx, groupRole); err != nil {
		return err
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
		"auth.seed_role_made": {groupRole.id},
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

// addStructure makes the Positions, the Divisions, and each Jabatan with its holders. A database that an earlier seed
// filled has none after the migration of ADR 0025, so this runs apart from create. It never touches a structure that
// exists.
func addStructure(ctx context.Context, tx pgx.Tx) error {
	built, err := hasStructure(ctx, tx)
	if err != nil || built {
		return err
	}
	var made []uuid.UUID
	for i, position := range positions {
		if err := insertPosition(ctx, tx, position, i+1); err != nil {
			return err
		}
		made = append(made, position.id)
	}
	for _, division := range divisions {
		if err := insertDivision(ctx, tx, division); err != nil {
			return err
		}
		made = append(made, division.id)
	}
	for _, role := range companyRoles {
		if err := insertCompanyRole(ctx, tx, role); err != nil {
			return err
		}
		made = append(made, role.id)
	}
	for _, person := range seedPeople {
		for _, role := range person.roles {
			if err := giveCompanyRole(ctx, tx, person.accountID, role); err != nil {
				return err
			}
		}
	}
	if err := setCompany(ctx, tx, uuid.Nil()); err != nil {
		return err
	}
	return record(ctx, tx, "organization.seeded", made)
}

// addKeys gives the roles each key of their scope, also one that a later module added.
func addKeys(ctx context.Context, tx pgx.Tx) error {
	var changed []uuid.UUID
	added, err := insertGroupRoleKeys(ctx, tx, groupRole, permission.All(permission.Group))
	if err != nil {
		return err
	}
	if added {
		changed = append(changed, groupRole.id)
	}
	for _, role := range companyRoles {
		if !role.allKeys {
			continue
		}
		added, err := insertCompanyRoleKeys(ctx, tx, role, permission.All(permission.Company))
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
