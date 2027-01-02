# L010 — A waiting change answered 404 for a row that exists

Date: 2027-01-02 · Area: code · Source: review · Status: active
Keywords: FOR UPDATE, lock, join, race, stale_version, 404, snapshot, D14, queries.sql, repository

## Symptom

A `PUT` waited for another change of the same Location. The other change moved the Location to a new district. Then the `PUT` answered 404, not 409.

## Cause

The statement joined the region tables and ended with `FOR UPDATE OF l`. After the wait, PostgreSQL reads the new locked row, but it keeps the joined rows of the old
one. The join condition then fails, so the statement gives no row.

## Rule

Lock a row with `FOR UPDATE` without a join, then read its joined names in a second statement.

## Guard

`TestAChangeThatWaitsForANewDistrictIsStale` holds an open change and a waiting one.

## Evidence

SR1 of `docs/reviews/2027-01-02-work-location-contract-security.md`, fixed in `ebf17e8`.
