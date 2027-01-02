package main

// The seed writes tables of several modules in one transaction, with fixed ids, which no service offers. Only the owner role may write them.

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/permission"
)

func apply(ctx context.Context, tx pgx.Tx, sql string, args ...any) error {
	if _, err := tx.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	return nil
}

func exists(ctx context.Context, tx pgx.Tx, sql string, args ...any) (bool, error) {
	var found bool
	if err := tx.QueryRow(ctx, sql, args...).Scan(&found); err != nil {
		return false, fmt.Errorf("seed: %w", err)
	}
	return found, nil
}

// setCompany shows the policies one Company. An owner that is no superuser needs it (ADR 0009).
func setCompany(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	value := ""
	if id != uuid.Nil() {
		value = id.String()
	}
	return apply(ctx, tx, `SELECT set_config('app.company_id', $1, true)`, value)
}

func lockSystemRole(ctx context.Context, tx pgx.Tx) error {
	return apply(ctx, tx, `SELECT id FROM group_roles WHERE is_system FOR NO KEY UPDATE`)
}

// refuseForeignData fails for an Account, a Company, or an Employee that the seed did not make. A foreign
// Employee of a foreign Company is found by its Company.
func refuseForeignData(ctx context.Context, tx pgx.Tx) error {
	companyIDs := []uuid.UUID{companySatu.id, companyDua.id, companyTiga.id}
	var employeeIDs []uuid.UUID
	for _, person := range seedPeople {
		if person.employee != nil {
			employeeIDs = append(employeeIDs, person.employee.id)
		}
	}
	found, err := exists(ctx, tx, `
		SELECT EXISTS (SELECT 1 FROM accounts WHERE id <> ALL($1))
			OR EXISTS (SELECT 1 FROM companies WHERE id <> ALL($2))`, accountIDs(), companyIDs)
	for i := 0; err == nil && !found && i < len(companyIDs); i++ {
		if err = setCompany(ctx, tx, companyIDs[i]); err == nil {
			found, err = exists(ctx, tx, `SELECT EXISTS (SELECT 1 FROM employees WHERE id <> ALL($1))`, employeeIDs)
		}
	}
	if err == nil && found {
		return errForeignData
	}
	return err
}

// isSeeded tells whether an earlier run filled the database. A run is one transaction, so one Account is enough.
func isSeeded(ctx context.Context, tx pgx.Tx) (bool, error) {
	return exists(ctx, tx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE id = ANY($1))`, accountIDs())
}

// missingPeople returns the people without an Account. Nobody deletes an Account, so an earlier seed did not know them.
func missingPeople(ctx context.Context, tx pgx.Tx) ([]seedPerson, error) {
	var missing []seedPerson
	for _, person := range seedPeople {
		found, err := exists(ctx, tx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE id = $1)`, person.accountID)
		if err != nil {
			return nil, err
		}
		if !found {
			missing = append(missing, person)
		}
	}
	return missing, nil
}

func insertCompany(ctx context.Context, tx pgx.Tx, c seedCompany) error {
	return apply(ctx, tx, `
		INSERT INTO companies (id, code, name, status) VALUES ($1, $2, $3, coalesce(nullif($4, ''), 'active'))`,
		c.id, c.code, c.name, c.inactive)

}

// hasStructure tells whether somebody already built the structure: a Position belongs to the Group, so one is enough.
func hasStructure(ctx context.Context, tx pgx.Tx) (bool, error) {
	return exists(ctx, tx, `SELECT EXISTS (SELECT 1 FROM positions)`)
}

func insertPosition(ctx context.Context, tx pgx.Tx, position seedPosition, rank int) error {
	return apply(ctx, tx, `INSERT INTO positions (id, name, rank) VALUES ($1, $2, $3)`, position.id, position.name, rank)
}

func insertDivision(ctx context.Context, tx pgx.Tx, d *seedDivision) error {
	if err := setCompany(ctx, tx, d.company.id); err != nil {
		return err
	}
	var parent *uuid.UUID
	if d.parent != nil {
		parent = &d.parent.id
	}
	return apply(ctx, tx, `INSERT INTO divisions (id, company_id, parent_id, name) VALUES ($1, $2, $3, $4)`,
		d.id, d.company.id, parent, d.name)
}

// hasLocations tells whether a seed Company has a Location. The policy shows one Company at a time.
func hasLocations(ctx context.Context, tx pgx.Tx) (bool, error) {
	for _, company := range companies {
		if err := setCompany(ctx, tx, company.id); err != nil {
			return false, err
		}
		found, err := exists(ctx, tx, `SELECT EXISTS (SELECT 1 FROM locations WHERE company_id = $1)`, company.id)
		if err != nil || found {
			return found, err
		}
	}
	return false, nil
}

// insertLocation takes the postal code from the village and the zone from its province (location BR7, BR18).
func insertLocation(ctx context.Context, tx pgx.Tx, l seedLocation) error {
	if err := setCompany(ctx, tx, l.company.id); err != nil {
		return err
	}
	var latitude, longitude *float64
	var radiusM *int
	if l.point != nil {
		latitude, longitude, radiusM = &l.point.latitude, &l.point.longitude, &l.point.radiusM
	}
	return apply(ctx, tx, `
		INSERT INTO locations (id, company_id, code, name, kind, address, district_code, village_code, postal_code, phone,
			latitude, longitude, radius_m, time_zone, status)
		SELECT $1, $2, $3, $4, $5, $6, v.district_code, v.code, v.postal_code, $9, $10, $11, $12, p.time_zone, $13
		FROM villages v
			JOIN districts d ON d.code = v.district_code
			JOIN regencies r ON r.code = d.regency_code
			JOIN provinces p ON p.code = r.province_code
		WHERE v.district_code = $7 AND v.code = $8`,
		l.id, l.company.id, l.code, l.name, l.kind, l.address, l.district, l.village, l.phone,
		latitude, longitude, radiusM, l.status)
}

// insertCompanyRole makes the Jabatan with its keys. It returns false when the Jabatan exists, or when somebody deleted its
// Division or its Position.
func insertCompanyRole(ctx context.Context, tx pgx.Tx, r seedCompanyRole) (bool, error) {
	companyID := r.division.company.id
	if err := setCompany(ctx, tx, companyID); err != nil {
		return false, err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO company_roles (id, company_id, division_id, position_id)
		SELECT $1, d.company_id, d.id, p.id FROM divisions d, positions p WHERE d.id = $2 AND p.id = $3
		ON CONFLICT DO NOTHING`, r.id, r.division.id, r.position.id)
	if err != nil {
		return false, fmt.Errorf("seed company role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	_, err = insertCompanyRoleKeys(ctx, tx, r, r.keys)
	return true, err
}

// The seed people work since this day. The instant is its start in Jakarta: each Location of the seed people lies there.
const (
	firstDay       = "2026-01-05"
	firstDayStarts = "2026-01-04T17:00:00Z"
)

// giveCompanyRole gives the dated Jabatan to an Employee of the Company, and the one for access to anybody else
// (ADR 0031). A Jabatan that somebody deleted is given to nobody.
func giveCompanyRole(ctx context.Context, tx pgx.Tx, person seedPerson, r seedCompanyRole) error {
	companyID := r.division.company.id
	if err := setCompany(ctx, tx, companyID); err != nil {
		return err
	}
	if person.employee != nil && person.employee.company.id == companyID {
		return apply(ctx, tx, `
			INSERT INTO employee_roles (id, company_id, employee_id, role_id, valid_from, starts_at)
			SELECT $2, company_id, $3, id, $4::text::date, $5::text::timestamptz FROM company_roles WHERE id = $1`,
			r.id, uuid.NewV7(), person.employee.id, firstDay, firstDayStarts)
	}
	return apply(ctx, tx, `
		INSERT INTO account_company_roles (company_id, account_id, role_id) SELECT company_id, $2, id FROM company_roles WHERE id = $1`,
		r.id, person.accountID)
}

// lacksEmployment tells whether a stored Employee of the seed has no period.
func lacksEmployment(ctx context.Context, tx pgx.Tx) (bool, error) {
	for _, company := range companies {
		if err := setCompany(ctx, tx, company.id); err != nil {
			return false, err
		}
		found, err := exists(ctx, tx, `
			SELECT EXISTS (SELECT 1 FROM employees e WHERE e.company_id = $1
				AND NOT EXISTS (SELECT 1 FROM employee_periods p WHERE p.company_id = e.company_id AND p.employee_id = e.id))`, company.id)
		if err != nil || found {
			return found, err
		}
	}
	return false, nil
}

// insertPeriod returns false for an Employee with a period. The policy shows the Company of the Employee.
func insertPeriod(ctx context.Context, tx pgx.Tx, e seedEmployee) (bool, error) {
	if err := setCompany(ctx, tx, e.company.id); err != nil {
		return false, err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO employee_periods (id, company_id, employee_id, start_date, starts_at)
		SELECT $1, e.company_id, e.id, $3::text::date, $4::text::timestamptz FROM employees e
		WHERE e.id = $2 AND NOT EXISTS (SELECT 1 FROM employee_periods p WHERE p.company_id = e.company_id AND p.employee_id = e.id)`,
		uuid.NewV7(), e.id, firstDay, firstDayStarts)
	if err != nil {
		return false, fmt.Errorf("seed period: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// insertCompanyRoleKeys adds the missing keys. A Jabatan that somebody deleted stays deleted.
func insertCompanyRoleKeys(ctx context.Context, tx pgx.Tx, r seedCompanyRole, keys []permission.Key) (bool, error) {
	if err := setCompany(ctx, tx, r.division.company.id); err != nil {
		return false, err
	}
	return insertKeys(ctx, tx, `
		INSERT INTO company_role_keys (company_id, role_id, key)
		SELECT company_id, id, unnest($2::text[]) FROM company_roles WHERE id = $1 ON CONFLICT DO NOTHING`, r.id, keys)
}

// insertGroupRole makes the Group role with its keys. It returns false when the role exists. A foreign role with the name
// is an error.
func insertGroupRole(ctx context.Context, tx pgx.Tx, role seedRole) (bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO group_roles (id, name) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`, role.id, role.name)
	if err != nil {
		return false, fmt.Errorf("seed group role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	_, err = insertGroupRoleKeys(ctx, tx, role, role.keys)
	return true, err
}

func insertGroupRoleKeys(ctx context.Context, tx pgx.Tx, role seedRole, keys []permission.Key) (bool, error) {
	return insertKeys(ctx, tx, `
		INSERT INTO group_role_keys (role_id, key)
		SELECT id, unnest($2::text[]) FROM group_roles WHERE id = $1 ON CONFLICT DO NOTHING`, role.id, keys)
}

func insertKeys(ctx context.Context, tx pgx.Tx, sql string, roleID uuid.UUID, keys []permission.Key) (bool, error) {
	names := make([]string, len(keys))
	for i, key := range keys {
		names[i] = string(key)
	}
	tag, err := tx.Exec(ctx, sql, roleID, names)
	if err != nil {
		return false, fmt.Errorf("seed role keys: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// insertPerson writes the Account, its Employee, and its Group role. The Jabatan comes with the structure. It sets no second factor, so each HR person
// sees the setup.
func insertPerson(ctx context.Context, tx pgx.Tx, p seedPerson, hash string) error {
	err := apply(ctx, tx, `
		INSERT INTO accounts (id, username, email, display_name, password_hash, status)
		VALUES ($1, $2, $3, $4, nullif($5, ''), CASE WHEN $6::boolean THEN 'closed' ELSE 'active' END)`,
		p.accountID, p.username(), p.email(), p.name, hash, p.state == stateClosed)
	if err == nil && p.employee != nil {
		err = insertEmployee(ctx, tx, p)
	}
	switch {
	case err != nil:
		return err
	case p.system:
		return apply(ctx, tx, `
			INSERT INTO account_group_roles (account_id, role_id) SELECT $1, id FROM group_roles WHERE is_system`, p.accountID)

	case p.group != nil:
		return apply(ctx, tx, `
			INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`, p.accountID, p.group.id)

	}
	return nil
}

func insertEmployee(ctx context.Context, tx pgx.Tx, p seedPerson) error {
	companyID := p.employee.company.id
	if err := setCompany(ctx, tx, companyID); err != nil {
		return err
	}
	err := apply(ctx, tx, `INSERT INTO employees (id, company_id, number, name) VALUES ($1, $2, $3, $4)`,
		p.employee.id, companyID, p.employee.number, p.name)

	if err != nil {
		return err
	}
	if _, err := insertPeriod(ctx, tx, *p.employee); err != nil {
		return err
	}
	return apply(ctx, tx, `
		INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
		p.accountID, companyID, p.employee.id)

}

// markSystemRoleHeld makes cmd/bootstrap refuse from now on (BR29). The trigger allows this change only once.
func markSystemRoleHeld(ctx context.Context, tx pgx.Tx) error {
	return apply(ctx, tx, `
		UPDATE group_roles SET first_held_at = now(), updated_at = now() WHERE is_system AND first_held_at IS NULL`)

}

// deleteAccess removes the sessions, the second factor, and every key of a sign-in of the Accounts.
func deleteAccess(ctx context.Context, tx pgx.Tx, accounts []uuid.UUID) error {
	for _, sql := range []string{
		// A handoff key names a session, so it goes first.
		`DELETE FROM handoff_keys WHERE session_id IN (SELECT id FROM sessions WHERE account_id = ANY($1))`,
		`DELETE FROM sessions WHERE account_id = ANY($1)`,
		`DELETE FROM sign_in_challenges WHERE account_id = ANY($1)`,
		`DELETE FROM second_factors WHERE account_id = ANY($1)`,
		`DELETE FROM recovery_codes WHERE account_id = ANY($1)`,
		`DELETE FROM trusted_devices WHERE account_id = ANY($1)`,
		`DELETE FROM access_links WHERE account_id = ANY($1)`,
	} {
		if err := apply(ctx, tx, sql, accounts); err != nil {
			return err
		}
	}
	return nil
}

func setPassword(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, hash string) error {
	return apply(ctx, tx, `UPDATE accounts SET password_hash = $2, updated_at = now() WHERE id = $1`, accountID, hash)
}
