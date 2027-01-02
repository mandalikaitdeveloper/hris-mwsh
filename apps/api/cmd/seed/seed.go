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
		// An earlier version of the seed knew fewer people.
		missing, err := missingPeople(ctx, tx)
		if err != nil {
			return err
		}
		// A database from before the employment periods lost each Jabatan of its people in the migration (ADR 0031).
		old, err := lacksEmployment(ctx, tx)
		if err != nil {
			return err
		}
		switch {
		case !seeded:
			err = createCompanies(ctx, tx)
		case resetAccess:
			err = reset(ctx, tx, hashes)
		}
		if err != nil {
			return err
		}
		if err := addPeople(ctx, tx, missing, hashes); err != nil {
			return err
		}
		withoutJabatan := missing
		if old {
			withoutJabatan = seedPeople
			if err := addEmployment(ctx, tx); err != nil {
				return err
			}
		}
		if err := addStructure(ctx, tx, withoutJabatan); err != nil {
			return err
		}
		if err := addLocations(ctx, tx); err != nil {
			return err
		}
		return addKeys(ctx, tx)
	})
}

// passwordHashes gives each person with a password a hash with a salt of its own.
func passwordHashes(ctx context.Context) (map[uuid.UUID]string, error) {
	service := auth.New(auth.Deps{})
	hashes := make(map[uuid.UUID]string, len(seedPeople))
	for _, person := range seedPeople {
		if person.state == stateNotActivated {
			continue
		}
		hash, err := service.HashSeedPassword(ctx, firstPassword)
		if err != nil {
			return nil, err
		}
		hashes[person.accountID] = hash
	}
	return hashes, nil
}

func createCompanies(ctx context.Context, tx pgx.Tx) error {
	for _, company := range companies {
		if err := insertCompany(ctx, tx, company); err != nil {
			return err
		}
	}
	return record(ctx, tx, "company.seeded", []uuid.UUID{companySatu.id, companyDua.id, companyTiga.id})
}

// addPeople makes the Accounts with their Employees and their Group roles.
func addPeople(ctx context.Context, tx pgx.Tx, people []seedPerson, hashes map[uuid.UUID]string) error {
	if len(people) == 0 {
		return nil
	}
	var accounts, employees, roles []uuid.UUID
	for _, person := range people {
		if person.group != nil {
			made, err := insertGroupRole(ctx, tx, *person.group)
			if err != nil {
				return err
			}
			if made {
				roles = append(roles, person.group.id)
			}
		}
		if err := insertPerson(ctx, tx, person, hashes[person.accountID]); err != nil {
			return err
		}
		accounts = append(accounts, person.accountID)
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
		"employee.seeded": employees, "auth.seed_role_made": roles, "auth.seed_account": accounts,
	} {
		if err := record(ctx, tx, action, ids); err != nil {
			return err
		}
	}
	return nil
}

// addEmployment gives each Employee of an earlier seed the period that is missing.
func addEmployment(ctx context.Context, tx pgx.Tx) error {
	var employees []uuid.UUID
	for _, person := range seedPeople {
		if person.employee == nil {
			continue
		}
		added, err := insertPeriod(ctx, tx, *person.employee)
		if err != nil {
			return err
		}
		if added {
			employees = append(employees, person.employee.id)
		}
	}
	if err := setCompany(ctx, tx, uuid.Nil()); err != nil {
		return err
	}
	return record(ctx, tx, "employee.seeded", employees)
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
// filled has none after the migration of ADR 0025, so this runs apart from the people. A structure that exists stays as
// it is: then only the people who have none get their Jabatan.
func addStructure(ctx context.Context, tx pgx.Tx, withoutJabatan []seedPerson) error {
	built, err := hasStructure(ctx, tx)
	if err != nil {
		return err
	}
	people, roles := seedPeople, companyRoles
	var made []uuid.UUID
	if built {
		people, roles = withoutJabatan, rolesOf(withoutJabatan)
	} else if made, err = addPlaces(ctx, tx); err != nil {
		return err
	}
	for _, role := range roles {
		added, err := insertCompanyRole(ctx, tx, role)
		if err != nil {
			return err
		}
		if added {
			made = append(made, role.id)
		}
	}
	for _, person := range people {
		for _, role := range person.roles {
			if err := giveCompanyRole(ctx, tx, person, role); err != nil {
				return err
			}
		}
	}
	if err := setCompany(ctx, tx, uuid.Nil()); err != nil {
		return err
	}
	return record(ctx, tx, "organization.seeded", made)
}

// addPlaces makes the Positions and the Divisions, and returns their ids.
func addPlaces(ctx context.Context, tx pgx.Tx) ([]uuid.UUID, error) {
	var made []uuid.UUID
	for i, position := range positions {
		if err := insertPosition(ctx, tx, position, i+1); err != nil {
			return nil, err
		}
		made = append(made, position.id)
	}
	for _, division := range divisions {
		if err := insertDivision(ctx, tx, division); err != nil {
			return nil, err
		}
		made = append(made, division.id)
	}
	return made, nil
}

func rolesOf(people []seedPerson) []seedCompanyRole {
	var roles []seedCompanyRole
	for _, person := range people {
		roles = append(roles, person.roles...)
	}
	return roles
}

// addLocations makes the work locations. As with the structure, one Location is enough: then each one stays as
// somebody left it, also a deleted one. A database that an earlier seed filled has none.
func addLocations(ctx context.Context, tx pgx.Tx) error {
	built, err := hasLocations(ctx, tx)
	if err != nil || built {
		return err
	}
	var made []uuid.UUID
	for _, location := range seedLocations {
		if err := insertLocation(ctx, tx, location); err != nil {
			return err
		}
		made = append(made, location.id)
	}
	if err := setCompany(ctx, tx, uuid.Nil()); err != nil {
		return err
	}
	return record(ctx, tx, "location.seeded", made)
}

// addKeys gives the roles with all keys each key of their scope, also one that a later module added.
func addKeys(ctx context.Context, tx pgx.Tx) error {
	var changed []uuid.UUID
	for _, role := range groupRoles {
		if !role.allKeys {
			continue
		}
		added, err := insertGroupRoleKeys(ctx, tx, role, permission.All(permission.Group))
		if err != nil {
			return err
		}
		if added {
			changed = append(changed, role.id)
		}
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
