# Discovery

Every design or plan starts from the real codebase and from known practice, not from memory or guesses. This file owns
the discovery step. `feature-discovery` step 2, `feature-design` step 1, `feature-plan` step 1, and
`.agents/prompt-brainstorming.md` link here. `bug-fix` uses the same tools to trace a cause.

## When

| Job | Discovery |
|---|---|
| Standard and Full (`feature-discovery`) | All of it, before the first question round |
| Standard and Full (`feature-design`, `feature-plan`) | Codebase only, for the design choices; the research is done |
| Bug tier (`bug-fix`) | Codebase only, along the failing path |
| Fast tier, `chore`, `docs` | The files you edit; one line of findings in the plan mini's `## Design` |

## 1. Codebase

Answer these with evidence (`path:line`) before you ask the user anything:

1. What exists for this domain now: modules, tables, migrations, endpoints, screens, jobs.
2. Which shared primitives the change can reuse:
   - backend: `apps/api/internal/platform/`;
   - frontend: `packages/ui`, `packages/web-core`, and the `src/lib/` and `src/components/` of the app.
3. Which permission keys, error codes, and DTOs exist that the change must follow.
4. Which other modules and which client apps use the code you will change. `/me/*` also serves later native apps
   (ADR 0005).
5. What is missing: write "not found" for each item that you searched for and did not find.

The backend has code since 2026-12-31: `internal/modules/auth` is the nearest module. The web apps have the
feature `session` and the frame. For a layer that no feature shows yet, the pattern of the skill is the evidence. Say so in the findings. Do not search other folders of the machine for an example.

Tools, in this order:

| Tool | When | Command |
|---|---|---|
| CodeGraph MCP | The `codegraph` MCP server is connected | `codegraph_explore` for "how does X work"; `codegraph_callers`, `codegraph_impact` before you change a symbol |
| CodeGraph CLI | `.codegraph/` exists | `codegraph query <name>`, `codegraph callers <symbol>`, `codegraph impact <symbol>`, `codegraph affected <files>` |
| Text search | No index, or to confirm a hit | `rg`, `git ls-files` |

The index is local and gitignored. Create it with `codegraph init` and refresh it with `codegraph sync`, from the repo
root. Each worktree has its own index. If a command is denied, use text search and say so in the findings. Do not widen a
permission to get past it.

A read-only reviewer may have no shell. It checks reuse with Grep and Read, against the findings that the author wrote.

## 2. Research

Research is required in `feature-discovery`, and in any job that adds a business rule, a workflow, or a library. Find
known practice first:

- the norm of HR work for this task, and how such a feature usually fails or is abused;
- the law and the regulation that apply: labor, tax, social security, and personal data (`privacy.md`);
- the official docs of the library at the version in `AGENTS.md` → Stack.

Rules for a legal source:

1. Cite the regulation, the article, the URL, and the date of the check. Read the text at an official source
   (`peraturan.bpk.go.id`, or the `jdih` site of a ministry). An article of a law firm is a pointer, not the source.
2. Check that the regulation is still in force and which one changed it.
3. The owner confirms the rule before a design uses it. Never write a rate, a quota, or a limit from memory.
4. A rate or a limit that a regulation sets is data with a start date, not a constant in code.

Use the source order in `feature-discovery/references/sources.md`. Every default that a question proposes has a source,
or the question marks it `[Guessing]`. Cite title and URL in the findings. A source never overrides
`docs/product-context.md` or a user decision: list the conflict as a question.

Run a code example at the installed version before you write it into a skill or a rule. A scratch folder is enough.

## 3. Memory

Agent memory (Claude auto-memory, `.remember/`) is private to one agent and one machine. Other agents cannot read it.

- Read it as a hint only. Check every hint against the repo.
- A decision that still holds and is not in the repo goes into the repo docs in the same change:
  `docs/product-context.md`, an ADR in `docs/architecture/`, or the module docs.
- Never make a skill step depend on memory.

## 4. Shared code

- One use stays local. The second use moves the pattern into the shared place.
- Backend: code without a business term goes to `internal/platform/`. Code with one belongs to the module that owns the
  data, and others call its exported service (A02).
- Frontend: a part that knows no app goes to `packages/ui` (visible) or `packages/web-core` (logic). Session, navigation,
  shell, and routes stay in their app, even when both apps have the same lines (ADR 0005).
- A business rule never moves into a frontend package. It belongs to the API.

## 5. Output: "Codebase findings"

Write the findings once, where the reviewer will see them:

- Standard and Full: the `## Codebase findings` section of `docs/modules/<module>/README.md`.
- A change without a module folder: the `## Discovery` section of the plan.
- Fast, `chore`, `docs`: one line in the plan mini's `## Design`.

```markdown
## Codebase findings

- Exists: <thing> (`path:line`)
- Reuse: <primitive> for <need> (`path:line`)
- Affected: <module or symbol> calls <changed symbol> (`path:line`)
- Not found: <thing searched for>
- Practice: <norm or library guidance> (<source title>, <URL>, checked YYYY-MM-DD)
- Recommendation: <the approach you propose and why, one line each>
```

The DESIGN and PLAN reviewers check this section. A design that adds code which already exists is a finding.
