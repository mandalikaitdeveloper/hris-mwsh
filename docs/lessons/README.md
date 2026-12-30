# Lessons learned

Mistakes and incidents that must not repeat, one rule each. Agents read this index before work starts, and
each rule also moves to the file an agent reads at the moment of the mistake (`lessons-learned` skill → Fold).

Find: `bun docs/lessons/lessons.mjs find <keyword> ...`
Check: `bun docs/lessons/lessons.mjs check`

A row with status `folded → <file>` has no entry file any more: its rule lives in that file.

## Index

| ID | Date | Area | Rule | Keywords | Status |
|---|---|---|---|---|---|
| L001 | 2026-12-31 | security | Check a right, a session, or a status again after the lock, in the transaction that writes. | race, lock, D14, role, session, TOCTOU, hash | active |
