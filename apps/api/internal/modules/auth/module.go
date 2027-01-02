// Package auth holds the sign-in, the sessions, and the credentials of an Account.
// Owns: accounts, sessions, and the other tables of the sign-in. Depends on: company, location, and organization,
// which owns the rights. The module employee imports this one, and gives it one function (ADR 0031).
package auth

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/company"
	"hris/api/internal/modules/location"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/report"
	"hris/api/internal/platform/sealed"
)

// Deps is what internal/app gives to the module.
type Deps struct {
	Pool      *pgxpool.Pool
	Companies *company.Service
	// EmployeeFacts reads the Employee of an Account.
	EmployeeFacts EmployeeFactsOf
	// Organization answers what an Account may do.
	Organization *organization.Service
	// Locations counts the active Locations of a Company for the setup summary.
	Locations *location.Service
	// Sealed encrypts the secret of the second factor.
	Sealed          *sealed.Box
	RecoveryCodeKey []byte
	// Limiter counts the attempts of a sign-in (S15).
	Limiter *ratelimit.Limiter
	// Reports makes the CSV file and the print data of the people.
	Reports *report.Maker
}

// Service holds the rules of the module. It asks the owners about a Company, an Employee, and the rights (A02).
type Service struct {
	pool          *pgxpool.Pool
	companies     *company.Service
	employeeFacts EmployeeFactsOf
	rights        *organization.Service
	locations     *location.Service
	sealed        *sealed.Box
	recoveryKey   []byte
	limiter       *ratelimit.Limiter
	reports       *report.Maker
	passwords     *passwords
}

// New makes the service.
func New(deps Deps) *Service {
	return &Service{
		pool: deps.Pool, companies: deps.Companies, employeeFacts: deps.EmployeeFacts, rights: deps.Organization,
		locations: deps.Locations,
		sealed:    deps.Sealed, recoveryKey: deps.RecoveryCodeKey, limiter: deps.Limiter, reports: deps.Reports,
		passwords: newPasswords(passwordHashSlots),
	}
}
