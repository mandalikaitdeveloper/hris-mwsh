---
name: frontend-verify
description: 'Required gate before you call frontend work done: api-client regeneration, ESLint and Prettier, tsc, Vitest, build, canonical greps, bun audit, for both web apps; report results as they came out. Use before "done", "selesai", a push, or a PR, and for "CI lolos?".'
---

# Frontend Quality Gate

"Done" is valid only with output from commands run in this session.

## Bounded verification

- While you work: only the tests of the feature (`frontend-testing` → Commands).
- At the end: the full gate below, once, on the final code, in `branch-finish` or O7.
- After a small fix: rerun the steps whose inputs changed. Name the evidence that you reuse.
- A change in `packages/ui`, `packages/web-core`, or `packages/api-client` runs the checks of both apps.
- Documentation-only or skill-only changes: no build and no app tests. Run the checks of
  `AGENTS.md` → Definition of done (docs, skills, scripts).

## Full gate

Run it from the repo root. Stop at the first failure and fix it.

```bash
# 0. Contract, when openapi.json changed (FD01)
bun turbo run build --filter=@hris/api-client

# 1. Lint and format, one run from the root 
bun run lint:web

# 2. Build, types, tests of the packages and both web apps
bun turbo run check test build --filter=./packages/* --filter=./apps/*-web

# 3. Canonical greps: both web apps, packages/ui, packages/web-core
bun .agents/skills/frontend-verify/scripts/verify-greps.ts

# 3b. The build: size per route, server variables, source maps
bun .agents/skills/frontend-verify/scripts/verify-bundle.ts

# 4. Dependencies, when package.json or bun.lock changed
bun audit

# 5. Repo scripts, when a file under scripts/ or a skill's scripts/ changed
bun test scripts ./.agents/skills
```

- `tsc` needs `src/routeTree.gen.ts`, which the build and the development server write. On a clean checkout the build runs
  first. The first web app sets this order in `turbo.json`.
- While no app exists, steps 3 and 3b print that there is nothing to check. Report it as skipped, not as passed.
- When the example app or a frontend library version changed, prove the example again: `frontend-dev-flow` §5.

## What each step proves

| Step | Proves |
|---|---|
| `lint:web` (Prettier, ESLint) | FT01 no `any`, FT04 rules of hooks, FT08 keys, FU05 accessible markup, FA06 complete query keys (`@tanstack/eslint-plugin-query`), unused code |
| `check` (`tsc --noEmit`) | types, contract drift (FF02, FU07), wrong route or operation names |
| `test` | the projects `server` and `ui` |
| `build` | no server file in the browser code (FA02, FA04) |

`typescript-eslint` needs the API of TypeScript below 6.1. So the lint tool chain carries TypeScript 6, and the apps use
TypeScript 7 (`AGENTS.md` → Stack).

| Grep | Finds | Rule |
|---|---|---|
| 6a, 6b, 6k | palette classes, color literals, opacity on a text color | FU02, DS-C01, DS-C02, DS-C10 |
| 6c | native controls, `alert()`, `title=` outside `packages/ui` | FU01, DS-N01, DS-N02 |
| 6d | deprecated TanStack Query methods | FD05 |
| 6e | `fetch`, `openapi-fetch`, `process.env` outside server code | FA02, FS13 |
| 6f | a token in browser storage, `document.cookie` | FS02 |
| 6g, 6h | radius, px sizes, `bg-black`; text below 11px, in `employee-web` 12px | DS-S01, DS-C06, DS-T04 |
| 6i, 6j | a component outside `components/`; an import cycle between features | FA01, FA03 |
| 6l | an effect that reads data | FT05 |
| 6m | raw HTML | FS03 |
| 6n | an error or warning toast | DS-M01 |
| 6o | state in a module | FA07 |
| 6p | a permission key by hand | FS12 |
| 6q, 6r | a server function or server route without its guard | FS01, FA10 |
| 6s | `../../`, an import of another app | FA05, FA11 |
| 6t | a service worker that stores an answer or skips the waiting | FA13, FA14 |
| 6u | a `start.ts` without the CSRF check | FS07 |
| 6v | English stock text, "OK", "Ya", "tidak valid", "berhasil" in a toast | DS-W01 to DS-W06, FU08 |
| 6w | `error.message` on the screen | FU12, FS06 |
| 6x | a sentence or toast text in a component | FU11 |
| 6y | a part of `@hris/ui/table` in an app | FU01 |

`--root <dir>` scans a scratch folder. A grep cannot see a value built at runtime: that stays a review check. Playwright is not
part of this gate; it runs in the UAT phase (`docs/testing/browser-ui.md`).

## Fixing a failure

| Fails at | Fix |
|---|---|
| `satisfies` in a schema | update the schema to the new DTO; never loosen the type |
| ESLint | fix the cause; a needed exception carries `-- reason: ...` |
| `labels.ts` misses a key | add the Indonesian label |
| build: "Import denied in client environment" | use the server import only inside `.handler()`, `.server()`, or `createServerOnlyFn` |
| grep 6a, 6b, 6k | a semantic token; add a new color to `docs/DESIGN.md` and `styles.css` first |
| grep 6c | the component of `packages/ui` |
| grep 6j | move the shared part to the feature that both use, or to a package |
| grep 6o | the router context, a React context, or a value made per request |
| grep 6x | move the text to `<feature>.labels.ts`; never drop its period to pass |
| grep 6y | `DataTable`, with `form="plain"` for a small fixed table |
| `verify-bundle` | load the heavy part later (`performance.md`); remove a server value from browser code |
| grep 6q | `operation(...)`, `sessionOnly`, or a true `// public: <reason>` |
| `bun audit` | update the package; when no fix exists, tell the user and record the risk |

Never fix the gate with `@ts-ignore`, a lint exception without a reason, `.skip`, `.only`, a removed assertion, or a narrower
grep (FT01, FQ05).

## Report

```
Frontend verification (hr-web, employee-web, packages):
- contract ⏭️ skipped, openapi.json unchanged
- lint:web ✅   check ✅   test ✅ (<n> server, <n> ui)   build ✅
- greps 6a–6y ✅ no hit   bundle ✅ <largest route> KB of <budget> KB
- bun audit ⏭️ skipped, no dependency change
```

Copy counts from the real output. A step that failed or could not run goes in the first line.
