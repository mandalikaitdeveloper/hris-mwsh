# 0008 Group, Company, and the active context

Status: Accepted 2026-12-30. The model is the owner's decision. The transport is the technical proposal below.

## Context

One organization owns several companies. HR management prepares several companies at once. Daily HR work
belongs to one company.

## Decision

The owner decided:

- One deployment is one **Group** (UI: "Grup"). It holds several **Companies** (UI: "Perusahaan").
- Operational modules, for example attendance, leave, and payroll, work strictly inside one Company.
- The Group mode holds setup work only: work that prepares several Companies without entering each one.
- A check that compares employees, for example a duplicate, looks inside one Company only.

Technical part:

- `hr-web` keeps the active context in the URL of the page, so each browser tab has its own. It is never global state.
- The web server sends it to the API as `X-Company-Id`. The value is a claim, not a proof: the API checks on
  each request that the Account may work in that Company. Otherwise it answers 404.
- `employee-web` has no active context. The API takes the Company from the Employee of the session.
- A Group operation is a separate operation with its own permission key. It names the Companies it changes and
  runs one transaction per Company, with the four exceptions of ADR 0025. No operation reads operational data across Companies.

## Consequences

- Every design states for each `hr-web` screen: `company` or `group`. A group screen needs a setup reason.
- Query keys carry the active context (FA06).

## Revisit when

- The owner asks for a report across Companies. That needs its own decision. [ADR 0028](0028-numbered-lists-and-reports.md) decides it for Accounts and
  Companies only.
