# Coverage, requirement quality, questions, and Ready

`feature-discovery` steps 4–7 use this file. The categories extend the Spec Kit `clarify`
taxonomy with the domain and the law of this product (`sources.md`).

## 1. Coverage categories

Each row of the module `Coverage` table has one status: `Clear` (with its source), `Partial`,
`Missing`, or `N/A` (with a reason).

| # | Category | Clear when the docs state |
|---|---|---|
| CV1 | Problem and outcome | The problem, who has it, the outcome, and the success signal |
| CV2 | Actors, app, Company scope | Each actor, its app (`hr-web` or `employee-web`, ADR 0005), the mode in `hr-web` (Company or Group, ADR 0008), its permission keys, and its row scope (S01, S05, S09). A Group item names its setup reason |
| CV3 | Scope and non-goals | What is in, what is out, and why |
| CV4 | Rules and examples | Each rule (`BRn`) with at least one example (`ACn`), negative cases included |
| CV5 | Data, lifecycle, delete strategy | The entities, the Company or Group that owns them, the retention, and the delete strategy (D11) |
| CV6 | States and transitions | Each status, each allowed transition, and who can trigger it |
| CV7 | UX flow and list mode | The screens, the main path, the empty and error states, and the list mode per screen (FD04) |
| CV8 | Edge, failure, and abuse cases | Concurrency, repeats, wrong order, partial failure, and the `Abuse cases` rows |
| CV9 | Integrations and background work | External services, mail, jobs, and what happens when each fails (J01–J03) |
| CV10 | Non-functional, privacy, compliance | Limits, volume, and audit (S02). **Personal data:** each kind with its purpose, permission, retention, and receiver; a new kind adds a row to the register of `docs/conventions/privacy.md`. **Law:** each legal rule with its current official source, article, and the date read; the owner confirmed it |
| CV11 | Impact on modules and the contract | The modules, callers, and contract changes affected (H06), from the findings |
| CV12 | Terminology | Every term exists in `docs/product-context.md`, or the user approved a new one |
| CV13 | Completion signal | The acceptance criteria that prove done; each one is testable or a UAT case |

## 2. Requirement quality

Check each `BRn` and `ACn` row (ISO/IEC/IEEE 29148). Fix a row that fails, or ask about it.

| Quality | Test |
|---|---|
| Necessary | Removing it leaves a gap in the outcome |
| Singular | It states one rule or one result |
| Unambiguous | One reading only; no "fast", "easy", "user-friendly", or "etc." |
| Complete | The reader needs no other text to apply it |
| Feasible | The stack and the open decisions in `AGENTS.md` allow it |
| Verifiable | A test or a UAT step can prove it |
| Traceable | It names its source: a user answer, a doc, or a URL |

## 3. Question format

```text
**Q<n> — <category>: <full question ending in "?">**
Kenapa penting: <one sentence: what the answer changes>
1. <recommended default> (rekomendasi) — <reason> [<source or [Guessing]>]
2. <option> — <trade-off>
3. <option> — <trade-off>
```

- Write the question in Indonesian (`AGENTS.md` → Language). Keep code terms as they are.
- Ask through the question tool: the question text holds "Kenapa penting", each option holds its
  trade-off, and the recommended option comes first. Use the text form above only without such a tool.
- Never ask a question that a finding or a source already answers.

## 4. Definition of Ready

All of these hold before the Ready stop:

- [ ] `Problem and impact` names the problem, the actors, the outcome, and the success signal.
- [ ] Every coverage category is `Clear` or `N/A`, or the user said "cukup" and each open item
      is an `ASSUMPTION` row.
- [ ] Every `BRn` has at least one `ACn` example and passes §2.
- [ ] Every question is answered or is an `ASSUMPTION` row.
- [ ] Each `Practice:` default has a source, or the question said `[Guessing]`.
- [ ] Personal data, money, a balance, permissions, imports, exports, or Company data → the
      `Abuse cases` rows exist (`module-documentation` rule 6).
- [ ] Each kind of personal data has a purpose, a permission, and a retention period.
- [ ] Each legal rule has an official source with its date, and the owner confirmed it.
- [ ] Each action states its app, and in `hr-web` its mode. No operational rule reads several Companies.
- [ ] The feature fits the tier. If not, propose the split or the higher tier now.
