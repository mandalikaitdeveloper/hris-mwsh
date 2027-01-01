# Security Review: fe-a, T12 and T13

Date: 2026-12-31 · Gate: `frontend-security-review` · Author: `claude:opus-5.6`, the building session, so this is a self-review
Scope: `1ef6157..HEAD` of `feature/group-company-setup-fe-a`: `apps/hr-web/`, `packages/ui/` (three form parts), `packages/web-core/src/messages.ts`. People (T17), the
logo (T18), and the Group start page (T19) are not in it
Status: OPEN. W1 and W2 are fixed. W3 of the third review, low, waits for a disposition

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
| W2 | low | `apps/hr-web/src/start.ts`, `connect-src` and `img-src` | FS08 | The API puts the bucket into the path of the address. The policy names the origin only. When the provider serves each customer from one origin, the policy also allows the buckets of strangers. Injected code could then send data there. It needs an injection first, and the nonce stops inline scripts | Let the variable hold the origin with the path of the bucket, for example `https://<host>/<bucket>/`. A policy source can hold a path. Check it against the provider in the probe before the first deploy | accepted: the variable names the origin with the path of the bucket. Fixed in `fb03f63` |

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

## Third review: people (T17), Group start (T19), W2, D3, D6

Date: 2026-12-31 · Gate: `frontend-security-review` · Author: `claude:opus-5.6`, the building session, so this is a self-review
Scope: `ab30c37..5baaca9`, `apps/hr-web/` only. No browser and no real API ran

Entry points reviewed: 25 new server functions, no new server route. "both" means one function per mode, each with its own operation.

| Server function | Operation below `/hr` and `/hr/group` | Kind |
|---|---|---|
| `searchPeopleFn`, `searchGroupPeopleFn` | `POST …/accounts/search`, both | read by POST: the text holds names |
| `getPersonFn`, `getGroupPersonFn` | `GET …/accounts/{id}`, both | read |
| `addPersonFn`, `addGroupPersonFn` | `POST …/accounts`, both | POST |
| `changePersonFn`, `changeGroupPersonFn` | `PATCH …/accounts/{id}`, both | POST |
| `giveRoleFn`, `takeRoleFn` | `PUT`, `DELETE /hr/accounts/{id}/role` | POST |
| `giveCompanyRoleFn`, `takeCompanyRoleFn` | `PUT`, `DELETE /hr/group/accounts/{id}/companies/{company_id}/role` | POST |
| `giveGroupRoleFn`, `takeGroupRoleFn` | `PUT`, `DELETE /hr/group/accounts/{id}/group-role` | POST |
| `issueLinkFn`, `issueGroupLinkFn` | `POST …/accounts/{id}/access-link`, both | POST |
| `endAccessFn`, `endGroupAccessFn` | `POST …/accounts/{id}/sessions/end`, both | POST |
| `resetFactorFn` | `POST /hr/group/accounts/{id}/second-factor/reset` | POST |
| `roleOptionsFn`, `companyRoleOptionsFn`, `groupRoleOptionsFn` | the three options operations of the roles | read, by reference |
| `getGroupSetupFn` | `GET /hr/group/setup` | read |
| `getGroupProfileFn`, `changeGroupProfileFn` | `GET`, `PUT /hr/group/profile` | read, POST |

### Findings

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix | Disposition |
|---|---|---|---|---|---|---|
| W3 | low | `apps/hr-web/src/features/account/components/access-link-dialog.tsx` | FS14 | The access link opens the account of another person. The dialog shows it in full until somebody closes it or the session ends, up to 30 minutes without use. "Salin Tautan" also leaves it in the clipboard, which no web page can clear reliably. On a shared HR computer the next person can read it. The link works once, for 1 or 24 hours, and a new link or its use ends it | Hide the link when the tab is hidden and after some minutes, as FS16 does for a sensitive value. The clipboard stays an accepted risk | accepted risk: the link works once and for a short time, the person who makes it needs it on the screen, and a new link ends it. The dialog drops it when it closes |

No high and no medium finding.

### Coverage (owasp.md)

- Idempotency: not found: adding a person has no key, by the approved row of the README. A lost answer sends the person to the list first. A change of a person sends the
  version, so a repeat changes nothing twice. A repeat of a link, of the end of access, and of the reset has the same effect.
- Race conditions: not found: the API decides with the version of the Account. After a role goes away, the page reads the person before the next change.
- N+1: not found: one API call per server function, besides the read of the session. The list asks nothing per row.
- Checked, not found: OWASP-A01, A02, A04, A05, A07 to A10, API1 to API6, API8, API9
- OWASP-A06: found: finding W3
- OWASP-A03: n/a: no dependency changed, so `bun audit` did not run
- API7, API10: n/a: the web server calls the own API only

### Checked, no issue

- Guards (FS01, FS12): a table test runs each function without a session (401), with the rights of the other mode (403), and with every right except the one of its own
  operation (403) for the 22 functions of the people. The three of the Group start run without a session, without rights, and with the other mode.
- Access link (FS02, FS11): the answer holds the address and the purpose, not the phone and not the end. The token sits in the fragment. The page keeps it in `useState`. Tests
  search the query cache, the mutation cache, and the address for it, and prove that nothing writes to a browser storage.
- Address of the link: it comes from `EMPLOYEE_APP_URL`, never from a request. The page shows it as text and not as a link, so nobody opens it here by a click.
- Search text (FS11): it travels in a POST and stays out of the address. A test compares both. The names of the query keys that go to other tabs hold no person.
- Company mode (BR17, AB6): the answer has no Group role and no other Company, also when the API sent more. Each refusal has one text, which names no Company.
- Own access (BR8), the system role (AB5), and a closed Account: the page offers no action. That is help only: the API refuses each one.
- Reason (BR18): the web server passes a missing reason on, because only the API knows whether a role holds a right.
- Input (FF05, FS09): ids are UUIDs, texts and lists have a maximum, a reason comes from a list. The Company mode takes a Company context only.
- Destructive actions (FF08): taking a role, the end of all access, and the reset ask first and name the person.
- Autofill (FF09): off for the name and the email of another person.
- Links of the holders (S27): a name is a link only with the read right for people in that mode.
- Title of the page: "Pengguna", not the name of the person, so the browser history holds an id only.
- Summary of the setup: names of Companies and counts, no person.
- W2: the variable refuses an origin without a bucket, a path below the bucket, a missing last slash, a wildcard, and a `;`.
