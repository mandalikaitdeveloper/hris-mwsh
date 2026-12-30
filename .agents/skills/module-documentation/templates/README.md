# <Module name>

Status: planned (<plan path>) | implemented
Code: `apps/api/internal/modules/<module>/`, `apps/<app>/src/features/<module>/`
Apps: hr-web | employee-web | both · Modes in hr-web: company | group (<setup reason>)
Plans: [YYYY-MM-DD-<topic>](../../plans/YYYY-MM-DD-<topic>.md)

## Purpose

<2–4 sentences: the problem this module solves and for whom. Use the terms from docs/product-context.md.>

## Problem and impact

<From `feature-discovery` step 1: the problem, who has it, the outcome, the success signal, the non-goals, and the
affected modules and data.>

## Codebase findings

<From discovery (`docs/conventions/discovery.md`): exists, reuse, affected, not found, practice with sources,
recommendation. Evidence as `path:line`.>

## Actors and permissions

| Actor | App | Mode | Can | Permission key | References (S27, `rbac`) | Row scope (S05) | Status |
|---|---|---|---|---|---|---|---|
| <HR role> | hr-web | company | <action> | `<key>` | <choices from other modules, or –> | the active Company | planned |
| Employee | employee-web | own rows | <action> | session only | – | own rows | planned |

## Personal data

One row per kind (`docs/conventions/privacy.md`). Write "None" when the module holds none.

| Data | Purpose | Permission to see it | Kept for | Who receives it |
|---|---|---|---|---|
| <kind> | <why the product needs it> | `<key>` | <period, confirmed by the owner> | <who> |

## Legal sources

Delete this section when no rule comes from the law.

| Rule | Source (number, article, URL) | Read on | Confirmed by the owner |
|---|---|---|---|
| BR1 | <official source> | YYYY-MM-DD | <date, or "open"> |

## Scope

In scope:
- <capability>

Out of scope:
- <capability and why>

## Business rules

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | <rule, one sentence> | service / DB constraint / form | planned |

## Acceptance criteria

| ID | Rule | Given / when / then | Screen | Covered by |
|---|---|---|---|---|
| AC1 | BR1 | Given <state>, when <action>, then <result> | <route, or `-`> | <test name or "visual"> |

## Abuse cases

Required by `module-documentation` rule 6. Delete this section otherwise. Each row becomes one test (T11). The rows
below are examples; keep the ones that fit.

| ID | Case | Attack | Expected result | Rule | Test | Status |
|---|---|---|---|---|---|---|
| AB1 | Server-owned field | The body holds `status` or a balance | 422 `validation_failed`, or the field has no effect | S10 | <test name> | planned |
| AB2 | Double submit | Same `Idempotency-Key` twice, or in parallel | One effect, replayed response | S11 | <test name> | planned |
| AB3 | Race | 20 parallel changes of one record | One success, others 409; the invariant holds | D12–D14 | <test name> | planned |
| AB4 | Other Company | An actor of Company B requests an id of Company A | 404 `not_found`; not in the list | S09 | <test name> | planned |
| AB5 | Other person | An employee requests a record of another employee under `/me/*` | 404 `not_found` | S05 | <test name> | planned |
| AB6 | Wrong audience | An employee session calls `/hr/*` | 401 `unauthenticated` | S20 | <test name> | planned |

## SOP decisions

Only rules where the design makes a choice.

| Rule | Decision | Reason |
|---|---|---|
| D11 | <hard, soft, or never> | <reason> |

## Coverage

From `feature-discovery` step 5 (`feature-discovery/references/coverage.md` §1).

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear / Partial / Missing / N/A | <user, `path:line`, URL, or the N/A reason> |

## Clarifications

### Session YYYY-MM-DD

- Q: <question> → A: <answer> (user | default)
- ASSUMPTION: <open item> → <default that applies>; the start bundle shows it

## Ready

Ready: <YYYY-MM-DD, user> — the Definition of Ready holds (`feature-discovery` step 7).

## Open questions

- <question> — owner: <user | agent>, blocks: <what>
