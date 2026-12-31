# L001 — A right was checked before the lock that protects it

Date: 2026-12-31 · Area: security · Source: review · Status: active
Keywords: race, lock, D14, role, session, TOCTOU, hash

## Symptom

The code review of the sign-in found that a sign-in on a trusted device opened a session after the role was removed. The security gate had found the
same shape before. New recovery codes and the removal of a device went on after HR had ended the session.

## Cause

The check ran in its own transaction. Then came a slow password hash, or the wait for the Account row. The write checked only the status and the
hash again. The author assumed that a check at the start of the request still holds at the write.

## Rule

Check the state that a lock protects again after the lock, in the transaction that writes.

## Guard

`.agents/skills/backend-dev-flow/references/rules/data.md` (D14) cites L001. The helpers `inHRAccount`, `lockOwnAccount`, and
`changeTarget` in `apps/api/internal/modules/auth/` lock the Account first. Then they check its role, its session, or its rights as a target. `signin_role_race_test.go` holds the real interleavings.

## Evidence

Commits `3263022` and `f5fc008`. Findings S2 of the security record and F1 of
`docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r1.md`.
