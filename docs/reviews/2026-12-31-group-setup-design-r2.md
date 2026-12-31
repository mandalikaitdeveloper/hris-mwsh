# DESIGN review, round 2: Group setup

Reviewed commit: `60ce1051678031be7e23b5508f54a5158b82315e`, the delta since `6cda19f` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, two slices · Author: Claude Code

| Slice | Verdict |
|---|---|
| Organization | APPROVED, no finding |
| Company and file storage | REVISE |

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| C-F2 | medium | D09 | The exception for the setup summary has no approval | accepted: ADR 0025 now names the exception, its four callers, the limit, and the test. The user approves the ADR in the start bundle |
| R2-F1 | medium | S02 | The start of an upload writes a row without an audit entry | accepted: `company.logo_upload_started` |
