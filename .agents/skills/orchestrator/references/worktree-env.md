# Worktree environment

The one owner of the setup of a new worktree. `start-feature`, `feature-plan`, `feature-execute` §2, `orchestrator`,
and `transports.md` §1 point here. A `docs` job that runs no build and no test skips it. The limits are in
`docs/ai-development-flow.md` §6.4.

The apps are planned. The first job of each app checks the file names and commands below and corrects them.

## Steps

1. **Dependencies.** Run `bun install --frozen-lockfile` when `node_modules/` is missing. It is on the `ask` list, so
   the controlling session runs it, not a headless worker. Go downloads its modules by itself, and its build cache is
   safe to share.
2. **Env files.** A new worktree has none, because they are gitignored. Copy them from the main checkout, then replace
   the values of step 3. Never print a value: read the host and the database name only.
3. **Own values per worktree.** Record them in the plan as `Environment per track`.

   | Resource | Value | Check first |
   |---|---|---|
   | `DATABASE_URL` | Database `hris_core_<topic>`, or `hris_core_<topic>_<track>` for a pipeline track. Use `_` instead of `-` | The host is local, and the name starts with `hris_core_` |
   | `REDIS_URL` | One free index | `redis-cli -n <n> dbsize` prints 0, and `redis-cli client list` shows no use |
   | API port | Not 3200 | `lsof -iTCP:<port> -sTCP:LISTEN` prints nothing |
   | `hr-web` port | Not 3201 | same |
   | `employee-web` port | Not 3202 | same |

   The main checkout uses index 6 and the ports 3200, 3201, and 3202. Tests use index 7. Never flush a shared index.
4. **Database.** Run `createdb <name>` (it asks). Migrate that database only (`backend-database`). The tests create
   their own `hris_core_test_*` databases, so an `fe` track that runs only Vitest needs no database.
5. **Generated client.** `packages/api-client` is gitignored output. Run
   `bun turbo run build --filter=@hris/api-client` before the first frontend type check. Run it again after each change
   of `openapi.json`.
6. **Code index.** Run `codegraph init` once.

## Traps

- An exported `DATABASE_URL` or `REDIS_URL` in the shell can win over the env file. For a `cli` worker, put
  `env DATABASE_URL=<track db> REDIS_URL=<track redis>` directly before the agent binary, after `cd "$WT" &&`.
- Under Orca, the worker reads the env files of the worktree. Check that `env | grep -cE '^(DATABASE|REDIS)_URL='`
  prints 0 in its terminal.
- Cookies ignore the port, so two worktrees on `localhost` share one cookie jar. Serve each on
  `http://<topic>.localhost:<port>`.
- A service worker of `employee-web` belongs to one origin. Use a separate origin per worktree, or an old worker can
  answer for another build.
- One session at a time runs a suite against one test Redis index.

## Clean up

`branch-finish` §7 removes the worktrees, then drops their `hris_core_<topic>*` databases (`dropdb` asks).
