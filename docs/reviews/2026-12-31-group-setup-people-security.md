# Security Review: people of the HR app and the setup summary (T7, T8, T21)

Date: 2026-12-31 · Gate: `backend-security-review` · Author: `claude:opus-5.6`, the session that built the code
Scope: `a10eeda..9f7eaaa` for T7 and T8, `050f135` for T21: the module `auth`, `SetupState` of `organization`, `cmd/seed`, and the wiring of the holder names
Status: closed. P1, P2, and P5 are fixed, P3 and P4 are accepted risks. See "Dispositions"

Operations reviewed: 16. 6 for people in the Company mode, 8 in the Group mode, `GET /hr/group/setup`, and `GET /hr/session`. Also the 9 existing operations for
links, sessions, and the second factor, because the check of their target changed.

## Findings

No high finding.

| ID | Severity | Location | Rule | Finding and consequence | Proposed fix |
|---|---|---|---|---|---|
| P1 (fixed, `068814c`) | medium | `service_people.go`, `ChangeAccount` | S15, BR17 | Adding a person has a limit of 30 per minute, but `PATCH` has none. A holder of `account:write` sends one address after the other for one person and reads from 409 `email_taken` which addresses have an Account somewhere in the Group. A free address is saved, so the version rises and the audit log shows the attempts. The background review of the commit found it too | Count a `PATCH` that sends an email in the same counter as an add. That adds 429 and 503 to `change-account` and `change-group-account`, which is a contract change |
| P2 (fixed, `881b0e9`; owner, 2026-12-31: a link for a person with Company rights also needs `organization_setup:grant`) | medium, older than this job | `service_target.go`, `mayTouch`, Group branch | S14, BR18 | For a Group actor the check compares the Group keys only. A holder of `account_setup:access` without `organization_setup:grant` can issue a reset link for a person with strong rights in a Company, open the link, and set the password. If the person has no second factor yet, the actor also sets that up and works with those Company rights. `flow.md` of `auth` allows the link on purpose, and `TestAGroupActorServesEveryAccountWithinTheGroupKeys` fixes it. BR18 is newer and asks for its own right to give Company rights | The owner decides. Either accept the rest risk in `flow.md`, or ask for `organization_setup:grant` when the target holds a Company right |
| P3 (accepted risk: it names no Company) | low | `dto_people.go`, `AccountProfile.Version` in the Company mode | BR17 | Each change of a Jabatan or the Group role raises the one version of the Account. HR of PT A sees it rise without a change in PT A, and can conclude that the person has access elsewhere. It names no Company | Accept it, or give the Company mode an opaque version, for example a keyed hash of the Account, the Company, and the number |
| P4 (accepted risk: 74 random bits) | low | `repository_people.go`, `placeOf` | S09 | A made-up cursor with the id of an Account of another Company gives a page, and an unknown id gives 422. So the answer confirms an id, and the page shows about where the name sorts. An id is a UUID v7 with 74 random bits, so nobody guesses one **[Likely]** no real use | In the Company mode, sign the cursor, or answer an unknown id with an empty page |
| P5 (fixed, `08b7e5d`; owner, 2027-01-01: an unused link ends when the person gains a right) | medium | `service_people_roles.go`, `GiveAccountRole`; `service_access.go`, `usePasswordLink` | S14, AB7 | The rights are checked when the link is issued, not when it is opened. A Group actor with the link right alone issues a link for a person without a right and keeps it. The person then gets a Jabatan with rights, and the old link still sets the password: an activation link for 24 hours, a reset link for 1 hour. A right that is added to a Jabatan the person already holds has the same effect. The automated review of `881b0e9` found it | Void the open links when a person gains a right, or check the issuer again when the link is opened. Both also end the honest activation link of a new person. Neither stops an actor who opens the link at once and waits with the password |

### Dispositions

- **P1, fixed in `068814c`.** A `PATCH` that sends an email counts in the counter of an add: 30 per minute per Account together, before the transaction. A
  refused change counts too, and a name alone does not. Both operations declare 429 and 503. Tests: `TestAChangedEmailCountsWithTheAdds`,
  `TestAChangedEmailWithoutALimiterAnswers503`, both in the two modes.
- **P2, fixed in `881b0e9`.** In the Group mode, a link for an Account with a right in some Company also needs `organization_setup:grant`. A right in an
  inactive Company counts, because it works again after the activation. That right of the actor and the rights of the target are read after the lock (L001). Tests:
  `TestAB7ALinkForAPersonWithCompanyRightsNeedsTheRightToGive`, `TestALinkThatWaitedReadsBothRightsAgain`. The activation link of a new person already
  followed the rule: `TestTheActivationLinkOfAnAddFollowsTheRuleOfALink`. `TestAGroupActorServesEveryAccountWithinTheGroupKeys` now states the new rule.
- **P3 and P4**: accepted risks, no change.
- **P5, fixed in `08b7e5d`.** The link stores the rights of the person at its issue: the keys per Company, the keys of the Group role, and the mark of
  the system role. The redemption compares them with the present rights, before the check of the password and again under the lock of the Account (L001).
  One added right gives the 404 of an unknown link, one conditional void with an audit entry of the system, and no password change. The state for HR shows
  no link then. The link of an add holds the roles of the add. Tests: `TestAB8ALinkEndsWhenThePersonGainsARight`,
  `TestAB8AKeptLinkOpensNothingAfterAGive`, `TestTheLinkOfAnAddHoldsTheRolesOfTheAdd`, `TestARedeemThatWaitedReadsTheRightsAgain`,
  `TestTenRedeemsWhileARightIsGivenNeverSetThePasswordAfterIt`, `TestTenRedeemsThatWaitForAGiveAllFindADeadLink`,
  `TestTheStatementsOfALinkDoNotGrowWithTheCompanies`, `TestALinkOfTheOldFormGetsAnEmptySnapshotOfRights`. Twelve guards were removed one at a time, and a
  test failed each time: `/tmp/group-setup/people3-mutations.log`, `people3-mutations2.log`.
  - Rest risk: a redemption that commits before the right is given keeps its password. The rule covers an unused link only.
  - Rest risk, low: HR of PT A sees a link disappear when the person gains a right elsewhere. It names no Company, as in P3.

Six guards of the fixes of P1 and P2 were removed one at a time, and a test failed each time: `/tmp/group-setup/people2-mutations.log`.

## Preconditions of the module organization (N4)

| Precondition | Evidence |
|---|---|
| `LockSystemRole` first, then the row of the Account | `changeRole` and `AddAccount`. `TestAGiveWaitsForTheSystemRoleBeforeTheAccount` fails without the first lock. A new Account has no other writer before the commit |
| `auth` applies "Rights of a target" itself | `changePlanned`, after the lock. `TestACompanyActorChangesOnlyAPersonWithinReach`, `TestAChangeThatWaitedReadsTheRightsOfThePersonAgain` |
| A Jabatan is moved with its Company shown, a Group role with none | `targetPlan.shown`, and `companies.In` in `AddAccount`. The audit entries of both kinds are asserted with their Company |

## Accepted by design, so no finding

- 409 `email_taken` tells that an address is in use (`api.md`). It names no person and no Company.
- 403 instead of 404 for a person of the own Company with access elsewhere (`ui.md`, "Managed by the Group").
- `account:write` alone makes the activation link of a new person (BR16). It gives only a Jabatan whose rights the actor holds.
- A Jabatan in an inactive Company is not shown and not taken. It works again after the activation (coordinator, 2026-12-31).

### Coverage (owasp.md)

- Idempotency: not found: an add has an approved exception (README, S11). A repeat makes a second Account and never a second right.
- Race conditions: not found: checked the lock order, and that version, reach, and rights are read after the lock. Ten parallel calls each for change, give, take, the
  Group role, and add.
- N+1: not found: the lists run the same statements for 1 and 20 rows. The detail of the Group and the summary have a fixed number per Company (ADR 0025).
- Checked, not found: OWASP-A01, OWASP-A02, OWASP-A04, OWASP-A05, OWASP-A08 to OWASP-A10, API2, API3, API5, API8, API9
- OWASP-A03: n/a: no dependency changed
- OWASP-A06, OWASP-A07, API4, API6: found: P1, P2, P5
- API1: found: P4. API7, API10: n/a: no call to another system

### Checked, with the evidence

| Check | Evidence |
|---|---|
| Every other key of the scope against each operation, both audiences, a foreign Company | `TestTheMatrixOfTheAuthOperations`; `TestEveryOperationOfTheContractHasItsMatrixRow` fails for an operation without a row |
| Company isolation with the policies and without them | `TestThePeopleOfTwoCompaniesStayApart`, `TestTheSetupStateOfACompany` |
| Takeover of an Employee of another Company through a Jabatan here | `TestHRCannotTakeOverAnEmployeeOfAnotherCompany`. This way was open in the first reading of the design |
| The nil UUID as a role: `organization` reads it as "take away" | `TestACompanyAdminGivesAndTakesAJabatan`, `TestAGroupRoleIsGivenReplacedAndTakenFromAPerson`, `TestARefusedAddLeavesNothing` |
| No name in the cursor, no name, email, or token in the audit log | `TestThePeoplePageByNameWithACursorThatHoldsNoName`, `TestAC7ThePeopleRightsAloneAddAPerson`, `TestTheNameAndTheEmailOfAPersonChange` |
| T21: the references come from the own keys, each scope apart | `TestTheHRSessionListsTheReferencesThatTheKeysOpen` |

23 guards were removed one at a time, and each test then failed: `/tmp/group-setup/people-T7-mutations.log`, `people-T7-mutations-2.log`, `people-T8-mutations.log`.

Not run here, by the task: `-race` and the whole suite. No program ran against a development database.

### Abuse-case walk

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| add a person | ok, strict body, 422 | ok, exception S11, limit | ok, rights read again | ok, 404 | ok, 100 roles | n/a | n/a |
| change a person | ok, name of an Employee 409 | ok, version | ok; limit since `068814c`, P1 | ok, 404 | n/a | n/a | n/a |
| give and take a Jabatan | ok, nil id 404 | ok, one of 10 | ok, own Account 403 | ok, 404 | n/a | n/a | n/a |
| give and take the Group role | ok, system role 409 | ok, one of 10 | ok, own Account 403 | n/a, Group data | n/a | n/a | n/a |
| links, sessions, second factor | ok | ok | ok in a Company; in the Group since `881b0e9`, P2, and `08b7e5d`, P5 | ok, 404 | n/a | n/a | n/a |
