# Product Requirements Index

The feature list at product level. Vocabulary and invariants: `docs/product-context.md`. Each row
links to the module folder with the detailed PRD-lite, data model, flows, API, and UI.

`feature-discovery` and `feature-design` keep this table current, in the commit of the module docs.
One writer: the session that talks to the user. Workers and track subagents never write this file
(`docs/ai-development-flow.md` §6.3).

## Status values

| Status | Meaning | Set by |
|---|---|---|
| `idea` | Named, no module docs yet, or discovery in progress | the user, or `feature-discovery` |
| `ready` | Discovery done: the user answered the Ready stop with `ya` | `feature-discovery` |
| `designed` | Module docs written, no approved plan | `feature-design` |
| `planned` | Start bundle approved: design and plan | `feature-plan` |
| `in progress` | Plan running | `feature-execute` |
| `implemented` | Plan finished; the module docs say `implemented` | `branch-finish` |

## Features

| Area | Feature | Module | Status |
|---|---|---|---|
| Platform | API foundation, sign-in for both apps, access links, second factor | [auth](../modules/auth/README.md) | implemented |
| Platform | Sign-in screens of both apps, with the web foundation | [auth](../modules/auth/README.md) | implemented |
| Platform | Setup of the Group and its Companies | [company](../modules/company/README.md) | implemented |
| Platform | Divisions, Jabatan, rights, and HR people | [organization](../modules/organization/README.md) | implemented |
| Platform | Work locations | [location](../modules/location/README.md) ([plan](../plans/2027-01-02-work-location.md)) | planned |
| HR core | Employee record: identity, employment, Jabatan, Location, and access | [employee](../modules/employee/README.md) | planned ([plan](../plans/2027-01-02-employee.md)) |
| HR core | Working hours, the shift calendar, and holidays | [schedule](../modules/schedule/README.md) | planned ([plan](../plans/2027-01-02-work-schedule.md)) |

The owner names each module. An agent never adds a row on its own.
