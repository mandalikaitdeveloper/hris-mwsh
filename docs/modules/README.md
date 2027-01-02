# Module Docs

One folder per module: `docs/modules/<module>/`. The templates and rules are in the `module-documentation` skill.

| File | Holds |
|---|---|
| `README.md` | PRD-lite: purpose, actors and permissions, scope, business rules, personal data, acceptance criteria, abuse cases |
| `data.md` | Tables, constraints, indexes, delete strategy |
| `flow.md` | State machines and sequences |
| `api.md` | Operations, permissions, error codes |
| `ui.md` | Screens per app, list state, forms, states |

- The folder has the name of the API module: `apps/api/internal/modules/<module>/` (ADR 0006).
- One module can serve both apps. Its docs name the app (`hr-web`, `employee-web`) for each screen, and `company` or
  `group` for each HR screen (ADR 0008).
- A module without a screen has no `ui.md`. A module without its own table has no `data.md`.
- Every row has a status: `planned` or `implemented`. The code, the migrations, and `openapi.json` win over a doc that
  disagrees; fix the doc in the same change.

The owner names each module (`docs/prd/README.md`).

| Module | Apps | Status |
|---|---|---|
| [auth](auth/README.md) | both | implemented |
| [company](company/README.md) | hr-web | implemented |
| [organization](organization/README.md) | hr-web | implemented |
| [location](location/README.md) | hr-web | implemented |
| [employee](employee/README.md) | hr-web | planned |
| [schedule](schedule/README.md) | both | planned |
