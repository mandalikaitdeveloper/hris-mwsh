# CODE review, track people, P5: Group setup

Reviewed commit: `19b23bf5117477cb6823f5e3ef67a658044d189c`, the range `1846078..ba1c36a` · Date: 2027-01-01 · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code (`claude:opus`)

Verdict: REVISE by one finding, rejected with the reasoning below.

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| P1 | high by the reviewer | D14, L001 | A redemption reads the rights under the lock of the Account. Somebody can add a key to the held Jabatan at that moment, and the password is written after it | rejected |
| P2 | low | D01 | A snapshot with a wrong shape inside the JSON object answers 500 | accepted risk: only the issue of a link writes the column, from a typed value, and `hris_app` cannot update it. A test covers the empty object of old rows |

**Why P1 changes nothing.** The redemption reads the keys and writes the password. The change of the keys writes the keys and does not read the password. So the result
equals one serial order: the redemption first, then the new right. The rule of the owner covers an unused link, and a link that was opened just before the right came stays possible in any
design. A lock on each held role would move this window by milliseconds and make each redemption wait for the rights editor. The dangerous order, first the right and then
the redemption, is closed: the redemption reads the keys after its lock, and the tests of AB8 prove it for a given Jabatan, a Group role, and an added right.
