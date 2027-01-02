import { expect, test } from "vitest";
import { companyEntry, importOf, otherEntry, wrongRow } from "./fake-api";
import { checkOf, reasonsOf, stepOf, wrongRowsOfRun } from "./import.rules";

test("the number of the button follows the choice", () => {
    const data = importOf({ companies: [companyEntry(), otherEntry()] });
    expect(checkOf(data, "skip")).toMatchObject({ new: 10, existing: 3, changes: 10, locked: false });
    expect(checkOf(data, "update")).toMatchObject({ changes: 13 });
});

test("a wrong row locks both choices and names its count (BR25)", () => {
    const data = importOf({ wrong: 2, wrong_on_update: 1 });
    expect(checkOf(data, "skip")).toMatchObject({ locked: true, wrong: 2, updateOnly: false });
    expect(checkOf(data, "update")).toMatchObject({ locked: true, wrong: 3, updateOnly: false });
});

test("rows that are wrong with update only lock that choice alone (BR26)", () => {
    const data = importOf({ wrong_on_update: 2 });
    expect(checkOf(data, "skip")).toMatchObject({ locked: false, wrong: 0 });
    expect(checkOf(data, "update")).toMatchObject({ locked: true, wrong: 2, updateOnly: true });
});

test("nothing changes with skip and matches only", () => {
    const data = importOf({ companies: [companyEntry({ new: 0, existing: 3 })] });
    expect(checkOf(data, "skip").changes).toBe(0);
    expect(checkOf(data, "update").changes).toBe(3);
});

test("the reasons follow the choice", () => {
    const rows = [wrongRow(2), wrongRow(3, { update_only: true })];
    expect(reasonsOf(rows, "skip").map(({ line }) => line)).toEqual([2]);
    expect(reasonsOf(rows, "update").map(({ line }) => line)).toEqual([2, 3]);
});

test("the step comes from the status of each Company", () => {
    expect(stepOf(importOf())).toBe("check");
    expect(stepOf(importOf({ companies: [] }))).toBe("check");
    expect(stepOf(importOf({ companies: [companyEntry({ failure: "busy" })] }))).toBe("check");
    for (const status of ["pending", "running", "done", "failed"] as const)
        expect(stepOf(importOf({ companies: [companyEntry({ status }), otherEntry()] }))).toBe("result");
});

test("the wrong rows of a run that failed are the lines of its Company", () => {
    const data = importOf({
        companies: [companyEntry({ status: "failed", failure: "rows_changed", wrong: 0 }), otherEntry()],
        rejected_rows: [
            wrongRow(4, { company_code: "PTA" }),
            wrongRow(4, { company_code: "PTA" }),
            wrongRow(5, { company_code: "PTB" }),
        ],
    });
    const [first] = data.companies;
    expect(first && wrongRowsOfRun(data, first)).toBe(1);
});
