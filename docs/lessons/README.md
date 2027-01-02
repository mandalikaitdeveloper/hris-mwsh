# Lessons learned

Mistakes and incidents that must not repeat, one rule each. Agents read this index before work starts, and
each rule also moves to the file an agent reads at the moment of the mistake (`lessons-learned` skill → Fold).

Find: `bun docs/lessons/lessons.mjs find <keyword> ...`
Check: `bun docs/lessons/lessons.mjs check`

A row with status `folded → <file>` has no entry file any more: its rule lives in that file.

## Index

| ID | Date | Area | Rule | Keywords | Status |
|---|---|---|---|---|---|
| L001 | 2026-12-31 | security | Check the state that a lock protects again after the lock, in the transaction that writes. | race, lock, D14, role, session, TOCTOU, hash | active |
| L002 | 2026-12-31 | process | Start each task whose dependencies are done in its own worktree; let measured memory set the limit. | parallel, worker, worktree, memory, orca, pipeline | active |
| L003 | 2026-12-31 | process | Give each parallel worker one heavy command at a time, with a limit of parallel tests. | parallel, worker, load, cpu, timeout, flaky, vitest, go test, orca, pipeline | active |
| L004 | 2027-01-01 | process | Run each check without a pipe and join the commit with `&&`; send long output to a file. | commit, check, refs, pipe, tail, exit code, set -e, docs | active |
| L005 | 2027-01-02 | tooling | Find a code element by name and receiver, and prove a check script with a reversed file order. | check script, rule scan, readdir, file order, flaky, CI, H08, name collision, red test | active |
| L006 | 2027-01-02 | code | Put `isolate` on a box whose inner parts are sticky, and hit-test each popover that opens over it. | sticky, z-index, popover, isolate, stacking, table, header, select, combobox | active |
| L007 | 2027-01-02 | process | Before you call a model screen done, check each behavior of it in the browser: place, pointer, wheel, keyboard. | table, pin, drag, scroll, model, example, design, parity, screen | active |
| L008 | 2027-01-02 | process | Before you accept or push a backend task, run `backend-verify.ts --skip test,web`, the static gate of CI. | orchestrator, worker, accept, gate, CI, rule scan, backend-verify, D07, migration, push | active |
| L009 | 2027-01-02 | process | Before you start a feature, run git fetch and list the remote branches and worktrees for its topic. | start-feature, branch, remote, fetch, worktree, duplicate, parallel, design | active |
| L010 | 2027-01-02 | code | Lock a row with `FOR UPDATE` without a join, then read its joined names in a second statement. | FOR UPDATE, lock, join, race, stale_version, 404, snapshot, D14, queries.sql, repository | active |
| L011 | 2027-01-02 | security | Give each worker file its own `Content-Security-Policy`, and prove on the built app that it cannot reach another host. | CSP, connect-src, worker, service worker, maplibre, static file, FS08, security, map | active |
| L012 | 2027-01-02 | code | Prove a layer around the request through the real app, with a signed-in call. | middleware, multipart, upload, temporary file, huma.WithContext, request copy, httpserver, app.New, test | active |
| L013 | 2027-01-02 | process | Commit the approval of a plan alone, before the work, and run `check:plan-gate` before each push. | plan gate, check:plan-gate, approval, execution mode, commit order, CI, two plans, branch-finish | active |
