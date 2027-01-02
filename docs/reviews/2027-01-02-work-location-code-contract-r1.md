# CODE review, track contract, round 1: work locations

Commit: f8e1e104c74ac8019304127fc416bb038e4948cb · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium, one session per
slice · Builder: claude:sonnet · Base: `b62e0eb` · Containment: the seven reviewer worktrees stayed clean at the commit

Verdict: REVISE

| Slice | Files | Verdict |
|---|---|---|
| A | migrations, region load, provider | APPROVED |
| B | tests of the migrations, `testkit` | REVISE (B1) |
| C | service, repository, SQL, errors | APPROVED |
| D | routes, handlers, DTO | REVISE (D1) |
| E | the two searches, settings | APPROVED. It read `service_search.go` to line 91 of 102; round 2 covers the rest |
| F | HTTP tests of the module | REVISE (F1) |
| G | setup summary, keys, `company/dto.go`, contract | APPROVED |

| Id | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| B1 | medium | T06 | `testkit/db.go:47`: two packages that clone one template at once can fail | rejected. PostgreSQL refuses only when a session is connected to the template, and `NewDB` connects to another database. 120 clones, 12 at a time, gave 829 overlapping pairs and no error |
| D1 | medium | H02 | `location/dto.go:112`: five optional fields accept null, but the contract does not say so | fixed in `a424111`: the type of each field names null, and the 422 paths stay. The list of `time_zone` itself holds no null |
| F1 | medium | T02 | `location/access_http_test.go:66`: no case without the key sends an empty body | fixed in `d96845d` |

The packages `geocode` and `geozone` have their own approved review (`…-code-be-geo-r2.md`); only three comments changed since.
Limitations: static review; the reviewers ran no test. The orchestrator ran the tests and the static gate, green.
