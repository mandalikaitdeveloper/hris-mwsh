// Package auth holds the sign-in, the sessions, the credentials, and the rights of an Account.
// Owns: accounts, roles, sessions, and the other tables of the sign-in. Depends on: company, employee.
package auth

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
)

// Service holds the rules of the module. It asks the owners about a Company and an Employee (A02).
type Service struct {
	pool      *pgxpool.Pool
	companies *company.Service
	employees *employee.Service
}

// New makes the service.
func New(pool *pgxpool.Pool, companies *company.Service, employees *employee.Service) *Service {
	return &Service{pool: pool, companies: companies, employees: employees}
}
