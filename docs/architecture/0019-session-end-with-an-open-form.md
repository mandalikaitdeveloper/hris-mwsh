# 0019 Session end while a form has changes

Status: Accepted 2026-12-31 (owner). Built 2026-12-31 in `packages/web-core`; the first form with a draft proves it.

## Context

The first 401 clears the cache and opens the sign-in page. A person who worked 30 minutes on a form then loses the text.
Two rules pull in different directions: no personal data stays on a shared computer after the session (FS14), and a time limit
must not destroy work without a warning (WCAG 2.2.1, <https://www.w3.org/WAI/WCAG22/Understanding/timing-adjustable.html>).

| Option | Draft | Risk |
|---|---|---|
| A. Open the sign-in page at once (the example does this) | lost | Lost work, angry users, notes kept in other tools |
| B. Warn before the end. After the end, option A | kept when the user reacts | Lost only when nobody is at the computer |
| C. Keep the form visible and sign in from a dialog | kept | The next person at a shared computer reads the draft |

## Decision

**B**. The API returns the end of the session with the session answer. The app warns 2 minutes before it (WCAG asks for at least 20 seconds), with
"Tetap Masuk", which is one normal read. No draft goes into a browser store.

A background read (the 60 second check of an open form, a poll) must not extend the idle time. Otherwise an open form keeps a
session alive for ever on an empty desk. The web server marks such a call, and the API does not move `last_seen_at` for it.

## Consequences

- The session answer needs `expires_at` and the idle end. The API needs the mark for background reads.
- ADR 0022 sets the lifetime and the idle time.

## Revisit when

- Users report lost drafts, or a form regularly takes longer than the idle time.
