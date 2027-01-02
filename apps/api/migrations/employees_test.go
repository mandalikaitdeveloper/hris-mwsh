package migrations_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// staff is one Employee with an open period from 2027-01-04.
type staff struct {
	company, employee, period uuid.UUID
}

func newStaff(t *testing.T, kit *testkit.DB, company uuid.UUID, number string) staff {
	t.Helper()
	s := staff{company: company, employee: newEmployee(t, kit, company, number), period: uuid.NewV7()}
	must(t, kit, `INSERT INTO employee_periods (id, company_id, employee_id, start_date, starts_at)
		VALUES ($1, $2, $3, '2027-01-04', '2027-01-03T17:00:00Z')`, s.period, s.company, s.employee)
	return s
}

// terms holds the columns of employee_terms that a test changes. A nil is NULL.
type terms struct {
	kind, from                    string
	to, end, probation, vendor    any
	registration, registered, ext any
}

func addTerms(t *testing.T, kit *testkit.DB, s staff, w terms) (uuid.UUID, error) {
	t.Helper()
	id := uuid.NewV7()
	return id, run(t, kit, `INSERT INTO employee_terms (id, company_id, employee_id, period_id, kind, valid_from, valid_to, end_date,
		probation_end_date, vendor_name, registration_number, registered_on, extends_id)
		VALUES ($1, $2, $3, $4, $5, $6::text::date, $7::text::date, $8::text::date, $9::text::date, $10, $11, $12::text::date, $13)`,
		id, s.company, s.employee, s.period, w.kind, w.from, w.to, w.end, w.probation, w.vendor, w.registration, w.registered, w.ext)
}

// BR2, AC2: the number is unique without a difference of capitals, in one Company.
func TestTheNumberOfAnEmployeeIsUniqueInItsCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	newEmployee(t, kit, ptA, "FLA-0007")
	newEmployee(t, kit, ptB, "fla-0007")

	requireViolation(t, run(t, kit, `INSERT INTO employees (id, company_id, number, name) VALUES ($1, $2, 'fla-0007', 'Contoh')`,
		uuid.NewV7(), ptA), "employees_company_id_number_uq")
}

// BR33, AC35: the record stays, and so does each row that others name.
func TestTheAppCannotDeleteAnEmployee(t *testing.T) {
	kit := testkit.NewDB(t)
	s := newStaff(t, kit, newCompany(t, kit, "PTA"), "0007")
	for _, table := range []string{"employees", "employee_periods", "employee_terms", "employee_transfers", "employee_number_formats", "banks"} {
		requireCode(t, inCompany(t, kit, s.company, `DELETE FROM `+pgx.Identifier{table}.Sanitize()), codeDenied)
	}
	for _, statement := range []string{
		`UPDATE employees SET company_id = company_id`,
		`UPDATE employee_periods SET employee_id = employee_id`,
		`UPDATE employee_roles SET employee_id = employee_id`,
		`UPDATE bank_account_changes SET sealed_number = sealed_number`,
		`UPDATE bank_account_changes SET proposed_by = proposed_by`,
		`UPDATE account_employees SET employee_id = employee_id`,
		`INSERT INTO banks (code, name) VALUES ('X', 'X')`,
	} {
		requireCode(t, inCompany(t, kit, s.company, statement), codeDenied)
	}
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM employees`))
}

func TestTheFormatOfTheNumbersHasLimits(t *testing.T) {
	kit := testkit.NewDB(t)
	add := func(prefix string, digits int) error {
		return run(t, kit, `INSERT INTO employee_number_formats (company_id, prefix, digits) VALUES ($1, $2, $3)`,
			newCompany(t, kit, uuid.New().String()[:8]), prefix, digits)
	}

	require.NoError(t, add("", 3))
	require.NoError(t, add(text(10), 6))
	requireViolation(t, add(text(11), 4), "employee_number_formats_prefix_ck")
	requireViolation(t, add("FLA-", 2), "employee_number_formats_digits_ck")
	requireViolation(t, add("FLA-", 7), "employee_number_formats_digits_ck")
	ptA := newCompany(t, kit, "PTA")
	const insert = `INSERT INTO employee_number_formats (company_id, prefix, digits) VALUES ($1, 'A', 4)`
	must(t, kit, insert, ptA)
	requireViolation(t, run(t, kit, insert, ptA), "employee_number_formats_pk")
}

// BR24: a second period after the first works, a shared day does not.
func TestPeriodsOfOneEmployeeDoNotOverlapInTheTable(t *testing.T) {
	kit := testkit.NewDB(t)
	company := newCompany(t, kit, "PTA")
	s, colleague := newStaff(t, kit, company, "0007"), newStaff(t, kit, company, "0008")
	add := func(employee uuid.UUID, from string, last, reason, ends any) error {
		return run(t, kit, `INSERT INTO employee_periods (id, company_id, employee_id, start_date, last_day, end_reason, starts_at, ends_at)
			VALUES ($1, $2, $3, $4::text::date, $5::text::date, $6, now(), $7)`, uuid.NewV7(), company, employee, from, last, reason, ends)
	}
	requireViolation(t, add(s.employee, "2027-06-01", nil, nil, nil), "employee_periods_span_uq")
	must(t, kit, `UPDATE employee_periods SET last_day = '2027-01-31', end_reason = 'resigned', ends_at = now() WHERE id = $1`, s.period)

	requireViolation(t, add(s.employee, "2027-01-31", nil, nil, nil), "employee_periods_span_uq")
	require.NoError(t, add(s.employee, "2027-02-01", nil, nil, nil))

	// BR23: the last day, its reason, and its instant come together.
	now := time.Now()
	must(t, kit, `DELETE FROM employee_periods WHERE id = $1`, colleague.period)
	requireViolation(t, add(colleague.employee, "2027-01-04", "2027-01-31", nil, now), "employee_periods_end_ck")
	requireViolation(t, add(colleague.employee, "2027-01-04", nil, "resigned", nil), "employee_periods_end_ck")
	requireViolation(t, add(colleague.employee, "2027-01-04", "2027-01-31", "resigned", nil), "employee_periods_end_ck")
	requireViolation(t, add(colleague.employee, "2027-01-04", "2027-01-31", "bored", now), "employee_periods_end_reason_ck")
	requireViolation(t, add(colleague.employee, "2027-01-04", "2027-01-03", "resigned", now), "employee_periods_last_day_ck")
	requireViolation(t, add(colleague.employee, "2027-01-04", "2026-12-01", "resigned", now), "employee_periods_last_day_ck")
	for i, reason := range []string{
		"resigned", "contract_ended", "work_completed", "mutual_agreement", "retired", "deceased", "long_illness", "absconded", "violation",
		"detained", "efficiency", "company_closed", "court_ruling", "never_started", "transferred",
	} {
		day := time.Date(2027, 1, 4+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
		require.NoError(t, add(colleague.employee, day, day, reason, now), reason) // one day is a period
	}
}

// BR12, BR13, BR15, AC13, AC14, AC17
func TestTheFieldsFitTheKindOfEmployment(t *testing.T) {
	kit := testkit.NewDB(t)
	company := newCompany(t, kit, "PTA")
	const first, last = "2027-01-04", "2027-07-03"

	for name, w := range map[string]terms{
		"permanent":             {kind: "permanent"},
		"permanent, probation":  {kind: "permanent", probation: last},
		"contract":              {kind: "contract", end: last},
		"contract, registered":  {kind: "contract", end: last, registration: "REG-1", registered: first},
		"contract of one day":   {kind: "contract", end: first},
		"daily":                 {kind: "daily"},
		"internship":            {kind: "internship", end: last},
		"outsourcing":           {kind: "outsourcing", vendor: "PT Vendor Contoh"},
		"a row that has ended":  {kind: "daily", to: last},
		"ended before its date": {kind: "contract", to: "2027-02-01", end: last},
	} {
		t.Run(name, func(t *testing.T) {
			w.from = first
			_, err := addTerms(t, kit, newStaff(t, kit, company, uuid.New().String()), w)
			require.NoError(t, err)
		})
	}

	s := newStaff(t, kit, company, "0007")
	for name, test := range map[string]struct {
		terms      terms
		constraint string
	}{
		"unknown kind":              {terms{kind: "freelance"}, "employee_terms_kind_ck"},
		"outsourcing, no vendor":    {terms{kind: "outsourcing"}, "employee_terms_vendor_ck"},
		"a vendor of a permanent":   {terms{kind: "permanent", vendor: "PT V"}, "employee_terms_vendor_ck"},
		"empty vendor":              {terms{kind: "outsourcing", vendor: ""}, "employee_terms_vendor_name_ck"},
		"contract without an end":   {terms{kind: "contract"}, "employee_terms_end_ck"},
		"internship without an end": {terms{kind: "internship"}, "employee_terms_end_ck"},
		"contract with probation":   {terms{kind: "contract", end: last, probation: "2027-02-01"}, "employee_terms_probation_ck"},
		"daily with probation":      {terms{kind: "daily", probation: "2027-02-01"}, "employee_terms_probation_ck"},
		"end before the start":      {terms{kind: "contract", end: "2027-01-03"}, "employee_terms_dates_ck"},
		"probation before start":    {terms{kind: "permanent", probation: "2027-01-03"}, "employee_terms_dates_ck"},
		"a row without a day":       {terms{kind: "permanent", to: first}, "employee_terms_dates_ck"},
		"a row that runs back":      {terms{kind: "permanent", to: "2026-12-01"}, "employee_terms_dates_ck"},
		"empty registration":        {terms{kind: "contract", end: last, registration: ""}, "employee_terms_registration_number_ck"},
	} {
		t.Run(name, func(t *testing.T) {
			test.terms.from = first
			_, err := addTerms(t, kit, s, test.terms)
			requireViolation(t, err, test.constraint)
		})
	}
}

func TestOneKindOfEmploymentHoldsOnEachDay(t *testing.T) {
	kit := testkit.NewDB(t)
	company := newCompany(t, kit, "PTA")
	s, other := newStaff(t, kit, company, "0007"), newStaff(t, kit, newCompany(t, kit, "PTB"), "0007")
	first, err := addTerms(t, kit, s, terms{kind: "contract", from: "2027-01-04", to: "2027-07-01", end: "2027-06-30"})
	require.NoError(t, err)

	_, err = addTerms(t, kit, s, terms{kind: "contract", from: "2027-06-30", end: "2028-06-29", ext: first})
	requireViolation(t, err, "employee_terms_span_uq")
	_, err = addTerms(t, kit, s, terms{kind: "contract", from: "2027-07-01", end: "2028-06-30", ext: first})
	require.NoError(t, err)
	// S09: the extended row and the period belong to the same Company.
	_, err = addTerms(t, kit, other, terms{kind: "contract", from: "2027-07-01", end: "2028-06-30", ext: first})
	requireViolation(t, err, "employee_terms_company_id_extends_id_fk")
	other.period = s.period
	_, err = addTerms(t, kit, other, terms{kind: "permanent", from: "2027-01-04"})
	requireViolation(t, err, "employee_terms_company_id_period_id_fk")
}

// BR16: a Jabatan per day. A day that ends one row starts the next one.
func TestOneJabatanHoldsOnEachDay(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA := newCompany(t, kit, "PTA")
	s, role := newStaff(t, kit, ptA, "0007"), kit.NewCompanyRole(t, ptA)
	add := func(role uuid.UUID, from string, to, ends any) error {
		return run(t, kit, `INSERT INTO employee_roles (id, company_id, employee_id, role_id, valid_from, valid_to, starts_at, ends_at)
			VALUES ($1, $2, $3, $4, $5::text::date, $6::text::date, now(), $7)`, uuid.NewV7(), ptA, s.employee, role, from, to, ends)
	}
	now := time.Now()
	require.NoError(t, add(role, "2027-01-04", "2027-02-01", now))

	requireViolation(t, add(role, "2027-01-31", nil, nil), "employee_roles_span_uq")
	require.NoError(t, add(role, "2027-02-01", "2027-03-01", now))
	requireViolation(t, add(role, "2027-04-01", "2027-04-01", now), "employee_roles_dates_ck")
	requireViolation(t, add(role, "2027-04-01", "2027-03-01", now), "employee_roles_dates_ck")
	requireViolation(t, add(role, "2027-04-01", "2027-05-01", nil), "employee_roles_end_ck")
	requireViolation(t, add(role, "2027-04-01", nil, now), "employee_roles_end_ck")
	requireViolation(t, add(kit.NewCompanyRole(t, newCompany(t, kit, "PTB")), "2027-04-01", nil, nil), "employee_roles_company_id_role_id_fk")
	requireViolation(t, run(t, kit, `DELETE FROM company_roles WHERE id = $1`, role), "employee_roles_company_id_role_id_fk")
}

// BR17, AC19
func TestOneMainLocationHoldsOnEachDay(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	place := func(company uuid.UUID) (id uuid.UUID) {
		l := validLocation()
		require.NoError(t, addLocation(t, kit, company, l))
		require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id FROM locations WHERE code = $1`, l.code).Scan(&id))
		return id
	}
	s, shop, store, depot := newStaff(t, kit, ptA, "0007"), place(ptA), place(ptA), place(ptA)
	add := func(location uuid.UUID, main bool, from string, to any) error {
		return run(t, kit, `INSERT INTO employee_locations (id, company_id, employee_id, location_id, is_main, valid_from, valid_to)
			VALUES ($1, $2, $3, $4, $5, $6::text::date, $7::text::date)`, uuid.NewV7(), ptA, s.employee, location, main, from, to)
	}
	require.NoError(t, add(shop, true, "2027-01-04", "2027-02-01"))

	requireViolation(t, add(store, true, "2027-01-31", nil), "employee_locations_main_ex")
	require.NoError(t, add(store, true, "2027-02-01", nil))
	require.NoError(t, add(depot, false, "2027-01-04", nil), "an additional one beside the main one")
	requireViolation(t, add(depot, false, "2027-06-01", nil), "employee_locations_span_uq")
	requireViolation(t, add(shop, false, "2027-01-31", nil), "employee_locations_span_uq")
	requireViolation(t, add(shop, false, "2027-04-01", "2027-04-01"), "employee_locations_dates_ck")
	requireViolation(t, add(shop, false, "2027-04-01", "2027-03-01"), "employee_locations_dates_ck")
	requireViolation(t, add(place(ptB), false, "2027-04-01", nil), "employee_locations_company_id_location_id_fk")
	requireViolation(t, run(t, kit, `DELETE FROM locations WHERE id = $1`, shop), "employee_locations_company_id_location_id_fk")
}

func TestThePersonalDataHasClosedListsAndAWholeContact(t *testing.T) {
	kit := testkit.NewDB(t)
	s := newStaff(t, kit, newCompany(t, kit, "PTA"), "0007")
	must(t, kit, `INSERT INTO employee_personal (company_id, employee_id, citizenship) VALUES ($1, $2, 'citizen')`, s.company, s.employee)
	set := func(assignment string) error {
		return run(t, kit, `UPDATE employee_personal SET `+assignment+` WHERE employee_id = $1`, s.employee)
	}

	for column, values := range map[string][]string{
		"citizenship":    {"citizen", "foreigner"},
		"sex":            {"male", "female"},
		"marital_status": {"single", "married", "divorced", "widowed"},
		"religion":       {"islam", "protestant", "catholic", "hindu", "buddhist", "confucian"},
	} {
		for _, value := range values {
			require.NoError(t, set(column+` = '`+value+`'`), value)
		}
		requireViolation(t, set(column+` = 'other'`), "employee_personal_"+column+"_ck")
	}
	requireViolation(t, set(`birth_place = ''`), "employee_personal_birth_place_ck")
	requireViolation(t, set(`address = '`+text(501)+`'`), "employee_personal_address_ck")
	require.NoError(t, set(`contact_name = 'Ani', contact_relation = 'Ibu', contact_phone = '6281234567890'`))
	requireViolation(t, set(`contact_phone = NULL`), "employee_personal_contact_ck")
	requireViolation(t, set(`contact_name = NULL, contact_relation = NULL`), "employee_personal_contact_ck")
	requireViolation(t, set(`contact_phone = '0812'`), "employee_personal_contact_phone_ck")
	requireViolation(t, run(t, kit, `INSERT INTO employee_personal (company_id, employee_id, citizenship) VALUES ($1, $2, 'citizen')`,
		s.company, s.employee), "employee_personal_pk")
}

// BR30
func TestThePTKPHasOneStatusPerYear(t *testing.T) {
	kit := testkit.NewDB(t)
	s := newStaff(t, kit, newCompany(t, kit, "PTA"), "0007")
	add := func(year int, status string) error {
		return run(t, kit, `INSERT INTO employee_ptkp (company_id, employee_id, year, status) VALUES ($1, $2, $3, $4)`,
			s.company, s.employee, year, status)
	}

	for i, status := range []string{"TK/0", "TK/1", "TK/2", "TK/3", "K/0", "K/1", "K/2", "K/3"} {
		require.NoError(t, add(2027+i, status))
	}
	requireViolation(t, add(2027, "K/0"), "employee_ptkp_pk")
	requireViolation(t, add(2040, "TK/4"), "employee_ptkp_status_ck")
	requireViolation(t, add(27, "TK/0"), "employee_ptkp_year_ck")
}

// BR5: a NIK or a passport number has one owner in a Company; an NPWP may repeat.
func TestTheDigestOfAnIdentityNumberIsUniqueInItsCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA := newCompany(t, kit, "PTA")
	budi, sari := newStaff(t, kit, ptA, "0007"), newStaff(t, kit, ptA, "0008")
	other := newStaff(t, kit, newCompany(t, kit, "PTB"), "0007")
	add := func(s staff, kind string, digest []byte) error {
		return run(t, kit, `INSERT INTO employee_identities (company_id, employee_id, kind, sealed_number, digest)
			VALUES ($1, $2, $3, '\x01', $4)`, s.company, s.employee, kind, digest)
	}
	digest := hash32()

	require.NoError(t, add(budi, "nik", digest))
	requireViolation(t, add(budi, "nik", hash32()), "employee_identities_pk")
	requireViolation(t, add(sari, "nik", digest), "employee_identities_digest_uq")
	require.NoError(t, add(sari, "passport", digest), "another kind")
	requireViolation(t, add(budi, "passport", digest), "employee_identities_digest_uq")
	require.NoError(t, add(other, "nik", digest), "two Companies are never compared")
	require.NoError(t, add(budi, "npwp", digest))
	require.NoError(t, add(sari, "npwp", digest))
	requireViolation(t, add(other, "ktp", hash32()), "employee_identities_kind_ck")
	requireViolation(t, add(other, "npwp", digest[:31]), "employee_identities_digest_ck")
}

// BR10, BR11, BR34
func TestTheRulesOfTheBankAccountsInTheTables(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM banks`), "the rows come later, from an official list")
	must(t, kit, `INSERT INTO banks (code, name) VALUES ('001', 'Bank Contoh')`)
	ptA := newCompany(t, kit, "PTA")
	budi, sari := newStaff(t, kit, ptA, "0007"), newStaff(t, kit, ptA, "0008")
	other := newStaff(t, kit, newCompany(t, kit, "PTB"), "0007")
	proposer, decider := newAccount(t, kit, "sri"), newAccount(t, kit, "ton")
	digest := hash32()
	account := func(s staff, digest []byte) error {
		return run(t, kit, `INSERT INTO employee_bank_accounts (company_id, employee_id, bank_code, sealed_number, digest, holder_name)
			VALUES ($1, $2, '001', '\x01', $3, 'Contoh')`, s.company, s.employee, digest)
	}
	require.NoError(t, account(budi, digest))
	requireViolation(t, account(sari, digest), "employee_bank_accounts_digest_uq")
	require.NoError(t, account(other, digest))

	change := func(s staff, digest []byte, status string, by, at, reason any) error {
		return run(t, kit, `INSERT INTO bank_account_changes (id, company_id, employee_id, bank_code, sealed_number, digest, holder_name,
			reason, status, proposed_by, decided_by, decided_at, decision_reason)
			VALUES ($1, $2, $3, '001', '\x01', $4, 'Contoh', 'bank_changed', $5, $6, $7, $8, $9)`,
			uuid.NewV7(), s.company, s.employee, digest, status, proposer, by, at, reason)
	}
	now := time.Now()
	open := hash32()
	require.NoError(t, change(budi, open, "open", nil, nil, nil))
	requireViolation(t, change(budi, hash32(), "open", nil, nil, nil), "bank_account_changes_open_uq")
	requireViolation(t, change(sari, open, "open", nil, nil, nil), "bank_account_changes_open_digest_uq")
	require.NoError(t, change(other, open, "open", nil, nil, nil))
	require.NoError(t, change(budi, open, "approved", decider, now, nil))
	require.NoError(t, change(budi, open, "rejected", decider, now, "Salah orang"))
	require.NoError(t, change(budi, open, "withdrawn", nil, now, nil))

	requireViolation(t, change(sari, hash32(), "approved", proposer, now, nil), "bank_account_changes_decider_ck")
	requireViolation(t, change(sari, hash32(), "gone", nil, nil, nil), "bank_account_changes_status_ck")
	for name, err := range map[string]error{
		"open with a decider":        change(sari, hash32(), "open", decider, nil, nil),
		"open with a time":           change(sari, hash32(), "open", nil, now, nil),
		"approved without a decider": change(sari, hash32(), "approved", nil, now, nil),
		"approved without a time":    change(sari, hash32(), "approved", decider, nil, nil),
		"rejected without a reason":  change(sari, hash32(), "rejected", decider, now, nil),
		"withdrawn with a decider":   change(sari, hash32(), "withdrawn", decider, now, nil),
	} {
		t.Run(name, func(t *testing.T) { requireViolation(t, err, "bank_account_changes_decision_ck") })
	}
}

// BR25
func TestAnEmployeeHasOnePlannedMove(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA := newCompany(t, kit, "PTA")
	budi, sari := newStaff(t, kit, ptA, "0007"), newStaff(t, kit, ptA, "0008")
	next := newStaff(t, kit, newCompany(t, kit, "PTB"), "0001")
	move := func(from, to staff, status string) error {
		return run(t, kit, `INSERT INTO employee_transfers (id, company_id, employee_id, to_company_id, new_employee_id, start_date, starts_at, status)
			VALUES ($1, $2, $3, $4, $5, '2027-03-01', now(), $6)`, uuid.NewV7(), from.company, from.employee, to.company, to.employee, status)
	}

	require.NoError(t, move(budi, next, "planned"))
	requireViolation(t, move(budi, next, "planned"), "employee_transfers_planned_uq")
	require.NoError(t, move(budi, next, "done"))
	require.NoError(t, move(budi, next, "taken_back"))
	requireViolation(t, move(sari, next, "gone"), "employee_transfers_status_ck")
	requireViolation(t, move(sari, budi, "planned"), "employee_transfers_to_company_id_ck")
	requireViolation(t, move(sari, staff{company: next.company, employee: budi.employee}, "planned"),
		"employee_transfers_to_company_id_new_employee_id_fk")
}

// inCompany runs one statement as the application in a transaction of the Company.
func inCompany(t *testing.T, kit *testkit.DB, company uuid.UUID, sql string, args ...any) error {
	t.Helper()
	return pgx.BeginFunc(t.Context(), kit.App, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `SELECT set_config('app.company_id', $1, true)`, company.String()); err != nil {
			return err
		}
		_, err := tx.Exec(t.Context(), sql, args...)
		return err
	})
}

// D01: the way down takes the tables, the column, and the extension away; a second up gives the same schema.
func TestTheMigrationsOfTheEmployeesGoDownAndUpAgain(t *testing.T) {
	kit := testkit.NewDB(t)
	provider := newProvider(t, kit)
	const locations = 20270102000000
	latest := catalog(t, kit)

	_, err := provider.DownTo(context.WithoutCancel(t.Context()), locations)
	require.NoError(t, err)
	for _, line := range catalog(t, kit) {
		for _, gone := range []string{"employee_", "bank", "closes_at", "erased_at"} {
			if strings.Contains(line, gone) {
				// These two names were there before.
				require.Regexp(t, `account_employees|employee_id`, line)
			}
		}
	}
	require.Empty(t, names(t, kit, `SELECT extname FROM pg_extension WHERE extname = 'btree_gist'`))

	_, err = provider.Up(t.Context())
	require.NoError(t, err)
	require.Equal(t, latest, catalog(t, kit))
}
