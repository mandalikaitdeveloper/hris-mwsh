---
name: frontend-api-client
description: 'Frontend contract and BFF layer: regenerate api-client from openapi.json, <feature>.server.ts calls to the Go API, server functions, server routes, AppError mapping. Use when a screen needs API data, a DTO changed, or types are stale: "panggil endpoint X".'
---

# Frontend: Contract and BFF Layer

Rules: FA02, FA04, FA10, FA12, FD01–FD03, FD06, FF05, FS01, FS06, FS09–FS13. Read `frontend-dev-flow` first.
Working code: `../frontend-dev-flow/templates/example/` → `packages/web-core/src/` and
`apps/hr-web` in it, folder `src/features/division/`.

## 1. Regenerate the contract

```bash
bun turbo run openapi --filter=@hris/api             # writes openapi.json, commit it
bun turbo run build --filter=@hris/api-client        # writes schema.d.ts and operations.ts, never commit or edit them
```

A type error after this step is a real contract change. Fix the caller, in both apps.

## 2. Call the API in `<feature>.server.ts`

```ts
const toRow = ({ id, name, status, version, employee_count }: Division) => ({ id, name, status, version, employee_count });

export async function listDivisions(api: Api, query: DivisionSearch) {
    const page = unwrap(await api.GET("/hr/divisions", { params: { query } }));
    return { items: page.items.map(toRow), next_cursor: page.next_cursor };
}
```

- `api` comes from the guard. It holds the token, the request id, the client IP, and, for a Company, `X-Company-Id`. Never
  make a client in a module.
- `unwrap` maps the error once and throws `AppError` with status, code, field details, and the text of `ERROR_TEXT` (FU12). A new code of
  the contract fails the type check in `messages.ts`: write its text there. A better text of one feature goes to `<FEATURE>_ERRORS`.
- Return named fields. Never spread the API answer (FD02).
- Independent calls run in `Promise.all`. A call per row is a missing batch operation in the API.
- No business rule here (FA12). A value that the API does not answer is a contract change.

## 3. Open the door in `<feature>.functions.ts`

```ts
export const listDivisionsFn = createServerFn()
    .middleware([operation("GET /hr/divisions")])
    .validator(divisionInput.list)
    .handler(({ data, context }) => listDivisions(context.api, data.search));

export const createDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/divisions")])
    .validator(divisionInput.create)
    .handler(({ data, context }) => createDivision(context.api, data.body));
```

- `operation(...)` runs first: it checks the shape of `context`, then the session, then the right. The validator of the
  function runs after it. So a person without the right learns nothing about the input.
- In `hr-web` each input holds `context`: `{ kind: "company", companyId }` or `{ kind: "group" }`. It is a claim. The API
  answers 404 for a Company of somebody else (ADR 0008).
- In `employee-web` use `sessionOnly`. The input holds no person and no Company.
- A function that calls two operations lists both guards.
- `GET` puts the input into the URL. Use `method: "POST"` for each mutation, and for a read whose input can hold a name or
  an identity number (FS11).
- An S11 mutation has `idempotencyKey: z.uuid()` in its input and sends it as the header `Idempotency-Key` (FS10).
- A function without a guard needs the comment `// public: <reason>` directly above it (verify 6q).
- Names: `list<Feature>Fn`, `get<Feature>Fn`, `create<Feature>Fn`, `update<Feature>Fn`, `<action><Feature>Fn`.

## 4. Server route: the exception (FA10)

A stream or a file by link cannot use a server function. It is a server route in `src/app/bff.*`, and it calls the same check
itself, first. `requireOperation(name, context)` sits next to `operation(...)` in `src/server/operation.ts`. In
`employee-web` it is `requireSession()`.

```ts
// src/app/bff.c.$companyId.divisions.$divisionId.ts
const ids = z.object({ companyId: z.uuid(), divisionId: z.uuid() });

export const Route = createFileRoute("/bff/c/$companyId/divisions/$divisionId")({
    server: {
        handlers: {
            GET: async ({ request, params }) => {
                const parsed = ids.safeParse(params);
                if (!parsed.success) return new Response(null, { status: 404 });
                const { companyId, divisionId } = parsed.data;
                const { api } = await requireOperation("GET /hr/divisions/{id}", company(companyId));
                const { response } = await api.GET("/hr/divisions/{id}", {
                    params: { path: { id: divisionId } },
                    parseAs: "stream",
                    signal: request.signal,
                });
                return new Response(response.body, {
                    status: response.status,
                    headers: { "Content-Type": "application/json" },
                });
            },
        },
    },
});
```

- It returns `{ api, token, actor, requestId }`. A stream uses the `token` with its own `fetch`: the client of `api` stops
  after 35 seconds. Recipe: `live-updates`.
- A failed check throws `AppError`. Start answers with its status and a neutral body.
- Copy only the headers that the browser needs. Never pass all headers of the API on.
- A GET route is not covered by the CSRF check, so it never changes data.
- A download that starts with a click on the screen can stay a server function that returns a `Response` (`export-csv`).

## 5. Check

- [ ] The guard names each operation that the function calls.
- [ ] Tests: no session, no right, mapped 404, 409, 422, and 500, and the number of API calls.
- [ ] No token, cookie, or unused field in the answer.
- [ ] `bun turbo run build` passes: no server file in the browser code.
