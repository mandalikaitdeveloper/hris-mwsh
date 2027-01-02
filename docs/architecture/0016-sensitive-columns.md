# 0016 Storage of specific personal data

Status: Accepted 2027-01-02 (owner) for identity number, tax number, and bank account: option B. The salary stays proposed. Questions 2 and 3 are
open and block the first deploy.

## Context

These values harm people when they leak (`docs/conventions/privacy.md`). Row level security and permission keys protect the way
through the API. They do
not protect a stolen backup, a copied database, or a person with database access.

| Threat | Key and policy | Encrypted disk | Encrypted column |
|---|---|---|---|
| HR person without the right | yes | no | no |
| Stolen disk | no | yes | yes |
| Stolen dump or backup, an admin of the database, SQL injection | no | no | yes, when the key is elsewhere |
| Somebody controls the API process | no | no | no: it holds the key |

## Options

| Option | Cost |
|---|---|
| A. Plain column, own key and operation (S29), encrypted disk and backups | None in the code. A dump holds readable values |
| B. Encryption in the API (recommended for identity number, tax number, bank account) | No SQL filter, sort, or sum. Key handling. A lost key is lost data |
| C. `pgcrypto` in PostgreSQL | The key travels in each statement and can reach a log. Refused |

## Decision

Proposed: **B** for identity number, tax number, and bank account; **A** for salary, because reports add it up in SQL. Rules for B:

- AES-256-GCM of the standard library, with a random nonce per value (`cipher.NewGCMWithRandomNonce`). The additional data is
  table, column, Company, and row id, so a
  value copied to another row does not open.
- The stored bytes start with a key number. A new key encrypts new values, and a job encrypts the old ones again. Both keys stay
  until it ends.
- The key comes from the environment or a secret store. It is never in the database or in its backup
  (`docs/conventions/operations.md`).
- Exact search and "already exists": a second column with HMAC-SHA-256 over the Company id and the normalized value, with its own
  key. A plain hash is useless: there
  are few enough identity numbers to try them all. The Company id keeps equal persons of two Companies apart (product invariant 3).
- A masked form shows the last digits. Store them only when a list needs them, because they weaken the protection.

## Questions for the owner

1. Which of the three classes, and salary: A or B?
2. Who keeps the key, who keeps the copy, and where? Two persons at least.
3. May the hosting provider hold the key?

## Consequences

- One package `platform/sealed` with golden tests; no module calls `crypto/aes` itself.
- A restore test includes the key: a backup that nobody can open is no backup.
- After B, the values are not in an SQL report or a support query.

## Revisit when

- A key service of the hosting is chosen, or an auditor asks for a hardware key.
