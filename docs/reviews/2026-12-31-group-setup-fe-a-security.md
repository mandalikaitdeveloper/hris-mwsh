# Security Review: fe-a, T12 and T13

Date: 2026-12-31 · Gate: `frontend-security-review` · Author: `claude:opus-5.6`, the building session, so this is a self-review
Scope: `1ef6157..HEAD` of `feature/group-company-setup-fe-a`: `apps/hr-web/`, `packages/ui/` (three form parts), `packages/web-core/src/messages.ts`. People (T17), the
logo (T18), and the Group start page (T19) are not in it
Status: OPEN. W1 is fixed. W2 of the second review, low, waits for a disposition

Entry points reviewed, 9 server functions, no new server route:

| Server function | Operation | Kind |
|---|---|---|
| `contextRightsFn` | `GET /hr/session` | read |
| `listCompaniesFn` | `GET /hr/group/companies` | read |
| `getCompanyFn` | `GET /hr/group/companies/{company_id}` | read |
| `addCompanyFn` | `POST /hr/group/companies` | POST |
| `changeCompanyFn` | `PATCH /hr/group/companies/{company_id}` | POST |
| `deactivateCompanyFn`, `activateCompanyFn` | `POST /hr/group/companies/{company_id}/deactivate`, `/activate` | POST |
| `getOwnCompanyFn` | `GET /hr/company` | read |
| `changeOwnCompanyFn` | `PATCH /hr/company` | POST |

## Findings

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix | Disposition |
|---|---|---|---|---|---|---|
| W1 | low | `apps/hr-web/src/components/layout/use-unsaved.tsx`, `enableBeforeUnload`; `page-session.ts`, `leave` and `end` | FS14, BR25 | A sign-out and the end of a session leave the page with a full load. While a form has a draft, the browser first asks whether to leave. A person who chooses to stay keeps the old page: the session and the query cache are gone, but the values of the form stay on the screen of a shared computer. This track shows data of Companies only, no person. The forms of T17 will hold names and emails | Let the end win over the draft: `createPageSession` tells the page that it leaves, and `useUnsaved` then asks nothing. Test: with a draft, `leave()` and `end()` cause no question | accepted, fixed in `bb26842`, `e85584c`, and `b5d0ae0` |

No high and no medium finding.

### Coverage (owasp.md)

- Idempotency: not found: adding a Company has no key, as the README decides. The unique code refuses a repeat, and a lost answer shows as uncertain with the way to the
  list. A status change and an edit send the version, so a repeat changes nothing twice.
- Race conditions: not found: the server decides with the version. The page keeps the draft and shows the banner.
- N+1: not found: one API call per server function, besides the read of the session.
- Checked, not found: OWASP-A01, A02, A04 to A10, API1 to API6, API8, API9
- OWASP-A03: n/a: no dependency changed, so `bun audit` did not run
- API7, API10: n/a: no outbound call besides the own API

### Checked, no issue

- Guards (FS01, FS12): each function names the operation that its handler calls. A test runs each function of the feature without a session (401), without the right
  (403), and with all rights in the other mode (403). None of them reaches the API operation.
- Active context (FS09, S09): it comes from the URL, goes to the API as `X-Company-Id`, and is the second part of each key. The own profile accepts a Company context
  only. The id in `/group/companies/$companyId` is an object of the Group mode, never the context.
- A foreign or unknown Company shows the not-found page and asks for no rights (DS-HR06). An address that is no id sends no request.
- Input (FF05): each function has a schema, ids are UUIDs, and each text has a maximum. The own profile drops a `code` or a `status` that a caller adds. A reason comes from
  the list of its action.
- Data to the browser (FD02): the answers name their fields. The rights go to the browser as keys, as the session answer already did for the Group mode. No token.
- Modules (FA07): the constants hold texts and columns only. The tab message holds the account id and the query keys (FD10).
- URL (FS11): it holds the search by name or code of a Company, the status, and the cursor. A Company is no person.
- Methods (FF07, FS07): each mutation is a POST server function behind the CSRF check of `start.ts`, which did not change.
- Content (FS03): no raw HTML. Each address comes from a fixed route and an id. The CSP did not change.
- Errors (FS06): a known text or the generic one. A test lets the API answer 500 with an own text, and the page gets the generic one.
- Rights in the page: a menu entry, a button, and `OperationGate` are UX only. After a change of rights, the page can offer an old action until its next read. The API
  refuses it.
- Destructive action (FF08, S14): a deactivation needs its own right, a reason, and a dialog that names the Company and the effect.
- Autofill (FF09): off in each field of a Company.

## Second review: T21 mapping, W1, F2, and the logo (T18)

Date: 2026-12-31 · Gate: `frontend-security-review` · Author: `claude:opus-5.6`, the building session, so this is a self-review
Scope: `a10eeda..b272fa5`: `apps/hr-web/`, `packages/ui/src/components/search-choice.tsx`, `packages/web-core/src/tab-sync.ts`, and grep 6e. No browser and no real storage ran

Entry points reviewed: 6 new server functions, all POST, no new server route.

| Server function | Operation |
|---|---|
| `startLogoFn` | `POST /hr/group/companies/{company_id}/logo/uploads` |
| `completeLogoFn` | `POST /hr/group/companies/{company_id}/logo/uploads/{upload_id}/complete` |
| `removeLogoFn` | `DELETE /hr/group/companies/{company_id}/logo` |
| `startOwnLogoFn` | `POST /hr/company/logo/uploads` |
| `completeOwnLogoFn` | `POST /hr/company/logo/uploads/{upload_id}/complete` |
| `removeOwnLogoFn` | `DELETE /hr/company/logo` |

### Findings

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix | Disposition |
|---|---|---|---|---|---|---|
| W2 | low | `apps/hr-web/src/start.ts`, `connect-src` and `img-src` | FS08 | The API puts the bucket into the path of the address. The policy names the origin only. When the provider serves each customer from one origin, the policy also allows the buckets of strangers. Injected code could then send data there. It needs an injection first, and the nonce stops inline scripts | Let the variable hold the origin with the path of the bucket, for example `https://<host>/<bucket>/`. A policy source can hold a path. Check it against the provider in the probe before the first deploy | accepted: the variable names the origin with the path of the bucket. Fixed with T17 |

No high and no medium finding.

### Coverage (owasp.md)

- Idempotency: not found: the README has an approved row for the start. The completion and the removal have one effect. "Coba Lagi" makes a new start.
- Race conditions: not found: the API decides. The buttons are disabled while a file is on its way, which is help only.
- N+1: not found: one API call per server function, besides the read of the session.
- Checked, not found: OWASP-A01, A04 to A10, API1 to API6, API9
- OWASP-A02, API8: found: finding W2
- OWASP-A03: n/a: no dependency changed, so `bun audit` did not run
- API7, API10: n/a: the web server calls the own API only. The browser sends the file

### Checked, no issue

- Guards (FS01, FS12): the table test runs each new function without a session (401), without the right (403), and with the rights of the other mode (403).
- References (S27): the references of one mode open no choice of the other mode. A test covers both directions.
- Input (FF05, FS09): the ids are UUIDs. The kind comes from a list of two. The size is a positive integer. The name of the file goes nowhere.
- Signed address of the transfer: it goes to the browser in the answer of the start. It stays inside one function. A test searches the query cache and the mutation cache for it. A failed transfer
  drops its cause, so no error text holds it.
- Transfer: no cookie, no referrer, no redirect, only the headers of the API answer, and a time limit. An address without https gets no file, except on this machine.
- The file never passes the web server. The API checks the bytes and rewrites the image (BR8).
- Address of a logo: it is in the record, because the page shows it. It lives 30 minutes at most. An address without https, or with another scheme, shows the initials (FS03).
- Policy (FS08): a test compares both policies. Without the variable nothing changes. With it, `img-src` and `connect-src` get one origin. The variable refuses a path, a wildcard, and a `;`.
- Variable (FS13, FS05): it is in `src/server/env.ts` and `.env.example`. The public files of the build do not hold its name.
- End of the session (FS14): the page renders nothing and asks nothing, also when another tab signs out. Tests cover the end, the sign-out, and the other tab.
- Destructive action (FF08): the removal asks first, names the Company, and says that nobody can undo it.
- Data to the browser (FD02): the start answers three named fields. The session answer got the name and the references of the Group mode.
- Grep 6e: the exception is one exact path. A test proves that another `fetch` of the feature is still a hit.
