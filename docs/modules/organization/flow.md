# Organization — Flows

Status of every flow: implemented.

## Who may give which right

```mermaid
flowchart TD
  a["Change of rights, or of a Jabatan of a person"] --> own{"Own Account, own Jabatan, or own Group role?"}
  own -->|yes| no["403"]
  own -->|no| mode{"Mode"}
  mode -->|Company| held{"Actor holds each right that is added or removed?"}
  mode -->|"Group, Company rights"| grant{"Actor holds organization_setup:grant?"}
  mode -->|"Group, Group rights"| gheld{"Actor holds each Group right?"}
  held -->|no| no
  held -->|yes| ok["save, audit"]
  grant -->|no| no
  grant -->|yes| ok
  gheld -->|no| no
  gheld -->|yes| ok
```

- "Own" also covers a Jabatan that the actor holds in the Company of a Group operation.
- To give a Jabatan is to give all its rights. To take or replace it also removes the rights of the old one. The same check holds for both sets.
- A Jabatan without rights passes for everybody with the write right.
- A delete of a Jabatan or a Group role removes its rights, so the same check holds (AB4).
- The rights of the actor are read again inside the transaction, never from the request (S14).
- A person whose access reaches beyond the own Company is changed by the Group only. The rule "Rights of a target" of
  `../auth/flow.md` stays, and "belongs to this Company" now means a Jabatan here or a bound Employee here.
- The system role is given and taken by nobody here (BR30 of `auth`).

## Locks (D14)

One order for all modules: the row of the system role, the Account, the structure lock of the Company, Divisions, Jabatan or Group role, then the
keys and the holders.

| Operation | Takes |
|---|---|
| Change of the structure, copy into a Company | the structure lock of that Company, then the changed rows |
| Order of Positions, add, delete | one advisory lock of the Positions |
| Rights of a Jabatan or a Group role | its row `FOR UPDATE`, then reads who holds it |
| Give or take a Jabatan or a Group role | the row of the system role, the Account, then the Jabatan `FOR SHARE` |

So a Jabatan cannot gain a right while somebody receives it, and it cannot be deleted while it is given.

## Add a person

```mermaid
sequenceDiagram
    actor R as Admin
    participant W as hr-web server
    participant U as auth
    participant O as organization
    R->>W: name, email, Jabatan
    W->>U: POST accounts
    U->>U: make the Account and the username
    U->>O: give each Jabatan and the Group role
    O->>O: check the rights of the actor, lock, write
    U->>U: make the activation link, audit
    U-->>W: person and link token, once
    W-->>R: dialog with the link
```

- All steps are one transaction, also with several Companies (`db.InCompanies`, ADR 0025).
- Two people with one name get two usernames: the unique constraint decides, and the service tries the next form.
- A repeat after a lost answer can make a second Account. The page says to check the list first. An `Idempotency-Key` is not required,
  because nothing is sent outside (S11).

## Copy of a structure

1. The preview reads the source, then the target, and answers what is new, what exists, and a fingerprint of the source and its rights.
2. The copy takes the structure lock of the target, computes both again, and compares the fingerprint. Another one is 409 `stale_version`.
3. A Division matches one with the same name below the matched parent. A Jabatan matches by its Division and Position. A match is skipped with its rights.
4. With "Salin juga hak aksesnya", only new Jabatan get rights, after the check of "Who may give which right".

## Audit (S02)

An entry holds ids, field names, keys, counts, and the reason code. It never holds a name of a person or an email (S28).

| Action | Company of the entry |
|---|---|
| `organization.division_added`, `_changed`, `_deleted` | that Company |
| `organization.role_added`, `_deleted`, `_keys_changed` with added and removed keys | that Company |
| `organization.role_given`, `organization.role_taken` | that Company |
| `organization.structure_copied` with the source and the counts | the target |
| `organization.position_added`, `_changed`, `_ordered`, `_deleted` | none, a Group change |
| `organization.group_role_added`, `_changed`, `_deleted`, `_keys_changed`, `_given`, `_taken` | none, a Group change |
| `auth.account_added`, `auth.account_changed` | the Company of a Company admin, none for the Group |

## Cross-module calls

| Caller | Calls | For |
|---|---|---|
| `auth` | `organization` | the rights of each request, "has any right" at the sign-in, give and take |
| `auth` | `company` | names and status |
| `organization` | `company` | the check of a Company in the Group mode |

`organization` never imports `auth`. The names of holders come through `auth`, which composes the answer of `GET …/roles/{id}` for the web app: the
handler lives in `organization` and gets a small function for the names at the wiring (A06).
