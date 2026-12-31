// Package organization holds the structure of each Company and the rights: Divisions, Positions, the Jabatan of a
// Company (company roles), Group roles, their keys, and who holds them (ADR 0025).
// Owns: divisions, positions, company_roles, company_role_keys, account_company_roles, group_roles, group_role_keys,
// account_group_roles. Depends on: company. It never imports auth.
package organization

// Service holds the rules of the module. The module auth asks it for the rights of an Account (A02).
type Service struct{}

// New makes the service.
func New() *Service { return &Service{} }
