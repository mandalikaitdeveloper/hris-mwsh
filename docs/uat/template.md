# UAT: <topic>

Date: YYYY-MM-DD · Branch: `<prefix>/<name>` · Plan: [<plan>](../plans/<plan>.md)
Apps: hr-web | employee-web
Result: passed | failed | skipped — <reason> · Sign-off: <UAT ok | revisi …, YYYY-MM-DD | pending>

## Environment

- Database: `hris_core_dev_uat_<topic>` (name checked) · Redis index <n>
- API <port>, worker, <app> <port>
- Browser: <live Orca browser <version> | Playwright Chromium <version>, because <reason>> · Viewports: <list>, touch: <yes | no>
- Runner: <haiku, effort high (live Orca browser) | agent:model (Playwright)>
- Real device: <model and browser | none>
- Fixture accounts: <persona → email, Companies, keys; never a password>

## 7a: scripted cases

An `untraced` row is not a pass.

| AC | App | Case | Result | Screenshot | Video (Playwright only) |
|---|---|---|---|---|---|
| AC1 | hr-web | <case or test title> | passed | [png](YYYY-MM-DD-<topic>/<file>.png) | <path or URL> |

## PWA checks (employee-web only)

<rows of docs/testing/browser-ui.md → PWA checks that the change touches: pass | fail | not checked, with the reason>

## 7b: exploratory run

Agent: <agent:model>, new session, prompt `.agents/prompt-uat-explore.md`, no diff given.
<copy the table of the subagent>

Findings:

- X1 (<severity>): <seen> → <accepted: fixed in <sha> | rejected: <evidence>>

## Runs

One row per run. A rerun lists only the affected cases.

| Run | Commit | Cases | Passed | Failed | Untraced |
|---|---|---|---|---|---|
| 1 | <sha> | <n> | <n> | <n> | <n> |

## Evidence check

- [ ] Each PNG and video was checked: no password, token, cookie, reset link, or real person is visible.
- [ ] No trace, HTML report, or JSON file was committed or uploaded.
- Not verified: <browser, device, or state, and why>
