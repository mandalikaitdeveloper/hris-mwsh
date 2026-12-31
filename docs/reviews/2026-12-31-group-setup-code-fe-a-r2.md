# CODE review, track fe-a (T17, T18, T19): Group setup

Reviewed commit: `b51e7b40719e9574caedf889d575de29fc711676` · Date: 2027-01-01 · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, five slices · Author: Claude Code (`claude:opus`)

Slices 1, 2, 3, and 5: APPROVED, no finding. Slice 4: REVISE.

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| 4-F1 | high by the reviewer | FT03 | `tab-sync.ts` uses the message of another tab without a check of its shape. A wrong one makes the tab load again and drops a draft | accepted as medium: only a page of our own origin can send on this channel. The real case is a tab of an older release beside a new one. Fixed in `7e76bbf` |
