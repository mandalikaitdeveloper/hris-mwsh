# <Module name> — Flows

The states and names below are an example. Replace them.

## Status lifecycle

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> submitted: submit
    submitted --> approved: approve
    submitted --> draft: return with a reason
    approved --> [*]
```

| Transition | Who (app) | Guard (D12) | Side effects | Status |
|---|---|---|---|---|
| draft → submitted | <role> (`hr-web` or `employee-web`) | <condition> | audit entry, job `<job>` | planned |

## Main flow

```mermaid
sequenceDiagram
    actor U as User
    participant W as apps/hr-web server
    participant A as apps/api
    participant Q as worker
    U->>W: submit the form
    W->>A: POST /hr/<module> with X-Company-Id
    A->>A: check, write, audit, insert the job (one transaction)
    A-->>W: 201
    Q->>Q: run the job after the commit
```

## Jobs and cross-module calls

| Name | Trigger | Idempotent by (J03) | Retry | Status |
|---|---|---|---|---|
| `<job>` | `InsertTx` in <operation> | <what makes a second run safe> | <n> attempts | planned |
