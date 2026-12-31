# 0011 One permission key covers one task

Status: Accepted 2026-12-30. The key check is built, references are not.

## Context

A form of module A often needs a choice from module B. If the choice comes from the list endpoint of B, the
user also needs the read key of B. Roles then collect keys that nobody meant to give.

## Decision

- A key covers a whole task. Each key lists the references (choices of other modules) that the task needs, in
  the permission registry `apps/api/internal/platform/permission/`.
- Module B offers one options endpoint per reference. It answers `id`, `label`, and `hint` only. A caller
  passes with a key that lists the reference, or with the read key of B.
- A save checks the chosen id again.
- Keys per module: `read`, `write`, and one key per sensitive action. No key per button.
- Each operation documents its key as `x-permission`. The client build makes a typed map from it, and `hr-web`
  asks for the operation (FS12). The API is the only place that names a key for an operation.

## Consequences

- A caller can read the names behind a reference. A reference to employees needs a reason in the module README.

## Revisit when

- Permissions must depend on a condition, for example only the own Division.
