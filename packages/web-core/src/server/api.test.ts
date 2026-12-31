import { afterEach, expect, test, vi } from "vitest";
import { createApi } from "./api";
import { unwrap } from "./api-error";

vi.mock("@tanstack/react-start/server-only", () => ({}));

afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

const SECRET = "a-secret-for-tests-only";
const COMPANY = "11111111-1111-4111-8111-111111111111";
const base = { baseUrl: "http://api.test", webServerSecret: SECRET, requestId: "req-12345678" };

function fake(response: () => Promise<Response>) {
    const seen: Headers[] = [];
    vi.stubGlobal("fetch", (input: Request) => {
        seen.push(input.headers);
        return response();
    });
    return seen;
}

const failure = (status: number, code: string) =>
    Response.json({ code, message: "internal text", request_id: "req-1" }, { status });

test("each call carries the headers of the web server, the person, and the context", async () => {
    const seen = fake(() => Promise.resolve(Response.json({})));
    await createApi({
        ...base,
        token: "t1",
        clientIp: "10.0.0.1",
        context: { kind: "company", companyId: COMPANY },
        background: true,
    }).GET("/hr/session");
    const [headers] = seen;
    expect(headers?.get("authorization")).toBe("Bearer t1");
    expect(headers?.get("x-web-server-secret")).toBe(SECRET);
    expect(headers?.get("x-client-ip")).toBe("10.0.0.1");
    expect(headers?.get("x-company-id")).toBe(COMPANY);
    expect(headers?.get("x-background-read")).toBe("true");
    expect(headers?.get("x-request-id")).toBe(base.requestId);
});

test("a call of a person sends no background mark, token, or Company by itself", async () => {
    const seen = fake(() => Promise.resolve(Response.json({})));
    await createApi({ ...base, context: { kind: "group" } }).GET("/hr/session");
    for (const name of ["x-background-read", "authorization", "x-company-id", "x-client-ip"]) {
        expect(seen[0]?.get(name)).toBeNull();
    }
});

test.each([
    [401, "unauthenticated"],
    [404, "not_found"],
    [409, "invalid_state"],
    [422, "validation_failed"],
    [429, "rate_limited"],
    [500, "internal"],
    [503, "unavailable"],
])("an answer %i becomes an AppError with the code %s, without the text of the API (FD03)", async (status, code) => {
    fake(() => Promise.resolve(failure(status, code)));
    const result = await createApi(base).GET("/hr/session");
    expect(() => unwrap(result)).toThrow(expect.objectContaining({ status, code, requestId: "req-1" }));
    expect(() => unwrap(result)).not.toThrow(/internal text/);
});

test("no answer of the API is unavailable, and neither the error nor the log holds a secret (FS06)", async () => {
    const lines: string[] = [];
    vi.spyOn(console, "error").mockImplementation((line: string) => void lines.push(line));
    fake(() => Promise.reject(new TypeError(`connection refused ${SECRET}`)));
    const cause = await createApi({ ...base, token: "t1" })
        .GET("/hr/session")
        .catch((error: unknown) => error);
    expect(cause).toMatchObject({ status: 503, code: "unavailable", requestId: base.requestId });
    const everything = JSON.stringify(cause) + String((cause as Error).stack) + lines.join();
    expect(everything).not.toContain(SECRET);
    expect(everything).not.toContain("t1");
    expect(lines).toHaveLength(1);
});
