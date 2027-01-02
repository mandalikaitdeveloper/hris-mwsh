---
name: frontend-security-review
description: 'Frontend security gate before commit: guard on every server function, data sent to the browser, session cookie, XSS, safeRedirect, CSRF, CSP, error leaks, Company context, service worker cache. Use when a feature or server function is done, or for "aman tidak?", "cek XSS".'
---

# Frontend Security Review (Gate)

**Fixed gate:** run it, record the findings, give each a disposition, and fix the accepted ones test-first. It does not wait
for the user. It stops only for a flow §5 blocker.

Rules: FS01–FS16, FF09, FA02, FA04, FA07, FA10–FA14, FD02, FD10, FF05, FF07, FF08 (`frontend-dev-flow/references/rules.md`). The Go
API is the authorization boundary. This gate covers the web server and the browser. Anyone can call a server function or a
server route with any input.

## Scope

List every server entry point that the change touches. Then read each chain: guard → validator → handler →
`<feature>.server.ts` → returned fields.

```bash
grep -rnE 'createServerFn\(|handlers:' apps/<app>/src
```

## Checklist

**Authorization (FS01, FS12)**
- [ ] Each server function has `operation(...)` or `sessionOnly`, and it names the operation that the handler calls.
- [ ] Each server route calls `requireOperation(...)` or `requireSession()` before other work. It exists only for a stream, a
      file, or a health check (FA10).
- [ ] Each `// public:` comment is true. Public today: the steps of a sign-in, the access link, the change between the apps, sign-out, the current session, the name
      and the icons of the deployment, the manifest, the width of the sidebar, and health.
- [ ] No development bypass, fake actor, or environment flag creates a session.

**Active context (FS09, S09)**
- [ ] `hr-web`: the context comes from the URL, goes to the API as `X-Company-Id`, and is in the query key.
- [ ] A Company of somebody else gives the not-found page. No text says that it exists (DS-HR06).
- [ ] A Group action names its Companies and calls a Group operation, never a loop over Company operations.
- [ ] `employee-web`: no input holds a person or a Company.

**Input (FF05, FS09)**
- [ ] Each server function with an input has a `.validator(schema)`. Ids use `z.uuid()`. Texts and arrays have a maximum.
- [ ] No status, balance, total, owner, or permission comes from the client. Client time, location, and photo are claims.
- [ ] No GET changes data.

**Data to the browser (FD02, FA07)**
- [ ] The answer names its fields. No token, cookie, or raw API answer in a result, in loader data, or in the router context.
- [ ] A sensitive field (identity number, salary, bank account, health) is there only when this screen needs it, masked by the API.
      Its full value comes only from its own POST operation and never enters the query cache (FS16).
- [ ] No request or user data in a module (grep 6o). The `QueryClient` is made in `getRouter()`.
- [ ] A tab message holds the account id and query keys only. An SSE event holds a kind and an id only.
- [ ] Sign-in, sign-out, session end, and account change clear the client data (FS14).

**Session and origin (FS02, FS07)**
- [ ] `__Host-` cookie of this app, httpOnly, Secure, SameSite=Lax, path `/`, finite lifetime, one file writes it.
- [ ] `src/start.ts` holds `createCsrfMiddleware` (grep 6u). A cross-site POST gets 403.
- [ ] No token in browser storage or a URL (grep 6f).

**Content and redirects (FS03, FS04, FS08)**
- [ ] No `dangerouslySetInnerHTML` (grep 6m).
- [ ] `href` and `src` from data allow `https:` only. React does not stop every dangerous address.
- [ ] Every redirect target passes `safeRedirect`.
- [ ] The CSP keeps the nonce, has no `unsafe-eval` and no `unsafe-inline` for scripts, and has `frame-ancestors 'none'`. A new
      origin has a reason. `Permissions-Policy` allows only the device features that a decision covers.
- [ ] A worker file answers with its own CSP. A worker does not take the policy of the page (L011).

**Errors and logs (FS06, FS11)**
- [ ] The user sees a known text or the generic text. No stack, SQL, or text of the API.
- [ ] No name, email, identity number, salary, or token in a log or a URL. A GET server function has its input in the URL.
- [ ] An error or speed report holds only the fields of FS15.
- [ ] `verify-bundle.ts` finds no server variable and no source map in the public files. No `VITE_` variable holds a secret. New variables are in the `.env.example` of the app.

**Integrity (FS10, backend S10–S11)**
- [ ] Each S11 mutation sends one `Idempotency-Key` per opened form. A disabled button is not a guard.
- [ ] No business rule lives in the web app (FA12). A value that the browser computes is display only.
- [ ] An export comes from the API with its own right, not from cached rows.

**PWA, `employee-web` (FA13, FA14, FS14)**
- [ ] The service worker stores the build list and `offline.html` only (grep 6t).
- [ ] After a signed-in run, every cache holds only those files.
- [ ] `offline.html` holds no data. No browser store holds personal data.

**Uploads and packages**
- [ ] The web server limits the body size before it reads the file. The API checks the type by its first bytes.
- [ ] A client file name is never a storage key.
- [ ] `bun audit` shows no high or critical advisory. A new package does not repeat an existing one.

## Report

```markdown
## Frontend Security Review — <change>
Entry points reviewed: N (server function or route → operation)
### 🔴 Must fix
1. **<file>:<line> — <issue> (FS01)** Risk: <what another person can do>. Fix: <change>.
### 🟡 Should fix
### Coverage: the report block of `backend-dev-flow/references/rules/owasp.md`, by exception
### ✅ Checked, no issue
```

Write the evidence to `docs/reviews/<date>-<topic>-fe-security.md`. Then continue with the fixes and the code review. Under
the `orchestrator`, a worker ends with `Outcome: checkpoint`.
