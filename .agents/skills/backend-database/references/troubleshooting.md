# Troubleshooting: `sqlc`, `goose`, Grants, Policies

| Message or symptom | Cause | Fix |
|---|---|---|
| `sqlc diff` prints a diff | A query or a migration changed without `generate` | `go tool sqlc generate`, commit `internal/store/` |
| `relation "x" does not exist` from `sqlc` | The migration is missing or its name sorts after its use | Check the timestamps |
| `column "x" does not exist` from `sqlc` | The query is older than the schema | Fix `queries.sql` |
| A generated field is a `pgtype` type | No override for that column type | Add it to `sqlc.yaml`, for the nullable form too |
| `struct doesn't have corresponding row field` | The column list in `repository.go` misses a new column | Name every column of the row type |
| `permission denied for table x` | No `GRANT` to `hris_app` | A new migration with the grant |
| `permission denied` for `FOR UPDATE` | No `UPDATE` grant on any column | Grant the column that the service changes |
| `new row violates row-level security policy` | The write runs outside `db.InCompany`, or with another Company | Pass the Company of the actor |
| A table looks empty | No Company in the transaction | `db.InCompany` or `db.ListRead` |
| It works in `psql` and not in the program | `psql` runs as a superuser | Try with `SET ROLE hris_app` |
| `the database role bypasses row level security` at the start | `DATABASE_URL` names the owner | Use `hris_app` |
| `cannot execute … in a read-only transaction` | A write inside `db.ListRead` | `db.InCompany` |
| `goose: found N missing migrations` | A branch with an older timestamp was merged | Rename your unmerged file with a new timestamp |
| `goose` fails inside a function body | It split at `;` | `-- +goose StatementBegin` and `StatementEnd` |
| `source database "…" is being accessed by other users` in tests | Another session holds the template | Close that session; nobody connects to a template by hand |
| `too many clients already` | Many test packages in parallel | `go test -p 4 ./...` |
| Fast as a superuser, slow as `hris_app` | The operator or the type is not leakproof | `performance.md` → What the policy costs (D20) |
| An index exists and no plan uses it | It is invalid after a broken `CONCURRENTLY` | `SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid`, drop, repeat (D17) |
| `cached plan must not change result type` | A test changed a table on a living connection | Open a new pool after the DDL |

Reset the development database only after you checked its name: `hris_core_dev`. Drop and create it, then run `cmd/migrate`. Never
touch
`hris`, `hris_dev`, or `hris_test` (ADR 0002).

Old test templates stay after a change of the migrations. List them, then drop each one by its full name:

```sql
SELECT datname FROM pg_database WHERE datname LIKE 'hris\_core\_test\_%';
```
