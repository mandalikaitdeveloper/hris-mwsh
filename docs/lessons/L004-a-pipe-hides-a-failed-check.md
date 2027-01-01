# L004 — A pipe hid a failed check, and the commit went through

Date: 2027-01-01 · Area: process · Source: incident · Status: active
Keywords: commit, check, refs, pipe, tail, exit code, set -e, docs

## Symptom

Two docs commits went in while `check:refs` failed: `f6bd409` and `7d20f15`. The output showed the problem, and the next command still ran.

## Cause

The command was `bun run check:refs | tail -1; git commit …`. The exit code of a pipe is the one of `tail`, so neither `set -e` nor `&&` stopped the commit.

## Rule

Run each check without a pipe and join the commit with `&&`; send long output to a file.

## Guard

`branch-finish` runs the docs checks again before a merge. The form of the command:
`bun run check:refs > /tmp/<topic>/refs.log 2>&1 && git commit …`

## Evidence

`7d20f15`: "check-agent-refs: 1 problem(s)", and the commit right after it.
