# CODE review, round 2: the Group roles in the chart

Range: `7d20f15..ddfb089` · Date: 2027-01-01 · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code

Verdict: APPROVED

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| F1 | low | An unknown Company id in `of` starts one request before nothing opens | rejected: the API decides and answers 404 (S09). The list of choices holds 20 Companies, so a check against it would close a valid panel |
| F2 | low | The test helper `test/frame.tsx` still knows the routes `/group/roles` | accepted: with the next fix in `hr-web` |
