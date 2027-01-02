# L006 — A finished task was pushed although the rule scan of CI was red

Date: 2027-01-02 · Area: process · Source: incident · Status: active
Keywords: orchestrator, worker, accept, gate, CI, rule scan, backend-verify, D07, migration, push

## Symptom

The migration of the locations was accepted and pushed. Later `check-backend-rules` reported two D07 violations in it. CI runs the same scan.

## Cause

The brief of the worker named the tests, the lint, and `sqlc diff`, but not the rule scan. The orchestrator repeated only the tests.

## Rule

Before you accept or push a backend task, run `backend-verify.ts --skip test,web`, the static gate of CI.

## Guard

The command exits 1 on a violation. The job `api-static` of CI runs the same line.

## Evidence

`docs/plans/2027-01-02-work-location.md`, note N11.
