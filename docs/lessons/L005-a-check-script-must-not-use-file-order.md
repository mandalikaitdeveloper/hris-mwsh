# L005 — A rule check passed or failed by the order of the files

Date: 2027-01-02 · Area: tooling · Source: incident · Status: active
Keywords: check script, rule scan, readdir, file order, flaky, CI, H08, name collision, red test

## Symptom

`ci-ok` was green on a pull request and red on `dev` for the same tree: run 53167650670, rule H08 for `get-company-role`.

## Cause

The script collected functions by name only. A handler and a query function had one name. The file that `readdir` gave last won.

## Rule

Find a code element by name and receiver, and prove a check script with a reversed file order.

## Guard

The test "H08 reads the handler, not another function with its name in the module". It has 20 files with one function name.

## Evidence

The first version of that test had two such files and passed without the fix, because `handlers_hr.go` came last on that machine.
