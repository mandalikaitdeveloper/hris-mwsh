# Browser and UI Verification

Use this recipe for a change to a route, component, form, table, dialog, permission visibility, or responsive behavior.
The rules come from `docs/DESIGN.md` and the skills `frontend-design` and `frontend-ui`. `<app>` is `hr-web` or
`employee-web` (ADR 0005).

## Browser runs (FQ06)

This section owns the browser run rule. Skills point here.

The harness decides the browser (flow §2.0a). One run uses one browser.

| Harness | Browser for a visual check, 7a, and 7b |
|---|---|
| `orca` with a desktop | The **live Orca browser**. It replaces Playwright, and the user can watch |
| `cli`, CI, or Orca without a desktop | **Playwright** (default): the test runner for 7a, the Playwright MCP tools for 7b |

Under `orca`, use Playwright only for what the Orca browser cannot do: a second browser engine, a video, or many isolated
sessions at the same time. Name the reason in the report. A failing Orca command is not a reason: read its error first.

Run without asking. This covers a visual check, the UAT phase, and E2E against a throwaway `_uat_` database. Two cases still
ask:

- **E2E that writes to another database:** ask once, before the run, with the scope of its writes:
  `E2E ini menulis ke database <name>: <cases>. Lanjut?` with "Ya" and "Tidak". A missing or unclear answer means skip.
  Record `Browser verification: skipped — not confirmed`.
- **Playwright is needed and not installed:** ask once before the install. Without it, record
  `Browser verification: skipped — no Playwright install`.

Rules for a run:

- Before the run, write the case matrix: id, app, Account, Company, permissions, fixture data, read or write, steps,
  expected UI and API result, viewport.
- Run the whole matrix in one server and browser lifecycle. On a failure, keep the URL, the visible state, the console
  errors, and the failing request. Fix, then rerun the affected cases.
- Check a third-party visual component in a production build before the CODE review.
- Measure text fit in Chromium with the built CSS. Compare `scrollWidth` with the free space.

## Sessions

- Sign in through the real sign-in page. Never add a development bypass or a fake session to reach a protected screen.
- Each app has its own session and cookie. A test signs in to the app that it tests.
- Give the Account only the Companies and keys of the case.

## Live Orca browser

**Model (owner rule).** Every run in the live Orca browser uses Claude **Haiku with effort `high`**: a visual check, 7a, 7b, and
a rerun. This is fixed: do not ask for it in the roster, and do not use another model. The session that needs the run does not
drive the browser itself. It launches a subagent:

- Claude Code: the Agent tool with `model: "haiku"` and `effort: "high"`. This rule is the instruction that allows the effort.
- Another agent CLI: a Claude worker under Orca with `--model haiku --effort high` (`orchestrator/references/transports.md`).

Give it the case table, the page ids, and the evidence folder. It returns one row per case with the proof and the screenshot
path. The launching session checks each proof before it records a pass. The runner reports a defect and never fixes code. When
Haiku is not available, stop and tell the user.

Load the `orca-cli` skill, then `orca skills get orca-cli --reference references/browser.md`: that guide matches the installed
version and wins over this section. In a session that sets `ORCA_CLI_COMMAND`, use its value for `orca`.

```bash
orca browser tab profile create --label uat-<topic>-<persona> --scope isolated --json   # result.profile.id
orca browser tab create --url <app URL> --profile <id> --json                           # result.browserPageId
orca browser viewport --page <page> --width 390 --height 844 --scale 3 --mobile --json  # phone with touch
orca browser snapshot --page <page> --interactive                                       # controls with their refs
orca browser click --page <page> --element @e3 --json                                   # result.effects tells what changed
<read one password from its file> | orca browser fill --page <page> --element @e2 --value-stdin --json
orca browser wait --page <page> --text "<text>" --json
orca browser exec --page <page> --command "read"                                        # page text, with messages
orca browser exec --page <page> --command "set offline on"                              # then "set offline off"
orca browser screenshot --page <page>                                                   # prints the path of the PNG
orca browser console --page <page> --limit 50                                           # also: network
```

- **One isolated profile per persona.** Two personas never share a profile. The own browser session of the user stays out of the test.
- Pass `--page` on every command. Add `--focus` only when the user asked to watch, and never run `orca open` for a test.
- Prove a result with the page text, `result.effects`, or `eval`. A click that returned `ok` is not a pass.
- Keep the last command and its output for each case. For an absence ("no toast"), wait for the end state first.
- Run axe through `eval` after the page loaded a local copy of it. Without one, record the axe check as `pending`.
- Close a tab when its case ends. A tester has at most two tabs open. At the end, close each tab and delete each test profile.

**Speed (owner rule, 2026-12-31).** A browser command takes 0.15 seconds. One command per step of the agent takes 20 seconds and more. Put these rules into each brief:

- One shell script per flow: open, wait, fill, click, wait, measure with `eval`, screenshot. Run it in one call, with all widths.
- Wait with `--text`, `--url`, or `--selector`. MUST NOT use a fixed sleep.
- Read the pictures of a flow together, in one step.
- Split the case table between two or three testers. Each has its own persona, because a wrong password counts per Account.
- Start each server and check its health before the testers start.

## Setup

1. Check the host services: `pg_isready && redis-cli ping`.
2. Start the API: `bun turbo run dev --filter=@hris/api`.
3. Start the app: `bun turbo run dev --filter=@hris/<app>` (3201 for `hr-web`, 3202 for `employee-web`).
4. Open the route with the Account of the case.
5. If no browser is available, run the type check and report browser verification as `unavailable`, not as a pass.

Under the harness `orca`, Orca starts the servers (flow §2.0a).

## Verification matrix

| Area | `hr-web` | `employee-web` |
|---|---|---|
| Viewport | desktop only: 1280 and 1440px wide (owner, 2026-12-31) | 360 × 800 and 390 × 844 with touch; 320px as the minimum; one wide check |
| Navigation | direct URL, back, refresh, active sidebar item, list state in the URL | direct URL, back gesture, refresh, start from the installed icon |
| Context | the Company in URL, sidebar, and breadcrumb agree; a switch drops the object id; two tabs with two Companies | no Company in the URL and no switcher |
| States | pending, empty, validation error, API error, no permission | the same, plus slow network, no network, new version |
| Permission | hidden action, and the direct URL or call still fails | only the own rows; the id of a colleague gives not found |
| Form | labels, keyboard order, focus, message at the field, submit, retry | also the right keyboard, and the save button stays above it |
| Table or list | scroll inside the container, sticky header, sort, filter, next page | no sideways scroll, targets of 44px |
| Accessibility | role and name, focus trap, Escape, contrast; an axe check (FU10) | the same, plus text at 200% |
| Print | only when the scope prints: A4, repeated header, grayscale | – |

Check only what the change touches. For a data view, always include loading, error, and empty.

A phone viewport emulates the size, touch, and user agent of a phone. It is not the phone: a camera, a
location prompt, the iOS keyboard, and the install flow need one check on a real device. Name each part that nobody
checked on a device.

## PWA checks (`employee-web`)

Run them on a production build over HTTPS or `localhost`, because a service worker needs a secure context. Use a new
isolated profile (Orca) or browser context (Playwright) per case. Playwright supports service workers in Chromium only
(<https://playwright.dev/docs/service-workers>).

- [ ] The manifest loads with name, icons, `start_url`, and `display`. The browser offers the install.
- [ ] After a full signed-in session, list every cache with `caches.keys()` and its requests. Only build files and the
      offline page are there: no document of a signed-in page, no server function answer, no API answer.
- [ ] `localStorage`, `sessionStorage`, and IndexedDB hold no token and no personal data.
- [ ] Without a network (Orca: `set offline on`; Playwright: `context.setOffline(true)`): a navigation shows the offline page. An action says that there is no connection, and
      nothing claims to be saved (DS-EMP05).
- [ ] After the network returns, the page recovers without a new sign-in.
- [ ] A second build shows "Versi baru tersedia." An open form keeps its values until the user presses "Muat Ulang"
      (DS-EMP06).
- [ ] After sign-out, back shows no private page, also without a network. A second person who signs in sees no data of the
      first.
- [ ] A refused device permission shows its own state (DS-EMP08).

## Evidence format

```text
App: hr-web · Route: /c/<companyId>/employees?status=active
Account: fixture "hr-staff", Company A; employee:read (no employee:write)
Viewports: hr-web 1280x800, 1440x900; employee-web 390x844, 360x800
Browser: Orca <version> | Playwright Chromium <version>
States: pending, empty, populated, write actions hidden, direct call → 403
Evidence: screenshot <path> | browser unavailable (<reason>)
Result: pass | fail | blocked
```

A `__Host-` cookie on `http://localhost` is proven only in the browsers named. Mark the others unverified.

After the run, remove the artifacts of this run. Ask before a recursive delete under `apps/` (flow §8.1).

## UAT phase

The acceptance check before the merge (ADR 0012). It runs when a job changes a route, screen, form, or user flow, after the
CODE review is `APPROVED`. Every other job records `UAT: n/a — <reason>`. It has three layers: 7a, 7b, and 7c.

### Environment

1. **Database and Redis.** Create one database `hris_core_dev_uat_<topic>` and take a free Redis index
   (`redis-cli -n <n> dbsize`). Migrate it with the migration command of `apps/api`.
2. **Guard.** Stop unless the name of the database holds `_uat_`. Check it in the same shell that starts the processes:
   `case "$DATABASE_URL" in *_uat_*) ;; *) echo "not a UAT database"; exit 1 ;; esac`.
   The first UI job may turn this into a script.
3. **Servers.** Start the API, the worker, and the app under test on the ports of the plan, with the same environment. The
   listener on each port must be a process of this worktree (`lsof -iTCP:<port> -sTCP:LISTEN`).
4. **Host.** Cookies ignore the port, so two worktrees on `localhost` share one cookie jar. Serve parallel worktrees on
   `http://<topic>.localhost:<port>`.
5. **Accounts** are invented (`uat-<n>@example.test`), with at least two Companies and one person per role. Their
   passwords go only to `.uat/<topic>/`, which the specs and the 7b prompt read. Never put one in a command or a report.

### 7a: scripted cases

Write the case table first: `ACn`, persona, steps, expected result, and the check that proves it. Then run it.

- **Orca:** run the table case by case with `orca browser`. Save the commands of a case in `.uat/<topic>/<app>/ACn.md`, so a
  rerun repeats the same steps.
- **Playwright:** a test title starts with its plain `ACn` tags: `test("AC3 shows the new division", …)`.
- A case without a tag is `untraced` and is not a pass.
- Each assertion fails when the behavior is missing. For an absence ("no toast"), break the code once and see it fail.
- Locate by role and accessible name, from the rendered component.
- Each case creates its own rows and finds them by search. Never assume an empty table.
- `employee-web` runs in a phone viewport with touch. Add a Company isolation case for each HR screen.
- Keep each screenshot, and a Playwright video or trace, under `.uat/<topic>/<app>/`.

### 7b: exploratory run

Launch a new subagent with `.agents/prompt-uat-explore.md`. Give it the `ACn` and `ABn` rows, the app URL, the viewport,
and the fixture accounts. Never give it the diff, the plan, or notes of the builder. Start it after 7a ended; never run both
at once with one Account.

- **Harness `orca` with a desktop:** the subagent is Haiku with effort `high` (Live Orca browser → Model). Open one tab per persona in an isolated profile, and give the subagent each
  `browserPageId`. It does not reuse a tab of 7a.
- **Else:** it uses the Playwright MCP tools.

Name the rate limits of the screens in the brief. When a limit is reached, wait, or delete that one key on the UAT Redis
index. Never run `FLUSHDB`.

### Failures

A failed 7a case or an accepted 7b finding goes back to the builder through `bug-fix`. Rerun only the affected cases. The
report keeps every run in its `Runs` table.

### Evidence

- Commit the report `docs/uat/YYYY-MM-DD-<topic>.md` (from `docs/uat/template.md`) and its PNG files in
  `docs/uat/YYYY-MM-DD-<topic>/`. Stage them by path.
- Look at every PNG and video first: no password, token, cookie, or data of a real person. State this check in the report.
- A trace, an HTML report, and a JSON result never leave `.uat/`: a trace holds cookies and typed values.
- Without a remote, a video stays in `.uat/<topic>/`, and the report names its path. With a remote, upload it with
  `bun .agents/skills/github-tracking/scripts/gh.ts release upload --topic <topic> --file <path>` and link the URL.
- `bun .agents/skills/design-board/scripts/render-board.ts --uat docs/uat/<file>.md --open` shows the report with its
  images. The Markdown file stays the record.

### 7c: sign-off

One dialog to the user: the report path, the AC matrix, and the findings, then `UAT ok?` with "UAT ok" and "Revisi". Record
the answer in the plan's `## Record` as `UAT sign-off: <answer>, YYYY-MM-DD`. It is part of the end stop.

### Cleanup

`branch-finish` §7 drops the UAT database and deletes `.uat/<topic>/`. Under Orca, close each test tab, delete
each `uat-` profile, and close the UAT server terminals.
