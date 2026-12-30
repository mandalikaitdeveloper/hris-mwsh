# Audit Log

Rules: S02 (every mutation, same transaction), S17 (append-only), S28 (no personal values). Code: `platform-data.md` → `audit`.

The service writes the entry, not the handler. So it commits or rolls back with the data, and a job writes it too.

```go
return audit.Record(ctx, tx, audit.Entry{
	Actor: a, Action: "employee.update", EntityID: id,
	Changed: []string{"division_id", "number", "full_name"},
})
```

| Field | Holds |
|---|---|
| `Actor` | Account, session, and Company. `actor.System(companyID)` for a job |
| `Action` | `<module>.<verb>`: `create`, `update`, `delete`, or the verb of the operation (`employee.suspend`) |
| `EntityID` | the record. A bulk action on chosen rows writes one entry per row with `audit.RecordMany` (H09). An import writes one entry with counts for its run |
| `Changed` | names of the fields, never their values |
| `Details` | status before and after, a reason **code**, counts, the outcome |

- A free-text reason can hold personal data. It stays in the record of the module, and the entry names only the field.
- The request id joins the entry with the log. A job has none.
- A `/me/*` change is audited too. The actor then is the employee.
- A read of specific personal data gets an entry only when the owner decides it (ADR 0017, proposed).
- The retention period of the log is an owner decision. Until then nothing deletes a row, and `hris_app` cannot.

**Test.** `require.Equal(t, []string{"employee.create", "employee.suspend"}, kit.AuditActions(t, id))`. After a refused change,
the list
has no new entry.
