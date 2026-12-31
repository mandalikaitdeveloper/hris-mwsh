# QA: API foundation and sign-in

Date: 2026-12-31 · Branch: `feature/api-foundation-sign-in` · Plan: `docs/plans/2026-12-31-api-foundation-sign-in.md`
Modules: `docs/modules/auth/`
Tested commit: `84b6b28` · Team mode: solo · QA holder: Owner
Result: PASS · Sign-off: see below

## Environment

- API `cmd/api` on 127.0.0.1:3200 with `hris_core_dev` for the probes; each test makes an own `hris_core_test_*` database. Redis 6 and 7
- Accounts: the tests make them, with invented names. `hris_core_dev` holds no Account. No screen exists, so each black box case is an HTTP
  request against the real program parts and a real PostgreSQL

## Black box

| ID | AC | Type | Steps | Expected | Actual | Result | Evidence |
|---|---|---|---|---|---|---|---|
| BB1 | AC1, AC8 | main | A person signs in to the employee app: Password only | Session, no code | as expected | PASS | `TestTheRightPasswordOpensAnEmployeeSessionWithoutACode` |
| BB2 | AC3, AC36 | main | Email or username, capital letters: Type `BDS`, `Sari@Contoh.ID` | Signed in | as expected | PASS | `TestTheNameIsAUsernameOrAnEmailInAnyCase` |
| BB3 | AC4 to AC6 | main | HR sign-in: Password, then code; first time the setup | No session before the code; 10 recovery codes once | as expected | PASS | `TestTheRightPasswordAsksForTheCodeAndOpensNoSession`, `TestACodeThatWasUsedIsRefused`, `TestTheFirstHRSignInOpensOnlyTheSetupAndEndsWithASessionAndTenCodes` |
| BB4 | AC7 | main | Recovery code twice: Use one code two times | First works, second 401 | as expected | PASS | `TestARecoveryCodeWorksOnce` |
| BB5 | AC9, AC10 | main | Ends of a session: Move the times | HR 12 h and 30 min idle; employee 30 days idle | as expected | PASS | `TestAnHRSessionEndsAtItsFixedEndAlthoughItIsUsed`, `TestAnHRSessionEndsAfter30MinutesWithoutUse`, `TestAnEmployeeSessionLivesWhileItIsUsedAndEndsAfter30DaysWithout` |
| BB6 | AC11 to AC13, AC32 | main | Change between the apps: Key from each app | To the employee app directly; back with a code, and the password after 8 h | as expected | PASS | `TestAnHRSessionOpensTheEmployeeAppWithoutAPassword`, `TestAYoungPasswordOpensTheHRAppWithTheCodeAlone`, `TestAnOldPasswordIsAskedAgainWithTheCode`, `TestAHandoffOnATrustedDeviceStillNeedsSomethingTyped` |
| BB7 | AC14, AC15, AC23 | main | Refused sign-in: Unknown name, wrong password, no role, no Employee, closed | One status, code, and text | as expected | PASS | `TestEveryRefusedHRSignInHasTheSameAnswer`, `TestEveryRefusalHasTheSameAnswer` |
| BB8 | AC16, AC17, AC37 | main | Company access: Company without a role, Group role only, system role | 404, 404, every key | as expected | PASS | `TestACompanyWithoutARoleIsNotFound`, `TestTheSystemRoleHoldsEveryKeyInEveryActiveCompany` |
| BB9 | AC18 to AC22 | main | Access link: Issue, issue again, redeem, expire, weak password | One live link, used once, all sessions end | as expected | PASS | `TestALinkWorksUntilItsEndOnly`, `TestANewLinkVoidsTheEarlierOne`, `TestARedeemedLinkSetsThePasswordAndEndsEverySession`, `TestAnIssuedLinkShowsItsTokenOnce`, `TestPasswordPolicy` |
| BB10 | AC24 | main | 10 failures: 11th attempt, then another client | 429, then signed in | as expected | PASS | `TestTenFailuresForOneNameAndClientMakeTheNextOneWait` |
| BB11 | AC25, AC40 | main | Close of an Account: Close, also the last system holder | Both apps end; the last holder is refused | as expected | PASS | `TestAClosedAccountByCloseAccountLosesBothApps`, `TestTheLastSystemHolderCannotBeClosed` |
| BB12 | AC26 | main | Own password change: Three sessions | The one in use stays | as expected | PASS | `TestAPasswordChangeEndsTheOtherSessionsOfBothApps` |
| BB13 | AC28 | main | Lost phone: Reset by the Group | Sessions end, setup opens; own Account 403 | as expected | PASS | `TestAResetOfTheFactorEndsTheSessionsAndAsksForTheSetupAgain`, `TestAResetOfTheFactorIsRefusedForTheOwnAccountAndForHROfACompany` |
| BB14 | AC29 to AC31 | main | Trusted device: 30 days, other browser, end by HR | Password only; else the code | as expected | PASS | `TestATrustedDeviceOpensTheHRAppWithThePasswordAloneForThirtyDays`, `TestADeviceTokenOpensNothingForAnotherAccountOrAnotherBrowser`, `TestATrustedDeviceAsksForTheCodeAfterAnEndByHRAndAfterAPasswordChange` |
| BB15 | AC39 | main | System holder in PT B: Sign in, issue a link | Code needed; the entry names PT B | as expected | PASS | `TestTheSystemRoleNeedsTheCodeToo`, `TestAChangeOfTheSystemHolderInACompanyIsInTheAuditLog` |
| BB16 | AC41 | main | First holder: Run the command twice, also in parallel | One Account; the second run fails | as expected | PASS | `TestTheCommandPrintsTheLinkOfTheFirstHolderOnce`, `TestTwoRunsAtTheSameTimeGiveOneHolder`, `TestARunAfterTheLastHolderIsGoneChangesNothing` |

AC33 to AC35 need a browser. They belong to the sign-in screens and are not tested here.

## White box

| ID | BR / AC | Code location | Path or branch | Test that proves it | Result | Note |
|---|---|---|---|---|---|---|
| WB1 | BR1, BR2, BR11 | `apps/api/migrations/` | constraints | `TestAnAccountBelongsToOneEmployeeAndAnEmployeeToOneAccount`, `TestAnAccountHasOneRolePerCompanyAndOneGroupRole` | PASS | |
| WB2 | BR21, AC27 | `username.go` | names, collisions, no free form | `TestUsernameComesFromTheName`, `TestOnlyThreeSmallLettersAreAUsername` | PASS | |
| WB3 | BR26, AC38 | `service_rights.go`, trigger | new key, change of the role | `TestTheSystemRoleCannotBeChangedDeletedOrGivenKeys` | PASS | |
| WB4 | AB1 | `platform/actor/routes.go` | wrong audience | `TestASessionOfOneAppNeverOpensTheOther` | PASS | |
| WB5 | AB3 | `service_access.go` | 20 parallel redeems | `TestTwentyParallelRedeemsHaveOneWinner` | PASS | |
| WB6 | AB4, AB5, AB11 | `service_target.go` | own Account, more rights, other Company, system holder | `TestWhoMayTouchTheAccessOfATarget`, `TestNobodyChangesTheAccessOfTheOwnAccount`, `TestAnAccountOfAnotherCompanyIsNotFound`, `TestOnlyASystemHolderTouchesASystemHolder` | PASS | |
| WB7 | AB6 | `service_second_factor.go` | 5 attempts, then the end | `TestFiveWrongCodesEndTheStartedSignIn` | PASS | |
| WB8 | AB7 | `service_signin.go` | same work for an unknown name | `TestAnUnknownNameCostsTheSameWorkAsAKnownOne` | PASS | |
| WB9 | AB8 | log and audit | no token | `TestTheTokenOfALinkIsInNoLogAndNoAuditRow` | PASS | |
| WB10 | AB9, AB10 | `service_handoff.go`, `service_device.go` | second use, foreign Account | `TestAHandoffKeyWorksOnceAndOnlyForItsAppAndForOneMinute`, `TestADeviceTokenOpensNothingForAnotherAccountOrAnotherBrowser` | PASS | |
| WB11 | AB12 | `service_close.go` | two closes in parallel | `TestOfTheLastTwoSystemHoldersOnlyOneCloses` | PASS | |
| WB12 | D11 | `service_cleanup.go` | age before and after each limit, batches, locked row | `TestCleanupDeletesASession30DaysAfterItsEnd`, `TestCleanupWorksInBatchesEachInItsOwnTransaction`, `TestCleanupSkipsALockedRow` | PASS | |

## Security and code review

| Track | Evidence | High or medium open | Result |
|---|---|---|---|
| be, security | `docs/reviews/2026-12-31-api-foundation-sign-in-be-security.md` | 0 | PASS |
| be, code | `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r2.md` | 0 | PASS |

## Findings

| ID | Severity | Found in | Description | Owner position | Status |
|---|---|---|---|---|---|
| Q1 | medium | T14 | Two own-account operations answered 500 with a Company in the request | BE | fixed, `09de985` |
| Q2 | low | security gate | The same two operations did not check the session again under the lock | BE | fixed, `3263022` |
| Q3 | medium | code review, round 1 | A role that went away during an HR sign-in still led to a session or a challenge | BE | fixed, `f5fc008` |
| Q4 | low | code review, round 1 | A failed read of the phone lost the new link; the pool of the worker could be too small; the device list had no statement count | BE | fixed, `3930f69`, `10bbd3e`, `078f9f7` |

## Sign-off

QA: filled by the agent, 2026-12-31 · Black box (solo mode): not signed case by case. The owner approved this merge in the
conversation on 2026-12-31, for the time when every gate has passed: "lanjut sampai gabung ke main ya tanpa perlu konfirmasi ke saya"
