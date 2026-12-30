# External Systems: the Only Place for Fakes

Mail, storage, push messages, and other APIs are not part of our system. Tests replace them with fakes. PostgreSQL and Redis are part of
it and are real (T04, A07).

## The consumer declares the interface

```go
// internal/modules/employee/module.go
type Notifier interface {
	EmployeeSuspended(ctx context.Context, key, employeeID uuid.UUID) error
}
```

- Small, in the words of the module, in the package that uses it. Not `Send(to, subject, body string)`, and not the whole client of a
  provider.
- `internal/app` passes the real one in `cmd/api` and `cmd/worker`. `testkit` passes the fake.
- The fake is written by hand in a few lines: it records calls behind a mutex and can fail on purpose. See `Notices` in
  `http-helpers.md` → `app.go`. No mock library.
- Assert what was sent, and how often. Also test the failure: `f.notices.Fail = errors.New("provider is down")`.

## The real client

| Point | Rule |
|---|---|
| Time | its own `http.Client{Timeout: …}`, shorter than the job timeout (C04) |
| Context | `http.NewRequestWithContext(ctx, …)` |
| Size | `io.LimitReader` on the answer (S23) |
| Close | `defer func() { _ = res.Body.Close() }()` |
| Repeat | send the stable key of the caller, when the provider knows one (J03) |
| Errors | 4xx of the provider is permanent, 429 and 5xx are temporary (J05). Log the status, never the body (S03) |
| Place | called from a job, never inside a transaction (D03) |

Test the client itself against `httptest.NewServer`: the request that it makes, a slow answer, a huge answer, an error status. One manual
call against the test account of the provider proves the rest; record it in the plan.

A fake that is more friendly than the provider hides bugs. When the provider surprises you, teach the fake the same behavior.
