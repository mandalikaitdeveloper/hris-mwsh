# DESIGN review, round 1: employee record

Commit: 8781bbe419052e1d03d315ddad5a2dbe7451701a · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium, three slices ·
Author: Claude Code · Containment: the reviewer worktree stayed clean at the commit

Verdict: REVISE (each slice)

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| 1-EMP-01 | medium | D13, D14: the constraints and locks have no names | accepted: `data.md` → Named constraints, `flow.md` → Locks |
| 1-EMP-02 | medium | D13: the model does not show the binding of Account and Employee | accepted: `account_employees` in the model and in Tables |
| 1-EMP-03 | medium | BR31: AC33 checks three values only | accepted: `data.md` → Erasure, AC33 |
| 1-EMP-04 | medium | BR6: AC6 reads as if nothing is stored | accepted: AC6 |
| 2-F1 | medium | D12: a taken back end cannot bring deleted rows again | accepted: they stay deleted, and the sheet names them before the save |
| 2-F2 | medium | D14: an add takes the lock of the numbers before the Account and the structure | accepted: one order for every operation |
| 2-F3 | medium | A02: the add never binds the Account | accepted: the sequence, and the calls of `auth` |
| 3-E1 | medium | S27: a proposal needs the key for the numbers | accepted: an own read of the masked bank account, and the key stands alone |
| 3-E2 | medium | DS-M07 against the exception of S11 | accepted: an own row in SOP decisions, and the texts |

Coverage: every file of the module, ADR 0031, the named parts of ADR 0015, 0016, 0017, and 0025, `privacy.md`, the docs of `auth` and `organization`, the named
services, and the rules D, S, A, J, H, and DS. Limitations: static review; the legal sources and the branch of `location` were not checked.
