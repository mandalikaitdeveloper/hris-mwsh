import type { Division, ErrorBody } from "@hris/api-client";

export const COMPANY = "11111111-1111-4111-8111-111111111111";
export const OTHER_COMPANY = "22222222-2222-4222-8222-222222222222";
const ALL = ["division:read", "division:write"];

const ENDS = { expires_at: "2099-01-01T00:00:00Z", idle_ends_at: "2099-01-01T00:00:00Z" };

export type Seen = { operation: string; headers: Headers; body: unknown };
type Reply = { status: number; code: string; details?: ErrorBody["details"] };

/** A stand-in for the API behind a fake `fetch`: the only boundary that a test mocks (FQ03). */
export function mockApi({ permissions = ALL }: { permissions?: string[] } = {}) {
    const seen: Seen[] = [];
    /** The next call of an operation fails like this. `throw` means a lost answer. */
    const failures = new Map<string, Reply | "throw">();
    const answered = new Map<string, Division>();
    const rows: Division[] = [
        {
            id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1",
            name: "Operasional",
            status: "active",
            version: 1,
            employee_count: 1200,
        },
        {
            id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2",
            name: "Keuangan",
            status: "active",
            version: 1,
            employee_count: 8,
        },
    ];
    const error = ({ status, code, details }: Reply) =>
        Response.json({ code, message: "internal text of the API", details, request_id: "req-1" }, { status });

    const answer = (operation: string, id: string, request: Request, body: any): Response => {
        const row = rows.find((candidate) => candidate.id === id);
        switch (operation) {
            case "POST /auth/sign-in":
                if (body.password !== "rahasia") return error({ status: 401, code: "invalid_credentials" });
                return Response.json({ token: "token-1", ...ENDS });
            case "POST /auth/sign-out":
                return new Response(null, { status: 204 });
            case "GET /hr/session":
                if (request.headers.get("authorization") !== "Bearer token-1") {
                    return error({ status: 401, code: "unauthenticated" });
                }
                return Response.json({
                    account: { id: "acc-1", name: "Akun Contoh" },
                    ...ENDS,
                    permissions,
                    references: [],
                    companies: [{ id: COMPANY, name: "Perusahaan Contoh" }],
                });
        }
        if (request.headers.get("x-company-id") !== COMPANY) return error({ status: 404, code: "not_found" });
        switch (operation) {
            case "GET /hr/divisions": {
                const status = new URL(request.url).searchParams.get("status");
                const items = rows.filter((candidate) => !status || candidate.status === status);
                return Response.json({ items, next_cursor: null });
            }
            case "POST /hr/divisions": {
                const created: Division = {
                    id: crypto.randomUUID(),
                    status: "active",
                    version: 1,
                    employee_count: 0,
                    ...body,
                };
                rows.push(created);
                return Response.json(created, { status: 201 });
            }
        }
        if (!row) return error({ status: 404, code: "not_found" });
        if (operation === "GET /hr/divisions/{id}") return Response.json(row);
        const key = request.headers.get("idempotency-key");
        if (key && answered.has(key)) return Response.json(answered.get(key));
        if (body.version !== row.version) return error({ status: 409, code: "stale_version" });
        Object.assign(row, operation.startsWith("PUT") ? { name: body.name } : { status: "inactive" });
        row.version += 1;
        if (key) answered.set(key, { ...row });
        return Response.json(row);
    };

    const handle = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
        const request = new Request(input, init);
        const { pathname } = new URL(request.url);
        const id = /[0-9a-f-]{36}/.exec(pathname)?.[0] ?? "";
        const operation = `${request.method} ${pathname.replace(id || "\0", "{id}")}`;
        const text = await request.text();
        const body: unknown = text ? JSON.parse(text) : undefined;
        seen.push({ operation, headers: request.headers, body });
        const failure = failures.get(operation);
        failures.delete(operation);
        const response = failure && failure !== "throw" ? error(failure) : answer(operation, id, request, body);
        if (failure === "throw") throw new TypeError("connection lost"); // after the effect, like a real lost answer
        return response;
    };
    /** Without the session read, so a test can count the calls of one operation (FQ07). */
    const calls = () => seen.filter(({ operation }) => operation !== "GET /hr/session");
    return { handle, seen, calls, failures, rows };
}
