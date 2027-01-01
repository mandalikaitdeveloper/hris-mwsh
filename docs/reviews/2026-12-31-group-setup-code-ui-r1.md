# CODE review, track ui, round 1: Group setup

Reviewed commit: `39b58f676da2cbf9d3bfce54483273ab2a7fbb68`, the range `8bd7dac..HEAD` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, three slices · Author: Claude Code (`claude:sonnet`)

Slices 1 and 3: REVISE. Slice 2: BLOCKED, because the prompt named one commit and not the range; the repeated slice: REVISE.

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| UI-1 | medium | DS-O04 | A schema issue without a field blocks the button without a reason | rejected: `blocked` is `busy or unchanged or open.length > 0` (`packages/web-core/src/submit-state.ts`). An issue without a field leaves `open` empty, so the button stays open and the submit shows the message |
| UI-3-1 | medium | ARIA | The trigger of the combobox has no `aria-expanded` | rejected: a probe on 2026-12-31 rendered it with `aria-expanded` false and true, `aria-haspopup="dialog"`, and `aria-controls` when it is open. Radix adds them |
| UI-2-1 | medium | DS-B05 | The expand button of a tree row has no Tooltip | accepted: `e913271` |

The coordinator read the fix and reran the tests: 124 of 124. The whole-branch review reads it again.
