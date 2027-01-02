# Frontend Security Review: data table

Date: 2027-01-02 · Gate: `frontend-security-review` · Author: `claude:claude-opus-5-6` (builder)
Scope: `609729a..442c6a3`, `apps/hr-web`, `packages/`
Status: PASS, no finding

Entry points reviewed: 9: `searchPeopleFn`, `searchGroupPeopleFn`, `listCompaniesFn`, and the six report functions. Each guard names the operation that its
handler calls.

### Coverage (owasp.md)

- Idempotency: n/a: no record changes.
- Race conditions: n/a: no check-then-act in the web server.
- N+1: not found: each function makes one call.
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API6, API8, API9
- API7, API10: n/a: no address of a request is fetched

### Checked, no issue

- **Input (FF05).** Each function has a schema. `ids` holds at most 5 000 UUIDs, and the body limit of 64 KB refuses more than about 1 600 before that.
- **Names (FS11, FS14).** The search text and the selected ids are never in an address or a browser store. The print request goes over a `BroadcastChannel`
  with a random name. The hash of the address holds that name only. Only the own origin can read the channel.
- **Print tab (FS01, FS14).** The layout has the guard of a signed-in page and the watch of the session end. After a sign-out in another tab it shows nothing.
  The request is checked with a schema here, in the server function, and in the API.
- **Output (FS03, FD02).** React writes each cell. The CSV answer has two own headers and passes none of the API. `start.ts` adds `no-store` and `nosniff`.
- **Browser store.** `hris-table:<name>` holds column ids only. An unknown id is ignored.
- **Context (FA06, FS09).** The query keys, the selection, and the print address carry the active context. The title of the print comes from the session.
- `bun audit`: no vulnerability in 544 packages. Two drag packages left `hr-web`.
