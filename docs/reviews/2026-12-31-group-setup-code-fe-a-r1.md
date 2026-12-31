# CODE review, track fe-a (T12, T13), round 1: Group setup

Reviewed commit: `176188632a0e6b6483dcd16bf143fe3bb3412871`, the range since `1ef6157` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, five slices · Author: Claude Code (`claude:opus`)

Slices 1 and 5: APPROVED. Slices 2, 3, and 4: REVISE.

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| FEA-2-1 | medium | DS-W10 | `/group` shows no setup steps | rejected: the start page is T19, and its operation is T8. The plan has both |
| FEA3-1 | medium | FD05 | The list sets no `staleTime` of 30 s | rejected: 30 s is the default of the shared client (`packages/web-core/src/query-client.ts:16`), and FD05 asks for a value only when 30 s does not fit |
| F1 | medium | FS10, S11 | A status change sends no `Idempotency-Key` | rejected: S11 covers money, posted documents, and sending outside. The change sends its `version`, so a repeat has no second effect, and the page shows a lost answer as uncertain |
| F2 | medium | FD04 | A search that waits 300 ms overwrites the address after Back | accepted |

W1 of `2026-12-31-group-setup-fe-a-security.md`: accepted. The end of the session and the sign-out win over a draft.
