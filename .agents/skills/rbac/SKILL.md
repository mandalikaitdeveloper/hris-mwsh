---
name: rbac
description: 'Permission keys across API and web apps: which keys a module gets, Company or Group scope, a choice from another module without its read key, options endpoints, operation map, 401/403/404. Use for "izin", "hak akses", "RBAC", "tambah permission", "kenapa 403".'
---

# RBAC (API and web apps)

One key finishes one task. A person who may create A can finish A, also when the form needs a choice from B. The page of
B stays closed (ADR 0011). Rules: S01, S05, S09, S14, S20, S27, H08, FS01, FS12. Sessions belong to `backend-auth` and
`frontend-auth`.

**State on 2027-01-01:** built. The registry (`apps/api/internal/platform/permission/registry.go`) holds each key with its module, level, label, and help: the rights editor
shows a new key without a change of the web app. A Jabatan holds the rights of a Company, a Group role those of the setup (ADR 0025, `docs/modules/organization/`). The
example of a reference: `account:write` offers the Jabatan without `organization:read`.

| Reference | Read when |
|---|---|
| `references/backend.md` | You add a key, a reference, or an options endpoint |
| `references/frontend.md` | You gate a server function, a page, or a button |

## 1. Which check does this operation have

| Group | Who passes | Check | Refused |
|---|---|---|---|
| `/hr/<feature>` | an Account with the key in this Company | session of audience `hr`, then the Company, then the key | 401, 404, 403 |
| `/hr/group/<feature>` | an Account with the Group key | session of audience `hr`, then the key; every named Company is checked too | 401, 403, 404 |
| `/me/<feature>` | each Employee, for the own rows | session of audience `employee`; the person and the Company come from it (S05) | 401; a foreign row is 404 |

- `X-Company-Id` is a claim. The API answers 404 when the Account may not work in that Company, before it looks at a key.
- A `/me/*` operation has no key and no `X-Company-Id`. `hr-web` calls only `/hr/*`, and `employee-web` only `/me/*`.
- An HR key never opens a `/me/*` operation, and an employee session never opens `/hr/*`, also for the same Account.

## 2. Choose the keys

| Key | Covers |
|---|---|
| `<module>:read` | list, detail, and search |
| `<module>:write` | create, edit, and the normal steps of the work |
| `<module>:<action>` | one sensitive action (S14, S18): `import`, `export`, `approve`, a change of rights, a view of specific personal data |

- Ask for each new key: does a real person get this one without the other? If not, it is one key.
- No key per button, field, or screen, and no key for a choice in a form.
- A write key and an action key need the read key of the same module. Never a key of another module.
- Each key has one scope: `Company` or `Group`. A Group task has its own key, for example `employee_setup:import`. A Company
  key never opens a Group operation (ADR 0008).

## 3. What the task needs from other modules

Walk through the task on the screen, from open to saved. Put each foreign piece in one row of the module README, column
`References`:

| The screen needs | Solution |
|---|---|
| To choose a B | a **reference**: the options endpoint of B |
| The name of the B that A holds | a join in the answer of A. It is data of A now |
| A number or status of B to decide the save | the service of A calls the service of B (A02). The browser gets the result only |
| A list or detail of B to read | another task: the read key of B, or a link that shows only with that key |

A reference shows `id`, `label`, and at most one `hint`. No status, count, or contact data. A reference to employees needs a
reason in the README, and its hint is the employee number, never an identity number or an email.

## 4. Build order

1. Matrix in the README: task × key, with scope, references, and the refused answer.
2. Keys and the options endpoint (`references/backend.md`).
3. Contract: `x-permission` or `x-reference` on each operation, then regenerate the client.
4. Server functions, page, and buttons ask for the operation (`references/frontend.md`).
5. Tests of section 5.

## 5. Tests

- [ ] An actor with only the keys of the task finishes it: opens the form, loads each choice, and saves.
- [ ] The same actor gets 403 on the list and the detail of each other module.
- [ ] No session is 401. A session of the other audience is 401.
- [ ] A key held in Company A gives 404 or 403 in Company B, never data.
- [ ] A Company key does not open a Group operation.
- [ ] An options answer has exactly the three fields.
- [ ] A chosen id that is inactive, unknown, or of another Company is refused, and nothing changes.
- [ ] `/me/*` with the id of a colleague is 404.

## Common mistakes

| Mistake | Do instead |
|---|---|
| Give the read key of B so that a form works | a reference |
| Point a combobox at the list endpoint of B | the options endpoint |
| Check a job title or a role name in code | the key |
| Write a key as text in a web app | the operation |
| Trust an id because it came from the options | check it again in the save |
| Hide a button and call it safe | the API check is the control |
| Take the employee id of a `/me/*` call from the request | the session |
| Loop over all Companies with a Company key | a Group operation with its own key, one transaction per Company |
