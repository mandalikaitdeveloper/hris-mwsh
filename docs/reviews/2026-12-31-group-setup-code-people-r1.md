# CODE review, track people (T7, T8, T21), round 1: Group setup

Reviewed commit: `8925ea2a4f48847e8031b22fb224f43d47ee92c8`, after the merge of the track · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, four slices · Author: Claude Code (`claude:opus`)

Slices 2 and 4: APPROVED. Slices 1 and 3: REVISE.

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| 1-P1 | medium | S15 | A changed email has no rate limit | accepted: the same as P1 of the security review, and as the automated review of the commit: `068814c` |
| 3-F1 | medium | T02 | The matrix sends the text `{company_id}` in the path, so the cases never reach the access check | rejected: the router matches any segment, and the cases assert 401 and 403, which a missing route would fail. A real id makes the last assertion stronger, so `3b1d0f0` adds it |

The owner decided P2 on 2026-12-31: a link for a person with Company rights needs two rights.
