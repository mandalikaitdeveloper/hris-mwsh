---
name: frontend-auth
description: 'Frontend session of hr-web and employee-web: session cookie, src/server/session.ts, guards operation and sessionOnly, layout guard, sign-in, sign-out, session end, safeRedirect, CSRF, CSP headers. Use for login, logout, cookie, or start.ts work. For permission checks use rbac.'
---

# Frontend: Session

Rules: FA07, FA09, FD05, FD10, FS01, FS02, FS04, FS07, FS08, FS11, FS14. Decisions: ADR 0005, 0010. Permission checks: `rbac`.
Working code: `../frontend-dev-flow/templates/example/apps/hr-web/src/` → `server/`, `start.ts`, `features/session/`.

**Built in both apps.** Read `docs/modules/auth/ui.md`, `flow.md`, and ADR 0022, 0023 first. HR: 12 hours, 30 minutes idle, a second factor. Employee: 30 days idle,
`expires_at` is null. The code: `src/server/session.ts`, `src/features/session/`, and in `packages/web-core` `end-session.ts`, `session-watch.ts`, `tab-sync.ts`.

## Two apps, two sessions

| App | Cookie | Audience | Token works on |
|---|---|---|---|
| `apps/hr-web` | `__Host-hris-hr-session` | `hr` | `/hr/*` |
| `apps/employee-web` | `__Host-hris-employee-session` | `employee` | `/me/*` |

- One Account can sign in to both. A sign-out ends the session of one app.
- Attributes: `httpOnly`, `secure`, `sameSite: "lax"`, `path: "/"`, no `domain`, and the expiry that the API returns.
- Only `src/server/session.ts` of the app reads or writes the cookie. `packages/web-core` gets the parts it needs from the app
  and knows no cookie name.
- Two apps on `localhost` share one cookie jar: a port does not separate cookies. The names differ, so they do not collide.

## Request

`src/start.ts` sets the chain. `requestMiddleware`, in this order:

1. `requestScope`: the request id for the logs of both servers.
2. `securityHeaders`: CSP with a new nonce, `nosniff`, `no-referrer`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`,
   `X-App-Build` (FA15), and `Cache-Control: no-store`. HSTS belongs to the proxy (ADR 0004).
3. `createCsrfMiddleware` of TanStack Start for server functions and for every method except GET and HEAD. Start adds this check
   by itself only while no `start.ts` exists. It compares `Sec-Fetch-Site`, then `Origin`, then `Referer`.

`functionMiddleware`: `errorBoundary`. `serverFns.fetch`: `createServerFnFetch(appBuild)`. `serializationAdapters`: `appErrorAdapter`.

- `getRouter()` passes the nonce as `ssr: { nonce }`. Zod runs with `z.config({ jitless: true })`, because the CSP has no
  `unsafe-eval`.
- The client IP comes from `getRequestIP()`. Behind a proxy it needs `{ xForwardedFor: true }`, and that is safe only when the
  proxy overwrites the header (`docs/conventions/operations.md`). The API trusts the address only with the secret of the
  web server (S15).
- The API reads the session on each request. The web server caches no session between two requests.

## Guards

| Place | Check | Kind |
|---|---|---|
| server function | `operation(...)`, `sessionOnly` | security |
| server route | `requireOperation(...)`, `requireSession()` | security |
| `beforeLoad` of `(app)/route.tsx` | no session → `/login?redirect=<page>` | UX |
| a page | the operation that fills it, else the no-permission page | UX |
| a button or menu item | `can(rights, operation)` | UX |

Anyone can call a server function without the page. So only the first two rows protect data, and the API checks again.

`src/server/operation.ts` of `employee-web`:

```ts
const session = createServerOnlyFn(() => ({ apiFor, readActor, readToken }));

export const { sessionOnly } = createGuards<MeOperation>(session);
export const requireSession = createServerOnlyFn(() =>
    authorize(session(), { requestId: getGlobalStartContext()?.requestId ?? crypto.randomUUID() }),
);
```

## Sign-in, sign-out, session end

- **Sign-in** is a public POST server function. It sends the audience and the client IP, writes the cookie, and returns no
  token. All failures show one text, so nobody learns which email exists.
- After the sign-in, clear the query cache. The target goes through `safeRedirect` (FS04). It checks its own result again,
  because the URL parser turns `/.//evil.test` into another site.
- **Sign-out** is public too: a dead session must also sign out. It clears the cookie in a `finally`, tells the other tabs, and
  opens `/login` with a full page load, so nothing of the person stays in memory (FS14).
- **Session end:** the first 401 of any query or mutation clears the cache and opens
  `/login?reason=ended&redirect=<page>`. `createQueryClient` does this in one place. A draft is lost there, so the
  app warns 2 minutes before the end (ADR 0019, `reliability.md` of `frontend-dev-flow`). A background read must not keep an idle session alive.
- **Another account in a second tab:** the tab channel loads the open tabs again (FD10).
- `currentSessionFn` returns the name, the rights, the Companies, and both ends with the clock of the server (ADR 0019). Never the token or the email of another
  person. The watch of the end reads it with the background mark, so it never moves the idle end (S31).
- One name of the tab channel per app, one constant. Two names once hid a new sign-in from the open tabs.
- A new way into an app ends the older session of the browser first, and only after the new one is proven (AB16).

## Check

- [ ] Each new server function has a test without a session, and one without the right (FQ04).
- [ ] The cookie test reads the attributes from the real `Set-Cookie` header.
- [ ] A session of the other app does not open this one.
- [ ] A request with `Sec-Fetch-Site: cross-site` gets 403.
- [ ] After the sign-out, back shows no private page.
