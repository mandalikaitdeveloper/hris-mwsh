# Gate Protocol: Security Review and Code Review

`backend-security-review` and `backend-code-review` share this protocol. Each skill keeps its own checklist and report format.
`docs/ai-development-flow.md` §5 and §7 win when a text differs.

## Position

implementation with tests → **security review** (building session) → **code review** (another model family) → `backend-verify`

- Standard and Full: both gates are fixed. Bug: the code review is fixed too, unless the report holds `Review: none (user decision)`.
- Fast: no code review gate. A Fast or Bug change of code in `apps/` still gets the security checklist on its diff (flow §2.1).
- A gate runs once per complete track. No review per task or per layer.
- A gate records its findings, gives each one a disposition, and continues. It does not wait for the user. It stops only for a
  blocker of
  flow §5: a high finding that the fix cannot close, a review cap with high or medium findings open, `BLOCKED`, or a reviewer
  failure twice.

## Reviewer and modes

- The code reviewer is the plan's `Code reviewer`, of another model family than the builder (`.agents/prompt-review.md`). A
  self-review never
  closes the gate. When you review code that you wrote, say so, and be stricter.
- Round 1 reads the whole track. A later round reads the diff since the last reviewed commit and the open findings. The first
  `APPROVED`
  closes the gate.
- Modes:
  - **Pending change**: `git diff` and `git diff --staged`, or `git diff <base>...HEAD`.
  - **Files**: the named files, and the module files that they depend on.
  - **Snippet**: only the pasted code. Say which rules you could not check.
- A read-only reviewer runs no tool. The author runs the checks and puts the output into the review spec.
- In team mode, `docs/team.md` names the reviewer of each position.

## Severity

- 🔴 **Critical**: a MUST or MUST NOT rule is broken, or a gate was skipped.
- 🟡 **Should fix**: a SHOULD rule without a reason comment, or a real maintenance risk.
- 🟢 **Nit**: style that no rule covers. A nit never blocks.

In the review records, 🔴 is `high` and 🟡 is `medium` or `low`, by its consequence.

## Findings

- Each finding has a location, a rule ID, a consequence, and a fix. Without a consequence it is not a finding.
- Read the code before you claim it is missing. Quote the line. Mark a guess as **[Likely]**.
- Report all findings in one round. Do not hold some back for the next one.
- Do not report what the linter or the script already reports; name the failed command once.
- The reviewer gives the verdict. The author fixes.
- Dispositions: `accepted` (with the commit of the fix and its test) or `rejected` (with the evidence). "Later" is not a
  disposition; an
  accepted finding outside the scope becomes a row in the plan or a question to the user.

## Records

Write the record that `feature-execute` names in `docs/reviews/`. A security record holds the scope, the findings with rule IDs,
the fix of
each one, and what was checked again after the fix. Status `PASS` means that no finding is open. After the approved commit, only review
records and ledger rows may follow (`POLICY.md`).

Outside a gate, when the user asked for a review, end with the question "Saya terapkan perbaikannya?" through the question tool.
