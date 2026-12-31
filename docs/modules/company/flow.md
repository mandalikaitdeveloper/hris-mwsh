# Company — Flows

Status of every flow: implemented.

## Status

```mermaid
stateDiagram-v2
    [*] --> active: add
    active --> inactive: deactivate with a reason
    inactive --> active: activate with a reason
```

| Transition | Who (app) | Guard (D12) | Side effects |
|---|---|---|---|
| active → inactive | Group admin (`hr-web`) | one conditional update on status and version | audit entry. No session ends: each request already refuses an inactive Company |
| inactive → active | Group admin (`hr-web`) | the same | audit entry |

The reason is a code of a fixed list. The audit entry holds the code and never a free text (S28).

## Logo

```mermaid
sequenceDiagram
    actor P as Admin
    participant W as hr-web server
    participant A as apps/api
    participant S as storage
    P->>W: choose a file
    W->>A: start with size and type
    A->>A: check the right, store the row, sign a PUT of 5 minutes
    A-->>P: address and headers, through hr-web
    P->>S: PUT the bytes
    P->>W: done
    W->>A: complete
    A->>S: read the temporary object with a limit
    A->>A: check the bytes, rewrite the image
    A->>S: store the final object
    A->>A: one transaction, logo_key, completion, audit, delete job
    A-->>P: new logo address
```

- Two completions at once: the row of the upload is locked in the last transaction, and the second gets `invalid_state`. Its final object is
  the same key, so nothing is left over.
- A late `PUT` to the temporary key changes nothing: nobody reads that key again, and the job deletes it.
- At most 2 images are rewritten at once per process (C01), with at most 16 million pixels.

## Audit (S02)

Each mutation writes one entry in its transaction. An entry holds ids, field names, status names, and a reason code.

| Action | When | Company of the entry |
|---|---|---|
| `company.group_renamed` | the name of the Group changes | none, a Group change |
| `company.added` | a Company is added | the new Company |
| `company.changed` with the field names | the profile changes, in both modes | that Company |
| `company.deactivated`, `company.activated` with the reason code | the status changes | that Company |
| `company.logo_changed`, `company.logo_removed` | the completion, the removal | that Company |

The start of an upload also writes one: `company.logo_upload_started`, with the id of the upload. The cleanup job is a system actor and writes its
counts to the log, as the cleanup of `auth` does.

## Jobs and cross-module calls

| Name | Trigger | Idempotent by (J03) | Retry |
|---|---|---|---|
| `filestore.delete_objects` | `InsertTx` in the completion and the removal | a delete of a missing object is a success | River default |
| `filestore.cleanup` | daily | finds ended rows, deletes both keys unless a Company uses the final one, then the row | River default |
