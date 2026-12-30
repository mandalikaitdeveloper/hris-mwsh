# Example: Domain Action with a Status Change

`POST /hr/employees/{id}/suspend` (an example, not a designed rule). The full code is in `../../backend-module/templates/`; this page
shows how the parts belong together.

## 1. One statement decides

```sql
-- name: SuspendEmployee :one
UPDATE employees
SET status = 'suspended', version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND status = 'active'
RETURNING *;
```

Of ten parallel calls, one finds an active row. The others wait for its lock, then match nothing (D12).

## 2. The repository says why nothing matched

```go
if errors.Is(err, pgx.ErrNoRows) {
	if _, err := find(ctx, tx, companyID, id); err != nil {
		return store.Employee{}, err // ErrNotFound: missing, or another Company
	}
	return store.Employee{}, ErrNotActive
}
```

## 3. The service adds what belongs to the change

In one transaction: the change, the audit entry with the status before and after, and `InsertTx` of the notice (S02, J02).

## 4. The operation

```go
huma.Register(r.HR, huma.Operation{
	OperationID: "suspend-employee", Method: http.MethodPost, Path: "/employees/{id}/suspend", Tags: tags,
	Summary:    "Suspend an active employee",
	Extensions: map[string]any{"x-permission": permission.EmployeeSuspend},
	Errors:     []int{401, 403, 404, 409},
}, h.suspend)
```

## When one statement is not enough

The decision needs other rows, for example the approver or a period. Lock, check, write, in one transaction (D14):

```sql
-- name: LockRequest :one
SELECT * FROM requests WHERE company_id = @company_id AND id = @id FOR UPDATE;
```

```go
request, err := lockRequest(ctx, tx, a.CompanyID, id)
if err != nil {
	return err
}
if request.Status != store.RequestStatusPending {
	return ErrNotPending // 409 invalid_state
}
if request.RequestedBy == a.AccountID {
	return ErrOwnRequest // 403: nobody approves the own request (S14)
}
```

Then the `UPDATE` with `AND status = 'pending'` again. The condition costs nothing and protects a later caller that forgets the lock.

## Tests

- Ten parallel calls: one success, nine `ErrNotActive`, one audit entry, one job (T07).
- The `write` key alone → 403. A repeat → 409 `invalid_state`. Another Company → 404.
