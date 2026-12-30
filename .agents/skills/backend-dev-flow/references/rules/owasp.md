# OWASP Coverage

Every security review (`backend-security-review`, `frontend-security-review`) and every CODE review
(`.agents/prompt-review.md`) reports each row below as **found** (with findings), **not found** (with what you checked),
or **n/a** (with the reason, for example "no operation of this kind yet"). Never drop a row. This file owns the mapping.

For a detail that a row does not settle, use OWASP ASVS 5.0 level 2 (<https://github.com/OWASP/ASVS/tree/master/5.0>).

Sources: [OWASP Top 10:2025](https://owasp.org/Top10/2025/) and
[OWASP API Security Top 10:2023](https://owasp.org/API-Security/editions/2023/en/0x11-t10/). The prefix `OWASP-` keeps these
numbers apart from our own rule IDs.

## Integrity classes (always first)

| Class | Rules | Check |
|---|---|---|
| Idempotency | S11, T08, FS10 | A POST that moves a balance or money, posts a document, or sends something takes `Idempotency-Key`; tests for repeat, other body, and parallel calls exist; an operation without a key has an approved exception row |
| Race conditions | D08, D12–D14, T07 | One conditional statement, or a locked check in one transaction, backed by a constraint; a test with at least 10 parallel calls |
| N+1 | D09, T09, FD06, FQ07 | No query or API call per row; tests of the statement and call count |

## OWASP Top 10:2025 (web application)

| OWASP | Rules in this repo | Check |
|---|---|---|
| OWASP-A01 Broken Access Control (includes SSRF) | S01, S05, S09, S14, S20, S21, FS01, FS04 | Each operation declares its access; Company and owner checks; one audience per group; no fetch of a user URL |
| OWASP-A02 Security Misconfiguration | S06, S07, S24, FS07, FS08 | Body limits, no CORS, headers and CSP, no docs or debug route |
| OWASP-A03 Software Supply Chain Failures | S08, G15, `frontend-verify` (`bun audit`) | `govulncheck`, `bun audit`, no fork through `replace`, pinned tools |
| OWASP-A04 Cryptographic Failures | S04, S25, S29, FS02 | Secrets from the environment; Argon2id; hashed tokens; `__Host-` cookies; TLS at the proxy |
| OWASP-A05 Injection | D04, D05, S18, S26, FS03 | Bound values; sort whitelist; escaped CSV cells; `slog` attributes; no raw HTML |
| OWASP-A06 Insecure Design | T11, S10, S12–S14 | Abuse-case walk done; values computed on the server; limits; separation of duties |
| OWASP-A07 Authentication Failures | S15, S20, S25, FS02 | Rate limit; audience; revocable sessions; equal answers for unknown accounts |
| OWASP-A08 Software or Data Integrity Failures | S02, S13, S16, S17, J02 | Audit in the transaction; append-only log; posted records never change; verified callbacks |
| OWASP-A09 Security Logging and Alerting Failures | S02, S03, S26, S30, `docs/conventions/operations.md` | Audit for each mutation; no secret or personal value in a log; request id |
| OWASP-A10 Mishandling of Exceptional Conditions | G01, G06, E01–E04, FS06 | No ignored error; closed by default; fixed texts; the recover layer is on |

## OWASP API Security Top 10:2023

| OWASP | Rules in this repo | Check |
|---|---|---|
| API1 Broken Object Level Authorization | S05, S09, D16, T10 | An id of another Company or a colleague → 404 |
| API2 Broken Authentication | S15, S20, S25 | As OWASP-A07 |
| API3 Broken Object Property Level Authorization | H02, H04, S10, S29, FD02, FS09 | Unknown fields refused; separate DTOs for `/hr` and `/me`; no owner or status from the client |
| API4 Unrestricted Resource Consumption | S06, S15, S18, S22, D10, H09, C01, C09 | Body, page, list, and text limits; `statement_timeout`; request timeout; limits on costly calls |
| API5 Broken Function Level Authorization | S01, S14, S20 | A key per task; an employee session never opens `/hr/*` |
| API6 Unrestricted Access to Sensitive Business Flows | S14, S15, T11 | A limit or a second person for flows that a script can abuse. Client time, place, and photo are claims |
| API7 Server Side Request Forgery | S21 | Allowlist, check of the resolved address, no redirect |
| API8 Security Misconfiguration | As OWASP-A02 | As OWASP-A02 |
| API9 Improper Inventory Management | S24, H07 | Every route in `openapi.json`; old `/me/*` operations of native apps are listed with their end |
| API10 Unsafe Consumption of APIs | S23, S16, C04 | Typed, checked, limited, and timed answers of other systems |

## Report block

Check every row on every review. Report by exception. The three integrity classes always get their own line. The OWASP
rows share one `Checked, not found:` line. Add a line only for an item that is found or n/a. A found item is also a finding
with its severity.

```markdown
### Coverage (owasp.md)
- Idempotency: <found: … | not found: checked … | n/a: …>
- Race conditions: <…>
- N+1: <…>
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10 <list any item that is not in this group>
- <item>: <found: finding F<n> | n/a: reason>   (one line per exception; none when all clear)
```
