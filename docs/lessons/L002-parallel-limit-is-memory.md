# L002 — The number of workers was limited by a guess

Date: 2026-12-31 · Area: process · Source: user · Status: active
Keywords: parallel, worker, worktree, memory, orca, pipeline

## Symptom

The plan of the sign-in screens allowed two workers at once. T4 waited for T5, although it did not depend on it. The user asked twice why more work did not run in
parallel.

## Cause

The coordinator set the limit after a full disk and a high load, without a measurement. A worker needs about 200 MB. The heavy part is a Go test run with `-race`,
which takes about 2 GB. The plan also put two independent tasks into one track.

## Rule

Start each task whose dependencies are done in its own worktree; let measured memory set the limit.

## Guard

`docs/ai-development-flow.md` §6.1 cites L002: the row about free tasks, and the measured limits.

## Evidence

The user on 2026-12-31: "maksimalkan pararel worker". `ps` and `memory_pressure` with two workers showed 57% free memory.
