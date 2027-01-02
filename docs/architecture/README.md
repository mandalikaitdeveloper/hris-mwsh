# Architecture Decision Records

One file per decision. A new decision gets the next number. Never rewrite an accepted record: write a new
one and set `Superseded by NNNN` in the old one. Before the part is built, the owner may approve a direct edit.

Each record has these parts: Status, Context, Decision, Consequences, Revisit when.

| ADR | Decision |
|---|---|
| [0001](0001-stack.md) | Stack and repo shape |
| [0002](0002-local-services.md) | Local services without Docker |
| [0003](0003-jobs.md) | Background jobs in PostgreSQL |
| [0004](0004-platform-primitives.md) | Platform primitives |
| [0005](0005-client-apps.md) | Client apps: HR web, employee PWA, native later |
| [0006](0006-module-layout.md) | Backend module layout |
| [0007](0007-frontend-layout-and-state.md) | Frontend layout and state owners |
| [0008](0008-company-context.md) | Group, Company, and the active context |
| [0009](0009-row-level-security.md) | Row level security for Company data |
| [0010](0010-sessions.md) | Sessions |
| [0011](0011-one-key-one-task.md) | One permission key covers one task |
| [0012](0012-uat-phase.md) | UAT phase and its evidence |
| [0013](0013-merge-without-remote.md) | Merging without a remote |
| [0014](0014-business-time.md) | Business time and the source of the time zone; three questions open |
| [0015](0015-company-of-an-employee-session.md) | How a sign-in finds the Company of an Employee |
| [0016](0016-sensitive-columns.md) | Storage of specific personal data: accepted for identity numbers and bank accounts |
| [0017](0017-log-of-reads.md) | Record of who read specific personal data: accepted for identity numbers and bank accounts |
| [0018](0018-observability.md) | Proposed: metrics, traces, and their tool |
| [0019](0019-session-end-with-an-open-form.md) | Session end while a form has changes |
| [0020](0020-client-errors-and-web-vitals.md) | Errors and speed as the browser sees them |
| [0021](0021-digits-font.md) | A second font for digits |
| [0022](0022-sign-in-and-rights.md) | Sign-in, second factor, and rights |
| [0023](0023-change-between-web-apps.md) | The change between the web apps |
| [0024](0024-file-storage.md) | File storage and the direct transfer |
| [0025](0025-company-roles-and-group-roles.md) | Jabatan of a Company, and Group roles |
| [0026](0026-release-branches.md) | The branches `dev`, `staging`, and `main`, and the release |
| [0027](0027-ci.md) | CI on GitHub and the weekly audit |
| [0028](0028-numbered-lists-and-reports.md) | Lists with a total and page numbers, CSV and print |
| [0029](0029-map-and-address-search.md) | Proposed: map, address search, and the check of a point |
| [0030](0030-csv-imports.md) | Proposed: CSV imports with one run per Company, written by the worker |
| [0031](0031-employment-and-dated-roles.md) | Employment, the dated Jabatan, and the move between Companies |
| [0032](0032-shared-work-hours.md) | Working hours that every Company shares |
