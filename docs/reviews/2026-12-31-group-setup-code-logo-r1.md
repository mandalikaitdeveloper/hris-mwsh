# CODE review, the logo API (T10) and the fixes of T3 and T14 to T16: Group setup

Reviewed commit: `b82d8dccde589c4373727d10a66ae694aead8051` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, three slices · Author: Claude Code (`claude:opus`)

| Slice | Verdict |
|---|---|
| 1: logo operations, code | REVISE |
| 2: logo tests, fixes C1 and C-1 of T3 | APPROVED |
| 3: fixes of T14 to T16, round 2 | REVISE |

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| 1-F1 | medium | S19 | The signed read address says `attachment`, so an `<img>` may not show the logo | rejected: `Content-Disposition` steers a navigation, not an image inside a page, and S19 asks for `attachment`. The logo case of the browser run on MinIO must show the picture before the merge; it is the proof. Proven on 2027-01-01 in UAT U3: the logo has a width of 320 px in the detail, the list, and the switcher |
| 3-F1 | medium | FF08 | The number of holders can be 60 seconds old, so the question before removed rights can be missing | accepted: the save reads the role again before it decides |
