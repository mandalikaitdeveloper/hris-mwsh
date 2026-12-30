# 0020 Errors and speed as the browser sees them

Status: Proposed 2026-12-31. The owner decides.

## Context

The server log does not see a crash in the browser, a missing file after a release, or a slow phone. Without a report, the team
hears of it from employees, or never. An error text and a page address can hold personal data (FS11).

| Option | For | Against |
|---|---|---|
| A. Nothing | no work | Defects in the browser stay unknown |
| B. An own server function that writes one log line | no new receiver of data, same log and alerts | No grouping, no replay |
| C. An outside service | grouping, alerts | A new receiver of personal data, perhaps in another country (`docs/conventions/privacy.md`) |

## Decision

Proposed: **B**. The report holds only the fields of FS15: route pattern, error class, file and line of our own build, release,
request id, and for speed the metric and its value. It never holds a message, an address, a field value, or a person.

## Consequences

- The function is public, because the sign-in page can fail too. It has a schema, a size limit, and a rate limit.
- The deployment keeps source maps apart from the public files, to read a line of the build.

## Revisit when

- The log holds more than about 50 different client errors a week, so that reading them by hand fails.
