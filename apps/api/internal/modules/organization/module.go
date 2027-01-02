// Package organization holds the structure of each Company and the rights: Divisions, Positions, the Jabatan of a
// Company (company roles), Group roles, their keys, and who holds them (ADR 0025).
// Owns: divisions, positions, company_roles, company_role_keys, account_company_roles, employee_roles, group_roles,
// group_role_keys, account_group_roles.
// It reads account_employees of auth to find the Employee of an Account (ADR 0031). Depends on: company. It never
// imports auth.
package organization

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/ratelimit"
)

// Holder is how the page of a role shows an Account that holds it.
type Holder struct {
	Name, Username string
}

// HolderNames returns the names of the Accounts by id, in the transaction of the caller. An id that it does not know is
// missing in the answer. Accounts belong to auth, which this module never imports, so internal/app passes the function
// (A06).
type HolderNames func(ctx context.Context, tx pgx.Tx, accountIDs []uuid.UUID) (map[uuid.UUID]Holder, error)

// Deps is what internal/app gives to the module.
type Deps struct {
	Pool *pgxpool.Pool
	// Companies answers whether a Company of the Group mode exists and is active.
	Companies *company.Service
	// Limiter counts the calls of the options endpoints (S15).
	Limiter     *ratelimit.Limiter
	HolderNames HolderNames
}

// Service holds the rules of the module. The module auth asks it for the rights of an Account (A02).
type Service struct {
	pool        *pgxpool.Pool
	companies   *company.Service
	limiter     *ratelimit.Limiter
	holderNames HolderNames
}

// New makes the service.
func New(deps Deps) *Service {
	return &Service{pool: deps.Pool, companies: deps.Companies, limiter: deps.Limiter, holderNames: deps.HolderNames}
}
