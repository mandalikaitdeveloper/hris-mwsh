# Plan checks — greps before the plan commit

Load this file before `feature-plan` step 3. Run the checks again at step 6. Each check finds a caller, a test, or a
file that needs an owner row. Give each hit a task. Skip a check whose code does not exist yet.

## Ownership and callers

- Compare each file of one ownership row with the folder rows of the other tracks. Two rows never share a path.
- Before a task renames a label or removes a symbol, grep the code, tests, e2e specs, and docs outside the module.
- Before a task changes a function signature or adds a prop, run `codegraph callers <symbol>`. Give the caller files to
  the same track.
- Before a task moves or deletes code, list every caller file, jobs and tests included.
- Before you list a component file, check that the component has a caller.
- Before a task changes `packages/ui` or `packages/web-core`, list the callers in both `apps/hr-web` and
  `apps/employee-web`. One track owns the package change.
- Before a task hooks a side effect onto a write, grep that write in the whole repo. List every call site.
- Two route files that link to each other: one first task creates both as loadable shells, because route types need
  both.

## Contract

- Before a task makes a DTO field required or not null, list every caller and every hand-written fixture of that DTO.
- Before a task adds an enum value or a permission key, list every exhaustive `switch`, `Record`, and label map over it.
- Before a task changes what an endpoint accepts or returns, grep both web apps and the tests for its path.
- After the first release of a native app, a `/me/*` change is additive only (H06).
- Remove a shared field only after both tracks merge. Give the removal its own task.

## Database

- Before a task adds a constraint, grep its columns in the queries, the seed, and the test fixtures.
- Before a task adds a foreign key, grep the deletes of the referenced table in the code and the tests.
- Before a task adds a value to a text column, read the `CHECK` constraints on it in `apps/api/migrations/`.
- A new table with `company_id` has its policy, grants, and `company_id`-first unique indexes in the same task (D16).
- A change of `queries.sql` lists the generated `internal/store/` files in the same task.
- When a task adds a cap to a create path, list every test that creates past it.

## Tests

- Each `ACn`, each `BRn`, and each abuse case maps to a named test that can fail.
- Each `ACn` of a screen maps to a check of the rendered value. An API test alone does not prove the screen.
- Plan one lock test per check that runs after a lock, and one per idempotency scope (T07, T08).
- When a rework removes a test, list the rule it proved and name its new test.
- Give each "no match" grep in a `Verification` a positive control: a missing tool also prints nothing.
- Never put a pipe character in a task cell: it breaks the table. Use `rg -e a -e b`.
