# 0014 Business time and the source of the time zone

Status: Proposed 2026-12-31. The owner decides the source of the zone. Blocks attendance, schedules, and every rule about a day.

## Context

Indonesia has three time zones: WIB, WITA, and WIT. The same instant is 22:30 on one day in Jakarta and 00:30 on the next day in
Jayapura.
Attendance, leave, and pay count days, so the system must know whose clock counts. The server time decides, not the phone (ADR 0005).

Fixed, with either choice (D18): instants are `TIMESTAMPTZ`, days are `DATE`, a zone is an IANA name in the data, and only
`platform/localtime` makes a day.

## Options

| Option | Good | Bad |
|---|---|---|
| A. One zone per Company | One setting | Wrong as soon as a Company has a workplace in another zone |
| B. One zone per work location, with the zone of the Company as default for a new location (recommended) | Right for branches; a shift takes the zone of its place | Each Employee needs a work location with a history (D19) |
| C. The zone of the phone | No setup | A person can change it. Refused: it is a claim (S10) |

## Decision

Proposed: **B**. The list of zones is closed: `Asia/Jakarta`, `Asia/Makassar`, `Asia/Jayapura`. Each attendance record stores the
instant, the zone that was used, and the
resulting business day.

## Questions for the owner

1. Does a Company have, or plan, workplaces in more than one zone?
2. Which zone counts for a person who travels: the home location, or the place of the clock-in?
3. To which day does a night shift belong? Proposed: the day on which it starts.
4. In which zone does `hr-web` show times when the locations differ? Proposed: the zone of the record, with its name.

## Consequences

- A master of work locations comes before attendance.
- The display follows the zone of the record (`FD08`, `docs/DESIGN.md`). Question 4 confirms or changes that.
- A later change of the zone of a location does not move old records.

## Revisit when

- A workplace opens outside Indonesia: extend the list. A zone with summer time has days of 23 and 25 hours; `localtime` handles them.
