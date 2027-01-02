// The poll of an open form (FD11). Only the server function is a fake; the query client is the one of the app.
import { createQueryClient } from "@hris/web-core/query-client";
import { AppError, webError } from "@hris/web-core/app-error";
import { QueryObserver } from "@tanstack/react-query";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure } from "../../../../test/screen";
import { LOCATION, RECORD } from "../fake-api";
import * as functions from "../location.functions";
import { locationQueries } from "../location.queries";

vi.mock("../location.functions");

const server = vi.mocked(functions);
const MINUTE = 60_000;

beforeEach(() => {
    vi.clearAllMocks();
    vi.useFakeTimers();
});
afterEach(() => {
    vi.useRealTimers();
});

/** An open form: it watches the record that the page just read. */
function watch() {
    const client = createQueryClient(() => {});
    const options = locationQueries.watch({ mode: "company", companyId: COMPANY }, LOCATION);
    const observer = new QueryObserver(client, { ...options, initialData: RECORD });
    return observer.subscribe(() => {});
}

test.each([
    [401, "unauthenticated"],
    [403, "forbidden"],
    [404, "not_found"],
])("the poll stops after %i", async (status, code) => {
    server.getLocationFn.mockRejectedValue(failure({ status, code: code as AppError["code"] }));
    const close = watch();
    await vi.advanceTimersByTimeAsync(MINUTE);
    const asked = server.getLocationFn.mock.calls.length;
    await vi.advanceTimersByTimeAsync(5 * MINUTE);
    expect(server.getLocationFn).toHaveBeenCalledTimes(asked);
    expect(asked).toBeGreaterThan(0);
    close();
});

test.each([
    ["a network failure", webError(0, "no_connection")],
    ["a 503", failure({ status: 503, code: "unavailable" })],
])("the poll goes on after %s", async (_, cause) => {
    server.getLocationFn.mockRejectedValue(cause);
    const close = watch();
    await vi.advanceTimersByTimeAsync(2 * MINUTE);
    const asked = server.getLocationFn.mock.calls.length;
    await vi.advanceTimersByTimeAsync(2 * MINUTE);
    expect(server.getLocationFn.mock.calls.length).toBeGreaterThan(asked);
    close();
});
