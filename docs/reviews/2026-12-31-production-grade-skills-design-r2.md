# Review: production-grade skills, DESIGN, round 2

- Reviewed commit: the fixes of round 1 on top of `000d1b8` (the delta without `docs/reviews/`)
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. Two medium findings

```text
Verdict: REVISE
Summary: One security gap leaves Argon2 verification cost unbounded. Added Claude permissions also allow bulk staging without approval, so round 1 finding F3 rejection lacks a valid fix.

Round 1 findings:
- [core F1]: fixed - Flow §5 and execution guidance hand approved plan minis to chosen executor session.
- [process F1]: fixed - Lessons commands use Bun; remaining `node` shebang does not prescribe a command.
- [process F2]: fixed - Cleanup command now matches harness.
- [be-data F1]: fixed - Test matrix covers each listed `/hr` operation; `/me/profile` has separate test.
- [be-gates F1]: fixed - Decoder reads stored Argon2 parameters and reports stale hashes.
- [be-gates F2]: fixed - Race guidance limits one-success expectation to calls competing for same record or balance.
- [fe-rules]: rejection valid - No round 1 finding.
- [fe-example]: rejection valid - No round 1 finding.
- [ui F1]: fixed - Labels use “Berkas.”
- [scripts F1]: fixed - Path check rejects lexical paths outside repo.
- [scripts F2]: fixed - Walker skips symlink entries.
- [scripts F3]: rejection not valid - New allow entries permit broad staging; branch-finish check happens after commit and does not enforce the prohibition at commit time.
- [scripts F4]: fixed - Skill-load checks now cover all prefixes.

Findings:
- id: F1
  severity: medium
  rule: S22
  path: .agents/skills/backend-auth/references/implementation.md:146-150
  evidence: `decode` accepts any nonzero `p.time` and `p.threads`, and only caps memory. A stored hash with very high time cost reaches `argon2.IDKey` at line 132, allowing a damaged row to consume excessive CPU during sign-in.
  fix: Strictly parse the full parameter field and reject costs outside explicit supported bounds or tuples before calling `argon2.IDKey`.

- id: F2
  severity: medium
  rule: -
  path: .claude/settings.json:119-122
  evidence: These entries are in `permissions.allow` and authorize `git add -A`, `git add --all`, and `git add .` without approval. This repeats the bulk-staging risk from round 1 F3; `branch-finish` checks run later and do not prevent staging or committing on `main`.
  fix: Remove broad staging allow entries. Require approval for broad staging and commits, or constrain commands and enforce branch checks before commit.

Coverage: Read `AGENTS.md` fully; round 1 review and dispositions; all 651 delta lines in windows of 200 lines or fewer; relevant context in changed auth, test, workflow, script, and permission files.
Limitations: Static DESIGN review only. Did not run tests or gates; application code does not exist at this stage.
```

Dispositions:

- F1: accepted. `decode` refuses a memory, time, or thread cost outside its limits, and text after the numbers. The test covers each limit.
- F2: rejected, with one addition. The four entries are in `permissions.ask`, not in `permissions.allow`
  (`bun -e` on `.claude/settings.json` lists them there), and `ask` wins over `allow`. A permission pattern cannot see the branch, and a question
  per commit would stop each task of a full execution. `git commit` is local and reversible. Added: `feature-execute` §1 runs
  `check-protected-branch.ts` before the first commit, so the check no longer waits for `branch-finish`.

An automated security check of the same commit found that a skipped symbolic link hides code from the checks. Accepted: both rule scripts now
report each link as a hit, with tests.
