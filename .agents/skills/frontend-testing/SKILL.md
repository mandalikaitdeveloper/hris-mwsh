---
name: frontend-testing
description: 'Write, fix, and run frontend tests: Vitest project server (server functions, schemas, keys), Vitest project ui (React components), Orca browser or Playwright for UAT. Use for any frontend logic change (test-first), a frontend bug, red or flaky tests: "tambah test", "vitest error".'
---

# Frontend: Tests

Rules: FQ01–FQ07. Policy: `docs/conventions/testing-policy.md`.
Working code: `../frontend-dev-flow/templates/example/apps/hr-web/` → `vitest.config.ts`, `test/`, and the `*.vitest.ts`
files in `src/features/` (in an app they are named `*.test.ts`).

| What | Project | File |
|---|---|---|
| Server functions, server code, schemas, keys, helpers | `server` (Node environment) | `*.test.ts` |
| Components with behavior risk | `ui` (happy-dom, Testing Library) | `*.test.tsx` |
| A complete flow on the real stack | The live Orca browser, else Playwright, in the UAT phase (FQ06) | `docs/testing/browser-ui.md` |

A test sits next to its source. Write it first and watch it fail for the right reason.

## Commands

```bash
bun run --cwd apps/hr-web test src/features/division                    # one feature
bun run --cwd apps/hr-web test --project server src/features/division   # logic only
bun turbo run test --filter=./packages/* --filter=./apps/*-web          # full, only in the gate
```

The script `test` is `bunx --bun vitest run`: Vitest then runs on Bun, not on an old Node of the machine.

## Setup facts (tested with Vitest 5.1)

- The project `server` loads the plugin `tanstackStart(...)`. It compiles the server functions, so a test calls the real one
  with all its middleware.
- That project sets `fsModuleCache: false`. With the cache, the second run skips the plugin, and every call fails with
  "Invalid server function ID".
- `test/request.ts` runs a call inside a real Start request with a cookie. It uses `runWithStartContext` of
  `@tanstack/start-storage-context`. That is an internal package of Start: pin its version, and check it on each update.
- A test file that serves the whole app calls `loadServerFirst()` of `test/server.ts`. Start loads the route tree on the first
  request, so without it the first test passes its 5 second limit on a busy computer.
- The CSRF check and the security headers belong to the HTTP layer. This helper does not run them. Check them in the browser
  run or with one request to the built server.

## Server tests

```ts
const { value, error } = await inRequest(() => listDivisionsFn({ data: { context, search } }));
```

Only `fetch` is a fake (FQ03): `mockApi()` answers like the API and records each call. Each server function has these cases:

1. no session → 401, and zero API calls;
2. a session without the right → 403, and no call besides the session read. Not for `sessionOnly`;
3. success → the exact returned fields, the exact number of calls, and in `hr-web` the header `X-Company-Id` (FQ07);
4. API 404, 409, 422, and 500 → the mapped `AppError`, and no text of the API on a 500;
5. an S11 mutation → the `Idempotency-Key` arrives, and a retry sends the same one.

`describe.each` runs the cases 1 and 2 over all functions of a feature. A new function joins that list first.

## Component tests

- The boundary is the server function: `vi.mock("../division.functions")`. The query client, the form, and Zod are real.
- Find by role and name: `screen.findByRole("button", { name: "Simpan" })`. Act with `userEvent`.
- Test what the user sees: a hidden action, an error that keeps the input, the focus, Escape, a double click, a lost answer.
- happy-dom has no layout and does not check colors. Overflow, sticky headers, and contrast need a browser.
- No snapshot, no class assertion, and no fixed wait. Presentation alone needs a browser look, not a test.

## What each layer proves

| Risk | Test |
|---|---|
| Guard, mapped errors, number of calls | project `server` |
| Contract drift | `check`: `satisfies` on schemas, labels, and `ERROR_TEXT`. The fake API uses the generated types, so a changed DTO breaks it too |
| Texts of an error | `errorText` and `fieldText` in `packages/web-core`; the feature tests only its own `<FEATURE>_ERRORS` |
| Time and money | the formatters with a moment close to midnight in the three zones |
| Name, role, focus, keyboard of a component | project `ui`, with `getByRole` and `userEvent.keyboard` |
| Contrast, zoom, overflow, focus that is covered | the browser run with axe. axe finds only a part, so also use the keyboard |

## Service worker

Vitest cannot run it. The checks of `docs/testing/browser-ui.md` → PWA checks run in Chromium on a production build.

## Flaky or red

Find the cause (`bug-fix`). Do not raise a timeout, add a retry, or skip. Usual causes: a missing `await` before `findBy...`,
state shared by a module, a real clock (`vi.useFakeTimers`), a date near midnight, or a query client that two tests share.

Prove a new guard test: remove the guard once, and see the test fail.
