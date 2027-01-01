# CODE review, round 3: the findings of the UAT

Range: `ddfb089..1fca24f` · Date: 2027-01-01 · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code

Verdict: REVISE

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| F1 | medium | `use-room-below.ts` subtracts the scroll although the rectangle holds it already, so a scrolled page leaves room below the chart | rejected: with a page top `t` and a scroll `s`, the rectangle gives `t - s`, and the room is `h - (t - s) - s = h - t`, the room of the unscrolled page. So the height does not change while a person scrolls. The page scrolls only when the window is too low for the minimum of 420 px. Case 1 of the last browser check covers it |

The cache writes, the close after a save, and the users of `FormPanel` in both apps have no finding.
