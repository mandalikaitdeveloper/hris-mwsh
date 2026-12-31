# Frontend Security Review — track fe-b: structure, rights, Group roles, copy

Date: 2026-12-31 · Tasks: T14, T15, T16 · Diff: `804f5b2` to the commit "T16 add the wizard that copies a structure"
Reviewer: the building session (`claude:opus-5.6`), as flow §7 asks. The code review by another model family follows.
Method: read of each chain guard → validator → handler → server code → returned fields; the greps 6a to 6x; the bundle check of `hr-web`.

Entry points reviewed: 30 server functions, no server route.

| File in `apps/hr-web/src/features/organization/` | Functions | Operations |
|---|---|---|
| `organization.functions.ts` | 17 | the 8 operations of the structure and of the rights of a Jabatan, once per mode; the options of the Companies |
| `positions.functions.ts` | 5 | `/hr/group/positions` |
| `group-roles.functions.ts` | 6 | `/hr/group/roles` |
| `copy.functions.ts` | 2 | `/hr/group/organization/copy`, `…/copy/preview` |

## Must fix

None.

## Should fix

**S1, low — a guard that names a wrong operation of the same module can pass the tests** (FS01, FQ04)

- Where: `apps/hr-web/src/features/organization/organization.functions.test.ts`, the 403 case of each function.
- Now: the actor of that case has no right in the mode at all. A delete function with the guard of the write operation would still answer 403 there.
- Risk: a later edit opens a delete to a person with the write right in the web server. The API still refuses it, so no data is at risk.
- Checked by hand today: each of the 30 guards names the operation that its handler calls.
- Proposed fix: give the actor every key of the mode except the one that the operation needs, and expect 403.
- **Disposition: fixed in `6bc956c`.** Some operations share a key, so the test gives the operation under test a key of its own. The actor holds
  every other right. All 30 functions have the case, also the options of the Companies. With each guard name changed, all 30 cases failed.

**S2, low — a change of rights that ends access has no separate question** (FF08, DS-M03)

- Where: `apps/hr-web/src/features/organization/components/rights-editor.tsx`.
- Now: the page names the number of people, says that the change works at once, and needs a reason. `ui.md` plans no dialog.
- Risk: a wrong "Tidak Ada" closes the app for each holder until somebody corrects it. The audit log keeps the change.
- Proposed fix: the owner decides. Either keep the page as designed, or ask with an `AlertDialog` when the change removes a right from a role with holders.
- **Disposition: fixed in `234b3bf`** (also 3-F1 of the code review). An `AlertDialog` asks before the request, for a Jabatan in both modes and for a
  Group role. A save that only adds, or a role without holders, asks nothing. The number of people comes from the newest read.

### Coverage (owasp.md)

- Idempotency: n/a: no operation here takes an `Idempotency-Key` (organization README → SOP decisions). A lost answer of a save says that the
  outcome is uncertain. A repeated copy skips what exists.
- Race conditions: not found: checked that each edit sends the `version` that the person saw, that the order sends one per Position, and that the
  copy sends the `fingerprint` of the check that the person saw.
- N+1: not found: checked one API call per function in the tests. The wizard reads two names of Companies beside its check, in parallel.
- Checked, not found: OWASP-A01, A02, A04 to A06, A08 to A10, API1, API3 to API6, API8 to API10
- OWASP-A03: n/a: no dependency changed.
- OWASP-A07, API2: n/a: no change of the session or the sign-in.
- API7: n/a: no address comes from a user.

## Checked, no issue

- Authorization: each function has `operation(...)`. The guard runs before the validator. 401 and 403 are tested for all functions except the options
  of the Companies, which has a 403 test only for a missing reference and for a Company context.
- Rights editor: the browser sends a complete set of opaque keys, a reason, and a version. The disabled controls are UX only. The API checks the own
  role, the system role, and each right that moves (BR8, BR9, BR18, BR19).
- Active context: the validators accept one kind of context per function, so a Company context never reaches a Group function. Each query key holds the
  context and the Company.
- Group actions: each one names its Company before it runs. Without the name, the page offers no action (DS-HR05).
- Input: ids are `z.uuid()`, names have at most 100 characters, keys at most 100 entries, the order at most 50, a search at most 64 characters.
- Data to the browser: each answer names its fields. The rights page returns the names and sign-in names of at most 20 holders, as `ui.md` plans.
- URLs: a GET holds ids and the search text of a Company. No name of a person is in a URL. The search in the tree makes no request.
- Content: no raw HTML, no address from data, no browser storage, no log.
- Errors: a save shows known texts. The text of the API shows at a field only for the detail `invalid` (FF06).
- Bundle: no server variable and no source map in the public files of `hr-web`.
