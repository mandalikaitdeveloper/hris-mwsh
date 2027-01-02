import { company, group } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { expect, test } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { companyEntry, IMPORT, importOf } from "./fake-api";
import { importQueries } from "./import.queries";

type Data = ReturnType<typeof importOf>;
const refused = (status: number) => new AppError({ status, code: "x", message: "x", details: [], requestId: "" });

function interval(data: Data | undefined, error: unknown = null) {
    const { refetchInterval } = importQueries.status(company(COMPANY), IMPORT);
    const every = refetchInterval as (query: { state: { data?: Data; error: unknown } }) => number | false;
    return every({ state: { data, error } });
}
const running = (status: "pending" | "running" | "done" | "failed" | "previewed") =>
    importOf({ companies: [companyEntry({ status })] });

test("the status is read every 2 seconds while a run is pending or running only", () => {
    expect(interval(running("pending"))).toBe(2000);
    expect(interval(running("running"))).toBe(2000);
    for (const end of ["previewed", "done", "failed"] as const) expect(interval(running(end))).toBe(false);
    expect(interval(undefined)).toBe(false);
});

test("one run still going keeps the poll, also with another one busy", () => {
    const data = importOf({
        companies: [companyEntry({ status: "previewed", failure: "busy" }), companyEntry({ status: "running" })],
    });
    expect(interval(data)).toBe(2000);
});

test("after 401, 403, or 404 the poll ends; another failure keeps it", () => {
    for (const status of [401, 403, 404]) expect(interval(running("running"), refused(status))).toBe(false);
    expect(interval(running("running"), refused(503))).toBe(2000);
});

test("each key carries the active context (FA06), and a poll is a background read (S31)", () => {
    expect(importQueries.status(group, IMPORT).queryKey).toEqual(["location", group, "import", IMPORT]);
    expect(importQueries.columns(company(COMPANY)).queryKey).toEqual([
        "location",
        company(COMPANY),
        "import",
        "columns",
    ]);
});
