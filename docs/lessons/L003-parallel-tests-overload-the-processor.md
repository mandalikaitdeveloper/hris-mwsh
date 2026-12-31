# L003 — Six workers overloaded the processor

Date: 2026-12-31 · Area: process · Source: incident · Status: active
Keywords: parallel, worker, load, cpu, timeout, flaky, vitest, go test, orca, pipeline

## Symptom

In the Group setup, the load average rose to more than 300 on 8 cores. Four Vitest files and a Go test of the module `auth` timed out. No assertion failed. The workers began to look for
defects that did not exist.

## Cause

The coordinator watched the memory only, as L002 says: 57% was free. Each worker ran its whole test suite after each step, some in several shards at once, and the user
built another project at the same time.

## Rule

Limit the load of each worker in its spec: one heavy command at a time, with a limit of parallel tests, and the whole module once at the end.

## Guard

`docs/ai-development-flow.md` §6.1 → The limit cites L003: the load average, one heavy command, and the flags. `orchestrator/references/worker-spec.md` → Constraints has the line for
each spec.

## Evidence

`uptime` on 2026-12-31 at 21:04: 300.70 248.80 162.87 with 8 cores and 57% of the memory free.
