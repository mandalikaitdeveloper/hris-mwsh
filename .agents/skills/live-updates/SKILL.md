---
name: live-updates
description: 'Fresh data without a reload in hr-web and employee-web: data changed in another tab or by another user, stale form banner, tab sync, polling, one-way realtime with SSE. Use for "realtime", "SSE", "progress", "data berubah", "tab lain", "data usang".'
---

# Live Updates (API and web apps)

Two promises: a user never overwrites a change unseen, and a user hears of it before the save. Rules: D12, C06, FD05, FD10,
FD11, FD12, DS-M09.

**State on 2026-12-30:** planned, nothing is built. The first screen that needs a channel builds it as written here. Start
with polling. SSE needs a named reason in `ui.md`.

| Reference | Read when |
|---|---|
| `references/stale-data.md` | Any screen that lists, shows, or edits a stored record |
| `references/sse-backend.md` | The API or the worker must announce a change |
| `references/sse-frontend.md` | A screen follows a running job |

## Choose the channel

Take the first row that fits. Each row costs more than the row above.

| # | Who changed it | Channel | Delay |
|---|---|---|---|
| 1 | This tab | invalidate the query keys (FD05) | none |
| 2 | Another tab of this app in this browser | tab channel (FD10) | none |
| 3 | Another user, page without a draft | refetch on focus and on reconnect | until the user returns |
| 4 | Another user, open edit form | read the record every 60 seconds while visible (FD11) | 60s |
| 5 | A job that runs for less than a minute | poll its status every 2 seconds | 2s |
| 6 | A longer job that `ui.md` names | SSE, with polling as the fallback (FD12) | about 1s |

Do not use SSE for a list, a badge, or a form. Do not add WebSocket: no screen sends data over the channel.

## The two apps

- `hr-web`: rows 1 to 6. A tab can show another Company, so a key without the context would refresh the wrong data (FA06).
- `employee-web`: rows 1 to 4. A phone suspends a hidden page, so a stream dies often. Refetch when the page becomes visible
  and when the network returns. A push notification is an open decision, not a channel of this skill.
- A later native app calls `/me/*` directly. So the API gives each status also as a normal read, never only as a stream.

## Always

- Every edit sends the `version` that it read. The server refuses an old one (D12). The rows above are a service to the
  user. This check is the protection.
- An event, a tab message, and a poll carry no business data. Each one only starts a normal read, and that read checks the
  session, the Company, and the key.
- A refetch never replaces a draft. Only "Muat Ulang" does.
- A background read (row 4, a poll) must not extend the idle time of the session (ADR 0019, S31). The query passes
  `background: true`, the guard sets `X-Background-Read`, and the API leaves the session alone. Example: `divisionQueries.watch`.
  `sessionOnly` gets the same input with the first poll in `employee-web`.
- A poll stops at a final status, in a hidden tab, and after 401, 403, or 404.

## Tests

- [ ] Two saves with one `version`: the second is 409 and writes nothing.
- [ ] Tab 1 saves: tab 2 shows the new list. An open form in tab 2 shows the banner and keeps draft and focus.
- [ ] Tab 1 works in Company A: a tab with Company B does not change.
- [ ] A new sign-in in one tab reloads the other open tabs of that app.
- [ ] A hidden tab sends no request.
- [ ] For SSE: the tests at the end of both SSE references.
