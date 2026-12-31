package main

import (
	"strings"
	"uuid"

	"hris/api/internal/modules/auth"
)

// The password of each seed person. It is in the source on purpose: the seed runs on a local database only.
const firstPassword = "Sandi contoh lokal 2026" //nolint:gosec // no secret, see above

// Every row of the seed has a fixed id, so a second run knows its own rows (N8). All names are invented.
type seedCompany struct {
	id                   uuid.UUID
	code, name, inactive string
}

var (
	companySatu = seedCompany{id: fixedID("c1"), code: "SATU", name: "PT Contoh Satu"}
	companyDua  = seedCompany{id: fixedID("c2"), code: "DUA", name: "PT Contoh Dua"}
	companyTiga = seedCompany{id: fixedID("c3"), code: "TIGA", name: "PT Contoh Tiga", inactive: "inactive"}
	companies   = []seedCompany{companySatu, companyDua, companyTiga}
)

type seedDivision struct {
	id      uuid.UUID
	company seedCompany
	parent  *seedDivision // above it in the same Company
	name    string
}

type seedPosition struct {
	id   uuid.UUID
	name string // the rank is its place in the list
}

// seedCompanyRole is a Jabatan. With allKeys it holds every Company key, else none.
type seedCompanyRole struct {
	id       uuid.UUID
	division *seedDivision
	position seedPosition
	allKeys  bool
}

func (r seedCompanyRole) name() string { return r.division.name + " · " + r.position.name }

type seedRole struct {
	id   uuid.UUID
	name string
}

var (
	positionDirector = seedPosition{id: fixedID("b1"), name: "Direktur"}
	positionManager  = seedPosition{id: fixedID("b2"), name: "Manager"}
	positionStaff    = seedPosition{id: fixedID("b3"), name: "Staff"}
	positions        = []seedPosition{positionDirector, positionManager, positionStaff}

	boardSatu     = &seedDivision{id: fixedID("d1"), company: companySatu, name: "Direksi"}
	hrSatu        = &seedDivision{id: fixedID("d2"), company: companySatu, parent: boardSatu, name: "HR"}
	warehouseSatu = &seedDivision{id: fixedID("d3"), company: companySatu, parent: boardSatu, name: "Gudang"}
	boardDua      = &seedDivision{id: fixedID("d4"), company: companyDua, name: "Direksi"}
	hrDua         = &seedDivision{id: fixedID("d5"), company: companyDua, parent: boardDua, name: "HR"}
	divisions     = []*seedDivision{boardSatu, hrSatu, warehouseSatu, boardDua, hrDua} // a parent comes first

	hrManagerSatu = seedCompanyRole{id: fixedID("f1"), division: hrSatu, position: positionManager, allKeys: true}
	hrManagerDua  = seedCompanyRole{id: fixedID("f3"), division: hrDua, position: positionManager, allKeys: true}
	// A Jabatan without a right: the HR app stays closed to its holder (BR12 of organization).
	warehouseStaff = seedCompanyRole{id: fixedID("f4"), division: warehouseSatu, position: positionStaff}
	companyRoles   = []seedCompanyRole{hrManagerSatu, hrManagerDua, warehouseStaff}

	groupRole = seedRole{id: fixedID("f2"), name: "Admin Grup Contoh"}
)

type seedEmployee struct {
	id      uuid.UUID
	company seedCompany
	number  string
}

type seedPerson struct {
	accountID     uuid.UUID
	name          string
	system, group bool
	roles         []seedCompanyRole // one Jabatan per Company
	employee      *seedEmployee
}

var seedPeople = []seedPerson{
	{accountID: fixedID("a1"), name: "Rudi Hartono", system: true},
	{
		accountID: fixedID("a2"), name: "Sari Wulandari", roles: []seedCompanyRole{hrManagerSatu},
		employee: &seedEmployee{id: fixedID("e2"), company: companySatu, number: "001"},
	},
	{
		accountID: fixedID("a3"), name: "Rina Kusuma", roles: []seedCompanyRole{hrManagerSatu, hrManagerDua},
		employee: &seedEmployee{id: fixedID("e3"), company: companySatu, number: "002"},
	},
	{accountID: fixedID("a4"), name: "Dewi Anggraini", group: true},
	{
		accountID: fixedID("a5"), name: "Budi Santoso", roles: []seedCompanyRole{warehouseStaff},
		employee: &seedEmployee{id: fixedID("e5"), company: companySatu, number: "003"},
	},
}

// username is the one that the rule makes from the name (BR21). The seed names do not collide.
func (p seedPerson) username() string {
	return auth.FirstUsername(p.name)
}

// fixedID is a UUID v7 of the time zero, which no uuid.NewV7() call makes.
func fixedID(tail string) uuid.UUID {
	return uuid.MustParse("00000000-0000-7000-8000-0000000000" + tail)
}

// email is the first name at the reserved test domain.
func (p seedPerson) email() string {
	first, _, _ := strings.Cut(p.name, " ")
	return strings.ToLower(first) + "@contoh.test"
}

func (p seedPerson) roleName() string {
	switch {
	case p.system:
		return "Administrator Sistem"
	case p.group:
		return groupRole.name
	case len(p.roles) > 0:
		return p.roles[0].name() // each seed person has the same Jabatan in every Company
	}
	return "-"
}

func (p seedPerson) roleCompanies() string {
	names := make([]string, len(p.roles))
	for i, role := range p.roles {
		names[i] = role.division.company.name
	}
	if len(names) == 0 {
		return "-"
	}
	return strings.Join(names, ", ")
}

func (p seedPerson) employeeCompany() string {
	if p.employee == nil {
		return "-"
	}
	return p.employee.company.name
}
