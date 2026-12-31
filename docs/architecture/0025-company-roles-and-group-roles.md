# 0025 Jabatan of a Company, and Group roles

Status: Accepted 2026-12-31 (owner, start bundle). Not built yet. It replaces the role tables of ADR 0022 and adds an exception to ADR 0008.

## Context

ADR 0022 has one table of named roles for both scopes. The owner decided that rights belong to the Jabatan: one Division of one Company with
one Position. Such a row is Company data, so it needs a `company_id` and a policy (ADR 0009).

## Decision

The owner decided:

- A Jabatan holds the rights of a Company. A Group role holds setup rights for every Company.
- A person has at most one Jabatan per Company, and at most one Group role beside them.
- A Group admin with an own right gives each Company right to a Jabatan, with a reason, never to the own Account.
- The HR app opens only for an Account with at least one right.

Technical part:

- `roles` splits into `company_roles` with `company_id`, and `group_roles`. In code a Jabatan is a `CompanyRole`.
- The module `organization` owns Divisions, Positions, both kinds of roles, their keys, and who holds them. `auth` owns Accounts and
  sessions and asks `organization` for the rights. Direction: `auth` → `organization` → `company`.
- The sign-in must know whether an Account has a right in some Company, before a Company is set. So `company_role_keys` has a second
  policy for reads: the rows of a Jabatan that the set Account holds. It follows the pair of policies of ADR 0022.
- `db.InCompanies` runs one transaction that sets one Company after the other, never two at once. **Exception to ADR 0008**, which asks
  for one transaction per Company. It has four callers: a new person with several Jabatan, the detail of a person in the Group mode, the
  setup summary (at most 100 Companies), and the copy of a structure. For these four it is also the exception to D09 and T09: row level security
  has no bypass (ADR 0009), so one statement cannot read several Companies. The test of each asserts a fixed number of statements per Company.
  All four are setup work, and a half result would mislead. A list of callers in a test keeps it
  closed.
- The registry describes each key for the editor: module, level (`read`, `write`, or `action`), and an Indonesian label. The web app shows the
  catalog and never names a key (FS12).

## Consequences

- The sign-in, the rights of each request, `cmd/bootstrap`, and `cmd/seed` change in the contract job.
- The migration keeps the Group roles, the system role with `first_held_at`, and who holds them. It drops the invented Company
  roles, because no released data exists.
- One more statement per HR request reads the rights. A measurement decides about a cache, not a guess.

## Revisit when

- A right needs a condition, for example only the own Division.
