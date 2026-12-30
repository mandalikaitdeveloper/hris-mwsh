# Dev Flow Setup Implementation Plan

**Goal:** Give HRIS one complete development flow: documents, skills, prompts, and check scripts.

**Architecture:** The core documents and rule IDs are written first and act as the contract. The skill
groups follow with disjoint file ownership. The check scripts then prove that names, paths, and routes agree.

**Tech Stack:** Markdown, Bun scripts (TypeScript).

**Spec:** `docs/superpowers/specs/2026-12-30-dev-flow-setup-design.md`

**Execution:** the main session owns T1, T2, T7, and T8. Subagents write T3 to T6 in parallel after T2.
The owner approved the start on 2026-12-30.

## Global constraints

- Documents, skills, and scripts only. No application code, no push.
- No file names another repository of the owner or says that its content came from one.
- Docs, skills, and scripts in English. UI text and replies to the user in Indonesian.
- Planned parts are marked as planned. No invented HR business rule: write it as an open decision.
- Two web apps: `apps/hr-web` and `apps/employee-web` (ADR 0005).
- Rule IDs: backend G, C, A, E, D, H, S, T, J. Frontend FA, FT, FD, FF, FU, FS, FQ.
- `AGENTS.md` at most 32768 bytes. Each skill description at most 1024 characters, all at most 11000.

## Review focus

1. A Rust, Svelte, Hono, or Prisma instruction that survived in a skill. Test: stack grep in T7.
2. A path, script, or skill that a document names but that does not exist. Test: `check:refs`.
3. A rule ID cited by a skill but absent from the catalog. Test: `check:refs`.
4. A name of another product or organization in a document. Test: identity grep in T7.
5. Two files that give different values for one port, database, or command. Test: review in T8.

## Tasks

- [x] **T1 Decisions.** `docs/architecture/*.md`, `docs/product-context.md`.
      Verify: each ADR has Status, Context, Decision, Consequences, Revisit when.
- [x] **T2 Entry documents.** `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `POLICY.md`,
      `docs/ai-development-flow.md`, `docs/team.md`, `.claude/`, `.gemini/`, root `package.json`.
      Verify: size limit; flow and `AGENTS.md` agree.
- [x] **T3 Process skills and prompts.** `.agents/prompt-*.md` and the process skills.
      Verify: the workflow contract names only existing skills.
- [ ] **T4 Backend skills.** `.agents/skills/backend-*`, with the Go rule catalog.
      Verify: Go examples pass `gofmt -e`; no term of another backend stack.
- [ ] **T5 Frontend skills.** `.agents/skills/frontend-*`, with the TanStack Start rule catalog.
      Verify: no term of another frontend stack.
- [ ] **T6 Design and conventions.** `docs/DESIGN.md`, `docs/conventions/`, `docs/testing/`, folder
      README files, and the shared skills (`rbac`, `live-updates`, `import-pipeline`, `export-csv`,
      `print-report`, `file-upload`). Verify: every skill they name exists.
- [ ] **T7 Check scripts.** `scripts/*.ts` with tests. Verify: `bun test scripts/`, `check:workflow`,
      `check:refs`, `check:skills`, stack grep, and identity grep pass.
- [ ] **T8 Final review and switch.** Read across the set for conflicts, fix, set the `superpowers` plugin
      to off in `.claude/settings.json`. Verify: all T7 commands pass again on the final commit.
