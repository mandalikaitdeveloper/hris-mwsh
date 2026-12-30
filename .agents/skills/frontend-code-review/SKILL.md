---
name: frontend-code-review
description: 'Review frontend code (apps/hr-web, apps/employee-web, packages/) against the F* rule IDs; report findings by severity with file:line and a fix. Use for "review kode frontend", a diff, branch, or snippet, and as the frontend code review gate. Not for Go code (use backend-code-review).'
---

# Frontend Code Review (Gate)

This **fixed gate** ends a frontend feature. Another model family runs it (flow §7). An `APPROVED` verdict closes the gate; it
does not wait for the user. A self-review never closes it. If you review your own code, say so.

## Modes

- **Pending change**: `git diff` and `git diff --staged`, or `git diff <base>...HEAD`.
- **Files**: the named files, plus the route and feature files they depend on.
- **Snippet**: the pasted code only. Say which rules need more context.

## Severity

- 🔴 **Critical**: a MUST or MUST NOT rule is broken, or a gate was skipped.
- 🟡 **Should fix**: a SHOULD rule without a reason, or a real maintenance risk.
- 🟢 **Nit**: style or naming that no rule covers.

## Procedure

1. Read `frontend-dev-flow/references/rules.md`, and `docs/DESIGN.md` for a UI change.
2. Confirm the earlier gates ran: `frontend-security-review` for a server function, route, auth, service worker, or rendering
   change; tests for server functions and schemas (FQ01, FQ04, FQ07).
3. For a list screen, compare the code with the list mode in `ui.md`.
4. Check the diff with the table below, then the rest of the catalog.
5. Run `bun run lint:web`, `bun run --cwd apps/<app> check`, and
   `bun .agents/skills/frontend-verify/scripts/verify-greps.ts`. A read-only reviewer of another family does not run them:
   the author puts the output in the review request (`.agents/prompt-review.md` rule 6).
6. Write the report. Cite a rule ID in every finding.

## High-miss checks

| Rule | 🔴 when |
|---|---|
| FS01 | A server function without a guard; a route guard as the only check; a guard that names another operation than the call |
| FA10 | A server route for a normal read or a mutation; a route that works before its check |
| FS12 | A permission key as text |
| FA06 | A key outside the factory; a key without a value that `queryFn` reads; an `hr-web` key without the active context |
| FA02, FA04 | A component imports `*.server.ts`; the browser calls the API |
| FA07 | A module-level `QueryClient`, empty `Map`, or `let` with request data |
| FA11 | An app imports the other app; a package imports an app |
| FA12 | A limit, quota, deadline, or status decision in a web app |
| FA13, FA14 | A cache write at runtime; `skipWaiting()` in the install step; a reload without the user |
| FD02 | A spread or raw API answer goes to the browser |
| FD03 | An API call without `unwrap`; a `data!` assertion; a retry with `reset()` only |
| FD04 | A filter in `useState` that never reaches the URL; a URL schema without `.catch()`; a mode that differs from `ui.md` |
| FD05 | A mutation without `refresh`; `router.invalidate()` in place of a key; sign-out that keeps the cache |
| FD07 | A list loader without `startQuery`; a component that reads loader data for a list |
| FD10, FD11 | A mutation that tells no other tab; an edit form without the DS-M09 banner; a refetch that overwrites a draft |
| FD12 | SSE on a screen that `ui.md` does not name; an event that carries data; no polling fallback |
| FT05 | An effect that derives, copies, or reads data |
| FT08 | A data list keyed by the index |
| FF01, FF02 | `useState` per field; a schema without `satisfies` |
| FF05, FF06 | A server function with an input and no validator; a server error that is lost or only in a toast |
| FF08 | A destructive action without `AlertDialog` |
| FS10 | A key per click or per render, or no key, for an S11 mutation; an editable form after a lost answer |
| FS11 | A name, email, or identity number in a URL, a GET server function, or a log |
| FU01, FU02 | A native control; a palette class or a color literal |
| FU04 | A data view without loading, empty, error, or no-permission state |
| FU06 | `.sort()` or `.filter()` on a page of API rows |
| FA15, FA16 | A server function call around `createServerFnFetch`; a budget raised without a reason |
| FD08 | A fixed zone or the zone of the browser; a time of record without WIB, WITA, or WIT; a calendar date moved through a zone |
| FF09, FS16 | A field about another person without `autoComplete="off"`; a full identity number, salary, or account in an answer that shows it masked |
| FU11, FU12 | A sentence in a component; `error.message` on the screen; a code without its own text where the user needs another next step |
| FQ03 | A mock of Start, Router, or Query internals |
| FQ04, FQ07 | No test for no session, no right, or the number of API calls |

## Also check

- UX: the floorplan of `ui.md`, one primary action, "Batal" left of it, and the copy checklist below.
- `hr-web`: the active Company is visible (DS-HR01). `employee-web`: touch size, safe areas, and no network (DS-EMP03 to
  DS-EMP05).
- Reuse: a pattern used twice moves to `packages/ui` or `packages/web-core`. Code that rebuilds an export of a package is a
  finding.
- A change in a package fits both apps.
- Names use the terms of `docs/product-context.md`. No dead code, no `TODO`, no comment that repeats the code.
- Server and browser render the same text (FD08).

## Copy checklist (DS-W01 to DS-W10)

Read each text on the running screen or in the diff, next to the copy table of `ui.md`. 🔴 when one line fails:

- [ ] The screen says the same as the reviewed copy table.
- [ ] Each button is a verb, and its verb repeats the question of the dialog. No "Ya", "Tidak", "OK".
- [ ] A confirmation names the object, the effect, and whether it can be reversed. A Group action names its Companies.
- [ ] Each error says how to fix it. No word of the technology, no English, no code besides "Kode bantuan".
- [ ] First use, no match, and no permission have three different texts.
- [ ] A lost answer never reads as a failure, and nothing reads as saved before the answer.
- [ ] One concept has one term, equal to `docs/product-context.md`, also in the export and the print.
- [ ] A time shows its zone; an amount is "Rp1.500.000"; a long name and a long amount still fit.

`verify-greps.ts` finds only fixed phrases. A right word with a wrong meaning needs a reader.

## Report format

```markdown
# Frontend Code Review — <scope> (<mode>, self-review: yes/no)

## 🔴 Critical
### 1. <title> (<rule ID>)
`apps/<app>/src/features/employee/components/employee-list.tsx:42`
Problem: <what is wrong and its consequence>.
Fix: <corrected code>

## 🟡 Should fix
## 🟢 Nits
## ✅ Good (at most 3)

Gates: security review <ran / not applicable / MISSING>, tests <present / MISSING>,
list mode <recorded / not applicable / MISSING>, check <clean / N errors>, lint <clean / N issues>, greps <clean / N hits>.
```

No findings: write "No issues found", the rules that you checked, and the gate line.
