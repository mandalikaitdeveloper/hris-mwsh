# RBAC: web apps

A web app never names a key (FS12). It names the operation that it calls. The key comes from the contract, so it cannot
differ from the API. The guards and `can` exist in `packages/web-core`.

## The typed map

The build of `packages/api-client` reads `x-permission` and `x-reference` from `openapi.json` and writes `operations.ts`:

```ts
export const operations = {
  "GET /hr/employees": { permission: "employee:read" },
  "GET /hr/divisions/options": { reference: "division" },
  "GET /me/profile": { session: true },
} as const;
export type Operation = keyof typeof operations;
```

- The build stops for an operation without a gate. A wrong path does not compile. The file is generated (FD01).
- `packages/web-core` holds `can(rights, operation)` and the factory of the `operation(...)` middleware. It knows no app.
- `rights` come from the session answer of the API: the keys and the open references for the active context. The web app does
  not work out a reference from a key itself.
- `hr-web` accepts only `/hr/*` operations in its types, and `employee-web` only `/me/*`.

## Server functions

```ts
export const listEmployeesFn = createServerFn({ method: "POST" })
  .middleware([operation("GET /hr/employees")])
  .validator(EmployeeListInput)
  .handler(({ data, context }) => listEmployees(context, data));
```

- `operation(...)` from `src/server/operation.ts` checks the session, then the right. Without a session the user goes to the
  sign-in page. Without the right the call fails with 403.
- In `hr-web` the input holds `companyId`, which the function sends as `X-Company-Id`. The API decides whether it is allowed.
- In `employee-web` every function uses `sessionOnly`. It has no Company and no employee id in its input.
- A function that calls two operations lists both.
- A server route (file, stream) has no function middleware. It calls `requireOperation(...)`, the same check, first.

## Pages and buttons

- The route guard checks the operation that fills the page, and shows the no-permission page. This is UX only (FS01).
- `can(rights, "POST /hr/employees")` hides an action. The sidebar and the menu search use the same function.
- A link to the page of B shows only with `can(rights, "GET /hr/divisions/{id}")`. Without it, the name is plain text.
- After a switch of the Company the rights are read again: a person can have other rights there. The query key of the rights
  holds the context (FA06).
- The no-permission text says who can help, and never names a key: "Anda tidak memiliki akses ke halaman ini. Hubungi HR
  perusahaan Anda jika membutuhkannya."
- A form never says "ask for the read right of B". When a choice does not load, the reference is missing in the registry.

## The choice

One combobox in `packages/ui` serves every reference. It takes `search(q)` and `resolve(ids)`.

- It loads the first 20 on open and searches 300ms after typing.
- It keeps the id. The label of a stored choice comes from the record, also when it is inactive now.
- `resolve` is for an id in the URL. When it finds nothing, show "Pilihan ini tidak tersedia lagi." and offer "Hapus Pilihan".
- States: loading, no match, and failed with "Coba Lagi".
- The query key starts with the context, then `"options"`, the reference, and `q`. A change of B invalidates its options.

## Tests

- [ ] Each server function: without a session, and with an actor that lacks the right (FQ04).
- [ ] The form with an actor that holds only the keys of the task: every choice loads.
- [ ] A hidden action still fails when it is called by hand.
- [ ] After a switch to a Company with fewer rights, the actions disappear.
