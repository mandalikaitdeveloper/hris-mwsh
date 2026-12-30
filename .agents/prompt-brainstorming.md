# Design and Planning Prompt

Use this template to design and plan a change of any tier with one agent, in any CLI (Claude Code, Codex CLI,
OpenCode, AGY CLI). Replace the bracketed values. Delete reference lines you do not use.

For several agents, use `.agents/prompt-pipeline.md` instead. A Fast or Bug change writes a plan mini, asks the
Plan stop, and then continues (`AGENTS.md` → Workflow → Fast path). No code before the user approves the plan
(`docs/ai-development-flow.md` §5 → Plan gate).

```text
I want to design [feature / module / change] with this scope: [short scope].

Goal:
- [problem to solve]
- [result the user or the system must see]

Initial scope:
- Backend (apps/api): [yes / no / unknown]
- Frontend: [apps/hr-web / apps/employee-web / both / no / unknown]
- Mode in hr-web: [one Company / Group, with the setup reason / unknown]
- Data, API contract, jobs, integrations: [describe or "unknown"]
- Personal data: [kinds or "unknown"]
- Non-goals: [what is out of scope]

References:
- Existing module docs: [docs/modules/<module>/ or empty]
- Domain notes or tickets: [path or empty]
- Existing code: [path or empty]

Follow docs/ai-development-flow.md. Required:

1. Read AGENTS.md and docs/product-context.md. Then run discovery (docs/conventions/discovery.md).
   Lead with the recommendation that the findings support.
2. State the tier (Fast, Standard, Full, Bug) and the reason in one line. If Fast, run `start-feature`
   steps 0-3, write the plan mini (`feature-plan`), render the board, and ask the Plan stop. Otherwise run
   `start-feature`: step 0 states the job type and the branch, and step 4 asks the run shape (pipeline or
   inline) and the roster before the design.
3. Run `feature-discovery`. Frame the problem and its impact. Research the business practice and the law with
   current sources and dates. Name the weak points of my idea. Map rules and examples. Ask me in rounds of at
   most 4 questions, in the question dialog, each default with a source. Stop when the coverage list is Clear
   or I say "cukup". Then ask the Ready stop. I decide every business rule.
4. Run `feature-design`. Ask me only the open design choices, each with a sourced default. State the app (hr-web or
   employee-web) of each screen and operation, and the mode (Company or Group) of each hr-web item. Write
   docs/modules/<module>/ with `module-documentation`: the complete folder on Full, the delta on Standard. Commit. Full: run the DESIGN
   review now.
5. Run `feature-plan`. Write docs/plans/YYYY-MM-DD-<topic>.md with the task table (REQUIRED SKILL, rule IDs,
   Verification, depends-on), the ownership table, and `## Execution Context`. Copy the roster answers from
   `start-feature` step 4. Keep `PENDING` for what is not decided yet (always `Execution mode`). No pasted code.
   Commit. Run the PLAN review (Full) or the DESIGN+PLAN review (Standard). Render the board.
6. Ask the start bundle in ONE dialog: list every ASSUMPTION, approve the design and the plan together, and

   Execution mode?
   1 = Full execution — run to the end. Stop only for a real blocker.
   2 = Step-by-step — stop before every task.

   Record my answer in the plan. Then continue with .agents/prompt-execution.md.
```

## Agent response contract

- Start with what the code and docs already answer ("Known").
- Ask questions in rounds of at most 4, each with a sourced default. Never one question per message.
- Do not invent requirements. Record each answer, and each assumption as an `ASSUMPTION` row, in `Clarifications`.
- Do not propose other modules or a backlog. The owner names the next module (`docs/prd/README.md`).
- If the scope touches an open decision in `AGENTS.md` → Open decisions, put it in the round. Do not choose silently.
- No design on Standard or Full before the Ready stop. No implementation before the start bundle or the Plan stop
  is approved.
