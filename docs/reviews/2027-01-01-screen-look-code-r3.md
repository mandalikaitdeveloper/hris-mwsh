# CODE review, round 3: the findings of the UAT

Range: `ddfb089..1fca24f` · Date: 2027-01-01 · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code

Verdict: REVISE

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| F1 | medium | `use-room-below.ts` subtracts the scroll although the rectangle holds it already, so a scrolled page leaves room below the chart | rejected: with a page top `t` and a scroll `s`, the rectangle gives `t - s`, and the room is `h - (t - s) - s = h - t`, the room of the unscrolled page. So the height does not change while a person scrolls. The page scrolls only when the window is too low for the minimum of 420 px. The browser recheck (run 4, X9 of `docs/uat/2027-01-01-screen-look.md`) shows the page without a scroll at 1440x900 and the minimum at 1280x800 and 1280x600; it did not measure the height during a scroll |

The cache writes, the close after a save, and the users of `FormPanel` in both apps have no finding.
